package controller_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/prometheus/client_golang/prometheus/testutil"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/controller"
	"github.com/felix/weir/internal/fetch"
	"github.com/felix/weir/internal/metrics"
	"github.com/felix/weir/internal/store"
	"github.com/felix/weir/internal/urlhash"
)

var _ = Describe("FeedReconciler", func() {
	It("marks Ready after successful fetch", func() {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("ETag", `"v1"`)
			_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><title>t</title>
<item><guid>g1</guid><title>One</title><link>https://example.com/1</link></item>
</channel></rss>`))
		}))
		DeferCleanup(srv.Close)

		ctx := context.Background()
		ns := "default"
		_, feedName, err := urlhash.NameFromURL(srv.URL)
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Create(ctx, &weirv1a1.Feed{
			ObjectMeta: metav1.ObjectMeta{Name: feedName, Namespace: ns},
			Spec:       weirv1a1.FeedSpec{URL: srv.URL},
		})).To(Succeed())

		cfg := fetch.Defaults()
		cfg.FetchTimeout = 5 * time.Second
		fc := fetch.NewClient(cfg)
		fc.AllowHosts = []string{"127.0.0.1"}

		r := &controller.FeedReconciler{
			Client: k8sClient,
			Scheme: k8sClient.Scheme(),
			Fetch:  fc,
			Cfg:    cfg,
		}
		_, err = r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: feedName, Namespace: ns}})
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: feedName, Namespace: ns}})
		Expect(err).NotTo(HaveOccurred())

		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: ns}, feed)).To(Succeed())
		Expect(feed.Status.LastFetchTime).NotTo(BeNil())
	})

	It("leaves a future nextCheckTime untouched", func() {
		var hits int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			_, _ = w.Write([]byte(sampleRSS))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		feedName := ensureFeed(ctx, "sched-future", srv.URL)
		r := newFeedReconciler(5 * time.Second)
		_, err := r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())

		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, feed)).To(Succeed())
		next := metav1.NewTime(time.Now().Add(10 * time.Minute))
		prev := metav1.NewTime(time.Now().Add(-time.Hour))
		feed.Status.NextCheckTime = &next
		feed.Status.LastFetchTime = &prev
		Expect(k8sClient.Status().Update(ctx, feed)).To(Succeed())
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, feed)).To(Succeed())
		stamp := feed.Status.NextCheckTime.Time

		_, err = r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		Expect(hits).To(Equal(0))
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, feed)).To(Succeed())
		Expect(feed.Status.NextCheckTime.Time.Equal(stamp)).To(BeTrue())
	})

	It("ignores intervalSeconds and uses the default gap", func() {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(sampleRSS))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		feedName := ensureFeed(ctx, "sched-interval", srv.URL)
		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, feed)).To(Succeed())
		sec := int32(300)
		feed.Spec.IntervalSeconds = &sec
		Expect(k8sClient.Update(ctx, feed)).To(Succeed())

		r := newFeedReconciler(5 * time.Second)
		_, err := r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())

		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, feed)).To(Succeed())
		delta := feed.Status.NextCheckTime.Time.Sub(feed.Status.LastFetchTime.Time)
		Expect(delta).To(BeNumerically(">=", 15*time.Minute-time.Second))
		Expect(delta).To(BeNumerically("<=", 15*time.Minute+15*time.Minute/10+time.Second))
		Expect(feed.Status.ScheduleReason).To(Equal("On the default schedule"))
		Expect(feed.Status.ScheduleComment).To(Equal("On the default schedule"))
		Expect(feed.Status.Schedule).To(MatchRegexp(`^1[56]m`))
	})

	It("checks a new feed within a minute", func() {
		var hits int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			_, _ = w.Write([]byte(sampleRSS))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		feedName := ensureFeed(ctx, "sched-first", srv.URL)
		r := newFeedReconciler(5 * time.Second)
		start := time.Now()
		_, err := r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		Expect(time.Since(start)).To(BeNumerically("<", 60*time.Second))
		Expect(hits).To(Equal(1))
	})

	It("fetches once per feed and keeps the feed with no subscription objects", func() {
		var hits int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			_, _ = w.Write([]byte(sampleRSS))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		feedName := ensureFeed(ctx, "sched-share-a", srv.URL)

		r := newFeedReconciler(5 * time.Second)
		_, err := r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		Expect(hits).To(Equal(1))
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, &weirv1a1.Feed{})).To(Succeed())
	})

	It("keeps a feed that has a library row", func() {
		if os.Getenv("DATABASE_URL") == "" {
			Skip("DATABASE_URL not set")
		}
		var hits int
		body := atomWithEmbeddedIcon()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			_, _ = w.Write([]byte(body))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		feedName := ensureFeed(ctx, "lib-keep", srv.URL)
		st := openIconStore()
		followInStore(st, "lib-keep", srv.URL)

		r := newFeedReconciler(5 * time.Second)
		r.Store = st
		_, err := r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		Expect(hits).To(Equal(1))
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, &weirv1a1.Feed{})).To(Succeed())
	})

	It("removes the feed when the last library row is gone", func() {
		if os.Getenv("DATABASE_URL") == "" {
			Skip("DATABASE_URL not set")
		}
		var hits int
		body := atomWithEmbeddedIcon()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			_, _ = w.Write([]byte(body))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		feedName := ensureFeed(ctx, "lib-last", srv.URL)
		st := openIconStore()
		first := followInStore(st, "lib-last-a", srv.URL)
		second := followInStore(st, "lib-last-b", srv.URL)

		r := newFeedReconciler(5 * time.Second)
		r.Store = st
		_, err := r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		Expect(hits).To(Equal(1))

		_, _, err = st.DeleteSubscriptionByIDForUser(ctx, first.UserID, first.ID)
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		Expect(hits).To(Equal(1))
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, &weirv1a1.Feed{})).To(Succeed())

		_, _, err = st.DeleteSubscriptionByIDForUser(ctx, second.UserID, second.ID)
		Expect(err).NotTo(HaveOccurred())
		for i := 0; i < 3; i++ {
			_, err = r.Reconcile(ctx, feedReq(feedName))
			Expect(err).NotTo(HaveOccurred())
		}
		err = k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: "default"}, &weirv1a1.Feed{})
		Expect(apierrors.IsNotFound(err)).To(BeTrue())

		_, err = r.Reconcile(ctx, feedReq(feedName))
		Expect(err).NotTo(HaveOccurred())
		Expect(hits).To(Equal(1))
	})

	It("counts one outcome per completed check", func() {
		ctx := context.Background()

		var changedHits int
		changedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			changedHits++
			_, _ = w.Write([]byte(sampleRSS))
		}))
		DeferCleanup(changedSrv.Close)
		changedName := ensureFeed(ctx, "sched-changed", changedSrv.URL)
		r := newFeedReconciler(5 * time.Second)
		_, err := r.Reconcile(ctx, feedReq(changedName))
		Expect(err).NotTo(HaveOccurred())
		before := outcomeCounts()
		_, err = r.Reconcile(ctx, feedReq(changedName))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "changed")

		var n int
		modSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n++
			if r.Header.Get("If-None-Match") == `"v1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"v1"`)
			_, _ = w.Write([]byte(sampleRSS))
		}))
		DeferCleanup(modSrv.Close)
		modName := ensureFeed(ctx, "sched-304", modSrv.URL)
		_, err = r.Reconcile(ctx, feedReq(modName))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(modName))
		Expect(err).NotTo(HaveOccurred())
		forceDue(ctx, modName)
		before = outcomeCounts()
		_, err = r.Reconcile(ctx, feedReq(modName))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "unchanged")
		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: modName, Namespace: "default"}, feed)).To(Succeed())
		Expect(readyMessage(feed)).To(ContainSubstring("not modified"))

		timeoutSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(2 * time.Second)
		}))
		DeferCleanup(timeoutSrv.Close)
		timeoutName := ensureFeed(ctx, "sched-timeout", timeoutSrv.URL)
		slow := newFeedReconciler(200 * time.Millisecond)
		_, err = slow.Reconcile(ctx, feedReq(timeoutName))
		Expect(err).NotTo(HaveOccurred())
		before = outcomeCounts()
		_, err = slow.Reconcile(ctx, feedReq(timeoutName))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "failed")
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: timeoutName, Namespace: "default"}, feed)).To(Succeed())
		Expect(readyReason(feed)).To(Equal("Timeout"))
		Expect(readyMessage(feed)).To(ContainSubstring("timed out"))

		retrySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "7200")
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		DeferCleanup(retrySrv.Close)
		retryName := ensureFeed(ctx, "sched-429", retrySrv.URL)
		_, err = r.Reconcile(ctx, feedReq(retryName))
		Expect(err).NotTo(HaveOccurred())
		errBefore := errCount("ServerError")
		before = outcomeCounts()
		_, err = r.Reconcile(ctx, feedReq(retryName))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "retry_after")
		Expect(errCount("ServerError")).To(Equal(errBefore))

		asked := time.Now().Add(2 * time.Hour).UTC().Format(http.TimeFormat)
		srv503 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", asked)
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		DeferCleanup(srv503.Close)
		name503 := ensureFeed(ctx, "sched-503-wait", srv503.URL)
		_, err = r.Reconcile(ctx, feedReq(name503))
		Expect(err).NotTo(HaveOccurred())
		errBefore = errCount("ServerError")
		before = outcomeCounts()
		_, err = r.Reconcile(ctx, feedReq(name503))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "retry_after")
		Expect(errCount("ServerError")).To(Equal(errBefore))

		bare503 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		DeferCleanup(bare503.Close)
		bareName := ensureFeed(ctx, "sched-503", bare503.URL)
		_, err = r.Reconcile(ctx, feedReq(bareName))
		Expect(err).NotTo(HaveOccurred())
		errBefore = errCount("ServerError")
		before = outcomeCounts()
		_, err = r.Reconcile(ctx, feedReq(bareName))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "failed")
		Expect(errCount("ServerError")).To(Equal(errBefore + 1))

		missing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		DeferCleanup(missing.Close)
		missingName := ensureFeed(ctx, "sched-404", missing.URL)
		_, err = r.Reconcile(ctx, feedReq(missingName))
		Expect(err).NotTo(HaveOccurred())
		unavailBefore := errCount("Unavailable")
		for i := 0; i < 3; i++ {
			_, err = r.Reconcile(ctx, feedReq(missingName))
			Expect(err).NotTo(HaveOccurred())
			if i < 2 {
				forceDue(ctx, missingName)
			}
		}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: missingName, Namespace: "default"}, feed)).To(Succeed())
		Expect(readyReason(feed)).To(Equal("Unavailable"))
		Expect(readyMessage(feed)).To(ContainSubstring("feed address is unavailable"))
		Expect(errCount("Unavailable")).To(Equal(unavailBefore + 1))
		Expect(changedHits).To(Equal(1))
	})

	It("stores a feed icon without failing the article check", func() {
		if os.Getenv("DATABASE_URL") == "" {
			Skip("DATABASE_URL not set")
		}
		st := openIconStore()
		pngRaw := tinyPNG()
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/logo.png" {
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write(pngRaw)
				return
			}
			_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel>
<link>` + srv.URL + `/</link>
<image><url>` + srv.URL + `/logo.png</url><title>n</title><link>` + srv.URL + `/</link></image>
<item><guid>g1</guid><title>One</title><link>https://example.com/1</link></item>
</channel></rss>`))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		name := ensureFeed(ctx, "icon-store", srv.URL)
		followInStore(st, "icon-store", srv.URL)
		r := newFeedReconciler(5 * time.Second)
		r.Store = st
		before := outcomeCounts()
		_, err := r.Reconcile(ctx, feedReq(name))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(name))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "changed")
		feedID := "default/" + name
		n, err := st.CountByFeed(ctx, feedID)
		Expect(err).NotTo(HaveOccurred())
		Expect(n).To(Equal(int64(1)))
		row, err := st.GetFeedIcon(ctx, feedID)
		Expect(err).NotTo(HaveOccurred())
		Expect(row).NotTo(BeNil())
		Expect(row.Content).To(Equal(pngRaw))
		Expect(row.SourceKind).To(Equal("feed-logo"))
		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: "default"}, feed)).To(Succeed())
		Expect(readyReason(feed)).To(Equal("Fetched"))

		Expect(k8sClient.Delete(ctx, feed)).To(Succeed())
		_, err = r.Reconcile(ctx, feedReq(name))
		Expect(err).NotTo(HaveOccurred())
		gone, err := st.GetFeedIcon(ctx, feedID)
		Expect(err).NotTo(HaveOccurred())
		Expect(gone).To(BeNil())
	})

	It("stores articles when icon collection exceeds its budget", func() {
		if os.Getenv("DATABASE_URL") == "" {
			Skip("DATABASE_URL not set")
		}
		st := openIconStore()
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/slow.png" {
				time.Sleep(2 * time.Second)
				return
			}
			_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel>
<image><url>` + srv.URL + `/slow.png</url><title>n</title><link>` + srv.URL + `/</link></image>
<item><guid>g1</guid><title>One</title><link>https://example.com/1</link></item>
</channel></rss>`))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		name := ensureFeed(ctx, "icon-budget", srv.URL)
		followInStore(st, "icon-budget", srv.URL)
		r := newFeedReconciler(5 * time.Second)
		r.Store = st
		r.IconBudget = 200 * time.Millisecond
		before := outcomeCounts()
		_, err := r.Reconcile(ctx, feedReq(name))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(name))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "changed")
		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: "default"}, feed)).To(Succeed())
		Expect(readyReason(feed)).To(Equal("Fetched"))
		n, err := st.CountByFeed(ctx, "default/"+name)
		Expect(err).NotTo(HaveOccurred())
		Expect(n).To(Equal(int64(1)))
	})

	It("stores articles when the icon address is missing", func() {
		if os.Getenv("DATABASE_URL") == "" {
			Skip("DATABASE_URL not set")
		}
		st := openIconStore()
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/logo.png" {
				http.NotFound(w, req)
				return
			}
			_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel>
<image><url>` + srv.URL + `/logo.png</url><title>n</title><link>` + srv.URL + `/</link></image>
<item><guid>g1</guid><title>One</title><link>https://example.com/1</link></item>
</channel></rss>`))
		}))
		DeferCleanup(srv.Close)
		ctx := context.Background()
		name := ensureFeed(ctx, "icon-missing", srv.URL)
		followInStore(st, "icon-missing", srv.URL)
		r := newFeedReconciler(5 * time.Second)
		r.Store = st
		before := outcomeCounts()
		absent := testutil.ToFloat64(metrics.IconResults.WithLabelValues("absent"))
		_, err := r.Reconcile(ctx, feedReq(name))
		Expect(err).NotTo(HaveOccurred())
		_, err = r.Reconcile(ctx, feedReq(name))
		Expect(err).NotTo(HaveOccurred())
		expectOne(before, "changed")
		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: "default"}, feed)).To(Succeed())
		Expect(readyReason(feed)).To(Equal("Fetched"))
		Expect(readyMessage(feed)).To(ContainSubstring("stored articles"))
		Expect(testutil.ToFloat64(metrics.IconResults.WithLabelValues("absent"))).To(Equal(absent + 1))
	})
})

const sampleRSS = `<?xml version="1.0"?><rss version="2.0"><channel><title>t</title><item><guid>g1</guid><title>One</title><link>https://example.com/1</link></item></channel></rss>`

func openIconStore() *store.Store {
	ctx := context.Background()
	pool, err := store.NewPool(ctx, os.Getenv("DATABASE_URL"))
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(pool.Close)
	for _, file := range []string{
		"000001_create_items.up.sql",
		"000002_create_users_subscriptions_folders_article_states.up.sql",
		"000005_create_feed_icons.up.sql",
	} {
		sql, err := os.ReadFile("../../db/migrations/" + file)
		Expect(err).NotTo(HaveOccurred())
		_, err = pool.Exec(ctx, string(sql))
		Expect(err).NotTo(HaveOccurred())
	}
	return store.New(pool)
}

func tinyPNG() []byte {
	var buf bytes.Buffer
	Expect(png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 2, 2)))).To(Succeed())
	return buf.Bytes()
}

func feedReq(name string) ctrl.Request {
	return ctrl.Request{NamespacedName: types.NamespacedName{Name: name, Namespace: "default"}}
}

func ensureFeed(ctx context.Context, subName, rawURL string) string {
	_ = subName
	_, feedName, err := urlhash.NameFromURL(rawURL)
	Expect(err).NotTo(HaveOccurred())
	err = k8sClient.Create(ctx, &weirv1a1.Feed{
		ObjectMeta: metav1.ObjectMeta{Name: feedName, Namespace: "default"},
		Spec:       weirv1a1.FeedSpec{URL: rawURL},
	})
	if apierrors.IsAlreadyExists(err) {
		return feedName
	}
	Expect(err).NotTo(HaveOccurred())
	return feedName
}

func followInStore(st *store.Store, subject, rawURL string) *store.Subscription {
	ctx := context.Background()
	user, err := st.UpsertByOIDCSub(ctx, subject, nil)
	Expect(err).NotTo(HaveOccurred())
	normalized, feedName, err := urlhash.NameFromURL(rawURL)
	Expect(err).NotTo(HaveOccurred())
	row, _, err := st.CreateSubscription(ctx, user.ID, rawURL, normalized, feedName, nil)
	Expect(err).NotTo(HaveOccurred())
	return row
}

func atomWithEmbeddedIcon() string {
	return `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><title>t</title><icon>data:image/png;base64,` +
		base64.StdEncoding.EncodeToString(tinyPNG()) +
		`</icon><entry><id>g1</id><title>One</title><link href="https://example.com/1"/></entry></feed>`
}

func newFeedReconciler(timeout time.Duration) *controller.FeedReconciler {
	cfg := fetch.Defaults()
	cfg.FetchTimeout = timeout
	cfg.PerHostInterval = time.Nanosecond
	fc := fetch.NewClient(cfg)
	fc.AllowHosts = []string{"127.0.0.1", "localhost"}
	return &controller.FeedReconciler{Client: k8sClient, Scheme: k8sClient.Scheme(), Fetch: fc, Cfg: cfg}
}

func forceDue(ctx context.Context, name string) {
	feed := &weirv1a1.Feed{}
	Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: "default"}, feed)).To(Succeed())
	past := metav1.NewTime(time.Now().Add(-48 * time.Hour))
	feed.Status.LastFetchTime = &past
	feed.Status.NextCheckTime = &past
	Expect(k8sClient.Status().Update(ctx, feed)).To(Succeed())
}

func outcomeCounts() map[string]float64 {
	out := map[string]float64{}
	for _, k := range []string{"changed", "unchanged", "failed", "retry_after"} {
		out[k] = testutil.ToFloat64(metrics.FetchOutcomes.WithLabelValues(k))
	}
	return out
}

func expectOne(before map[string]float64, want string) {
	for _, k := range []string{"changed", "unchanged", "failed", "retry_after"} {
		delta := testutil.ToFloat64(metrics.FetchOutcomes.WithLabelValues(k)) - before[k]
		if k == want {
			Expect(delta).To(Equal(1.0))
		} else {
			Expect(delta).To(Equal(0.0))
		}
	}
}

func errCount(reason string) float64 {
	return testutil.ToFloat64(metrics.FetchErrors.WithLabelValues(reason))
}

func readyReason(feed *weirv1a1.Feed) string {
	for _, c := range feed.Status.Conditions {
		if c.Type == "Ready" {
			return c.Reason
		}
	}
	return ""
}

func readyMessage(feed *weirv1a1.Feed) string {
	for _, c := range feed.Status.Conditions {
		if c.Type == "Ready" {
			return c.Message
		}
	}
	return ""
}
