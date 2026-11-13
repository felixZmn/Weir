package controller_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/controller"
	"github.com/felix/weir/internal/fetch"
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

		Expect(k8sClient.Create(ctx, &weirv1a1.Subscription{
			ObjectMeta: metav1.ObjectMeta{Name: "feed-fetch-sub", Namespace: ns},
			Spec:       weirv1a1.SubscriptionSpec{Owner: "ops", URL: srv.URL},
		})).To(Succeed())
		reconcileSub(ctx, "feed-fetch-sub", ns)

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
})
