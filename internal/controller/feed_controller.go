package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/fetch"
	"github.com/felix/weir/internal/icon"
	"github.com/felix/weir/internal/metrics"
	"github.com/felix/weir/internal/parse"
	"github.com/felix/weir/internal/sanitize"
	"github.com/felix/weir/internal/schedule"
	"github.com/felix/weir/internal/store"
	"github.com/felix/weir/internal/urlhash"
)

const feedFinalizer = "weir.rss/feed-finalizer"

// FeedReconciler fetches feeds and persists items.
type FeedReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Store  *store.Store
	Fetch  *fetch.Client
	Cfg    fetch.Config
	Gate   *fetch.Gate
	// IconBudget bounds icon collection. Zero uses 5 seconds.
	IconBudget time.Duration
	gateOnce   sync.Once
}

// +kubebuilder:rbac:groups=weir.rss,resources=feeds,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=weir.rss,resources=feeds/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=weir.rss,resources=feeds/finalizers,verbs=update
// +kubebuilder:rbac:groups=weir.rss,resources=subscriptions,verbs=get;list;watch

func (r *FeedReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var feed weirv1a1.Feed
	if err := r.Get(ctx, req.NamespacedName, &feed); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !feed.DeletionTimestamp.IsZero() {
		return r.finalize(ctx, &feed)
	}

	if !controllerutil.ContainsFinalizer(&feed, feedFinalizer) {
		controllerutil.AddFinalizer(&feed, feedFinalizer)
		if err := r.Update(ctx, &feed); err != nil {
			return ctrl.Result{}, err
		}
		if feed.Status.LastFetchTime == nil && feed.Status.ScheduleReason == "" {
			noteSchedule(&feed, schedule.ReasonFirst, time.Time{})
			if err := r.patchStatus(ctx, &feed); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{Requeue: true}, nil
	}

	normalized, expectName, err := urlhash.NameFromURL(feed.Spec.URL)
	if err != nil {
		return r.fail(ctx, &feed, "ParseFailed", err.Error())
	}
	if feed.Name != expectName {
		return r.fail(ctx, &feed, "IdentityMismatch", "feed name must match url hash")
	}
	if feed.Status.NormalizedURL != "" && feed.Status.NormalizedURL != normalized {
		return r.fail(ctx, &feed, "ImmutableURL", "spec.url normalized identity changed")
	}

	subs, err := r.countSubscriptions(ctx, feed.Namespace, normalized)
	if err != nil {
		return ctrl.Result{}, err
	}
	if subs == 0 {
		if err := r.Delete(ctx, &feed); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	now := time.Now()
	if feed.Status.LastFetchTime != nil && feed.Status.NextCheckTime != nil && now.Before(feed.Status.NextCheckTime.Time) {
		gap := schedule.Format(feed.Status.NextCheckTime.Time.Sub(feed.Status.LastFetchTime.Time))
		comment := feed.Status.ScheduleReason
		if feed.Status.Schedule != gap || (comment != "" && feed.Status.ScheduleComment != comment) {
			feed.Status.Schedule = gap
			if comment != "" {
				feed.Status.ScheduleComment = comment
			}
			if err := r.patchStatus(ctx, &feed); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{RequeueAfter: time.Until(feed.Status.NextCheckTime.Time)}, nil
	}
	if feed.Status.LastFetchTime != nil && feed.Status.NextCheckTime == nil {
		d := r.decision(&feed)
		if !d.DueNow && now.Before(d.Next) {
			when := metav1.NewTime(d.Next)
			feed.Status.NextCheckTime = &when
			noteSchedule(&feed, d.Reason, d.Next)
			if err := r.patchStatus(ctx, &feed); err != nil {
				return ctrl.Result{}, err
			}
			return ctrl.Result{RequeueAfter: time.Until(d.Next)}, nil
		}
	}

	host := feedHost(feed.Spec.URL)
	g := r.gate()
	if !g.TryStart(host, time.Now()) {
		feed.Status.ScheduleReason = schedule.ReasonSite
		feed.Status.ScheduleComment = schedule.ReasonSite
		if feed.Status.Schedule == "" && feed.Status.LastFetchTime != nil && feed.Status.NextCheckTime != nil {
			feed.Status.Schedule = schedule.Format(feed.Status.NextCheckTime.Time.Sub(feed.Status.LastFetchTime.Time))
		}
		if err := r.patchStatus(ctx, &feed); err != nil {
			return ctrl.Result{}, err
		}
		wait := time.Until(g.NextStart(host, time.Now()))
		if wait < time.Second {
			wait = time.Second
		}
		return ctrl.Result{RequeueAfter: wait}, nil
	}
	defer g.Release(host)

	if err := r.check(ctx, &feed, normalized); err != nil {
		return ctrl.Result{}, err
	}
	d := r.decision(&feed)
	if d.Next.IsZero() {
		floor := r.Cfg.Floor
		if floor <= 0 {
			floor = fetch.Defaults().Floor
		}
		d.Next = time.Now().Add(floor)
		if d.Reason == "" {
			d.Reason = schedule.ReasonDefault
		}
	}
	when := metav1.NewTime(d.Next)
	feed.Status.NextCheckTime = &when
	noteSchedule(&feed, d.Reason, d.Next)
	if err := r.patchStatus(ctx, &feed); err != nil {
		return ctrl.Result{}, err
	}
	wait := time.Until(d.Next)
	if wait < time.Second {
		wait = time.Second
	}
	return ctrl.Result{RequeueAfter: wait}, nil
}

func (r *FeedReconciler) check(ctx context.Context, feed *weirv1a1.Feed, normalized string) error {
	logger := log.FromContext(ctx)
	start := time.Now()
	res, err := r.Fetch.Get(ctx, feed.Spec.URL, feed.Status.ETag, feed.Status.LastModified)
	metrics.FetchDuration.WithLabelValues(feed.Name).Observe(time.Since(start).Seconds())
	now := metav1.Now()
	feed.Status.LastFetchTime = &now
	feed.Status.NormalizedURL = normalized
	feed.Status.ObservedGeneration = feed.Generation
	if err != nil {
		r.noteFailure(feed, err)
		return nil
	}
	if res.NotModified {
		r.noteNotModified(ctx, feed, res)
		return nil
	}
	items, hints, err := parse.ParseDocument(res.Body)
	if err != nil {
		r.noteParse(feed)
		return nil
	}
	return r.noteFetched(ctx, logger, feed, res, items, hints)
}

func (r *FeedReconciler) noteFailure(feed *weirv1a1.Feed, err error) {
	reason := "FetchFailed"
	msg := "could not connect"
	outcome := "failed"
	countError := true
	var se *fetch.StatusError
	if errors.As(err, &se) {
		feed.Status.ServerWaitSeconds = 0
		switch se.Status {
		case http.StatusNotFound, http.StatusGone:
			feed.Status.ConsecutiveNotFound++
			if feed.Status.ConsecutiveNotFound >= 3 {
				reason = "Unavailable"
				msg = "feed address is unavailable"
			} else {
				reason = "NotFound"
				msg = "not found"
			}
		case http.StatusUnauthorized, http.StatusForbidden:
			feed.Status.ConsecutiveNotFound = 0
			reason = "AccessRefused"
			msg = "access refused"
		case http.StatusTooManyRequests:
			feed.Status.ConsecutiveNotFound = 0
			reason = "ServerError"
			msg = "server asked to wait"
			outcome = "retry_after"
			countError = false
			if se.RetryAfter > 0 {
				feed.Status.ServerWaitSeconds = int64(se.RetryAfter / time.Second)
			}
		case http.StatusServiceUnavailable:
			feed.Status.ConsecutiveNotFound = 0
			reason = "ServerError"
			if se.RetryAfter > 0 {
				msg = "server asked to wait"
				outcome = "retry_after"
				countError = false
				feed.Status.ServerWaitSeconds = int64(se.RetryAfter / time.Second)
			} else {
				msg = "server error"
			}
		default:
			feed.Status.ConsecutiveNotFound = 0
			if se.Status >= 500 {
				reason = "ServerError"
				msg = "server error"
			}
		}
	} else {
		feed.Status.ConsecutiveNotFound = 0
		feed.Status.ServerWaitSeconds = 0
		reason = reasonFromErr(err)
		switch reason {
		case "Timeout":
			msg = "timed out"
		case "SizeLimit":
			msg = "too large"
		case "BlockedTarget":
			msg = "blocked address"
		case "RedirectLimit":
			msg = "too many redirects"
		default:
			reason = "FetchFailed"
			msg = "could not connect"
		}
	}
	feed.Status.ErrorCount++
	feed.Status.ConsecutiveFails++
	metrics.FetchOutcomes.WithLabelValues(outcome).Inc()
	if countError {
		metrics.FetchErrors.WithLabelValues(reason).Inc()
	}
	setReady(feed, metav1.ConditionFalse, reason, msg)
}

func (r *FeedReconciler) noteNotModified(ctx context.Context, feed *weirv1a1.Feed, res *fetch.Result) {
	metrics.FetchOutcomes.WithLabelValues("unchanged").Inc()
	feed.Status.LastSuccessTime = feed.Status.LastFetchTime
	feed.Status.ConsecutiveFails = 0
	feed.Status.ConsecutiveNotFound = 0
	feed.Status.ServerWaitSeconds = 0
	feed.Status.QuietStreak++
	if res.ETag != "" {
		feed.Status.ETag = res.ETag
	}
	if res.LastModified != "" {
		feed.Status.LastModified = res.LastModified
	}
	applyCache(feed, res)
	setReady(feed, metav1.ConditionTrue, "NotModified", "not modified")
	r.collectIcon(ctx, feed, nil, true)
}

func (r *FeedReconciler) noteParse(feed *weirv1a1.Feed) {
	metrics.FetchOutcomes.WithLabelValues("failed").Inc()
	metrics.FetchErrors.WithLabelValues("ParseFailed").Inc()
	feed.Status.ErrorCount++
	feed.Status.ConsecutiveFails++
	feed.Status.ConsecutiveNotFound = 0
	feed.Status.ServerWaitSeconds = 0
	setReady(feed, metav1.ConditionFalse, "ParseFailed", "unreadable document")
}

func (r *FeedReconciler) noteFetched(ctx context.Context, logger interface {
	Error(error, string, ...interface{})
}, feed *weirv1a1.Feed, res *fetch.Result, items []parse.Item, hints parse.Hints) error {
	applyHints(feed, hints)
	applyCache(feed, res)
	feedID := feed.Namespace + "/" + feed.Name
	storeItems := make([]store.Item, 0, len(items))
	for _, it := range items {
		storeItems = append(storeItems, store.Item{
			FeedID:      feedID,
			ItemKey:     it.Key,
			Title:       it.Title,
			Link:        it.Link,
			PublishedAt: it.PublishedAt,
			ContentHTML: sanitize.HTML(it.ContentHTML),
			RawGUID:     it.RawGUID,
		})
	}
	changed := len(storeItems) > 0
	if r.Store != nil && len(storeItems) > 0 {
		var err error
		changed, err = r.Store.UpsertItems(ctx, storeItems)
		if err != nil {
			logger.Error(err, "upsert items")
			return err
		}
	}
	if len(storeItems) == 0 {
		changed = false
	}
	var count int64
	if r.Store != nil {
		var err error
		count, err = r.Store.CountByFeed(ctx, feedID)
		if err != nil {
			return err
		}
	} else if changed {
		count = feed.Status.ItemCount + int64(len(storeItems))
	} else {
		count = feed.Status.ItemCount
	}
	feed.Status.ItemCount = count
	feed.Status.LastSuccessTime = feed.Status.LastFetchTime
	feed.Status.ConsecutiveFails = 0
	feed.Status.ConsecutiveNotFound = 0
	feed.Status.ServerWaitSeconds = 0
	feed.Status.ETag = res.ETag
	feed.Status.LastModified = res.LastModified
	if changed {
		feed.Status.QuietStreak = 0
		metrics.FetchOutcomes.WithLabelValues("changed").Inc()
		setReady(feed, metav1.ConditionTrue, "Fetched", fmt.Sprintf("stored articles from this check (%d)", len(items)))
	} else {
		feed.Status.QuietStreak++
		metrics.FetchOutcomes.WithLabelValues("unchanged").Inc()
		setReady(feed, metav1.ConditionTrue, "Unchanged", "nothing new")
	}
	r.collectIcon(ctx, feed, res.Body, false)
	return nil
}

func applyHints(feed *weirv1a1.Feed, hints parse.Hints) {
	if hints.DocumentInterval > 0 {
		feed.Status.DocumentIntervalSeconds = int64(hints.DocumentInterval / time.Second)
	}
	if hints.HasSkip {
		feed.Status.SkipHours = hints.SkipHours
		feed.Status.SkipDays = hints.SkipDays
	}
}

func applyCache(feed *weirv1a1.Feed, res *fetch.Result) {
	if d, ok := fetch.CacheInterval(res.CacheControl, res.Expires, time.Now()); ok {
		feed.Status.CacheIntervalSeconds = int64(d / time.Second)
	}
}

func setReady(feed *weirv1a1.Feed, status metav1.ConditionStatus, reason, msg string) {
	meta.SetStatusCondition(&feed.Status.Conditions, metav1.Condition{
		Type:               "Ready",
		Status:             status,
		Reason:             reason,
		Message:            msg,
		ObservedGeneration: feed.Generation,
	})
}

func (r *FeedReconciler) decision(feed *weirv1a1.Feed) schedule.Decision {
	in := schedule.Input{
		ConsecutiveFails:    feed.Status.ConsecutiveFails,
		ConsecutiveNotFound: feed.Status.ConsecutiveNotFound,
		QuietStreak:         feed.Status.QuietStreak,
		DocumentInterval:    time.Duration(feed.Status.DocumentIntervalSeconds) * time.Second,
		CacheInterval:       time.Duration(feed.Status.CacheIntervalSeconds) * time.Second,
		ServerWait:          time.Duration(feed.Status.ServerWaitSeconds) * time.Second,
		SkipHours:           feed.Status.SkipHours,
		SkipDays:            feed.Status.SkipDays,
	}
	if feed.Status.LastFetchTime != nil {
		t := feed.Status.LastFetchTime.Time
		in.LastFetch = &t
	}
	if c := meta.FindStatusCondition(feed.Status.Conditions, "Ready"); c != nil && c.Reason == "BlockedTarget" && feed.Status.ConsecutiveFails > 0 {
		in.Blocked = true
	}
	lim := schedule.Limits{Floor: r.Cfg.Floor, Ceiling: r.Cfg.Ceiling, Default: r.Cfg.DefaultInterval}
	if lim.Floor <= 0 || lim.Ceiling <= 0 || lim.Default <= 0 {
		d := fetch.Defaults()
		lim = schedule.Limits{Floor: d.Floor, Ceiling: d.Ceiling, Default: d.DefaultInterval}
	}
	return schedule.Decide(feed.Name, in, lim)
}

func (r *FeedReconciler) gate() *fetch.Gate {
	r.gateOnce.Do(func() {
		if r.Gate == nil {
			n := r.Cfg.MaxConcurrent
			gap := r.Cfg.PerHostInterval
			if n < 1 || gap <= 0 {
				d := fetch.Defaults()
				if n < 1 {
					n = d.MaxConcurrent
				}
				if gap <= 0 {
					gap = d.PerHostInterval
				}
			}
			r.Gate = fetch.NewGate(n, gap)
		}
	})
	return r.Gate
}

func noteSchedule(feed *weirv1a1.Feed, reason string, next time.Time) {
	feed.Status.ScheduleReason = reason
	feed.Status.ScheduleComment = reason
	if feed.Status.LastFetchTime == nil || next.IsZero() {
		feed.Status.Schedule = "now"
		return
	}
	feed.Status.Schedule = schedule.Format(next.Sub(feed.Status.LastFetchTime.Time))
}

func feedHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if h := u.Hostname(); h != "" {
		return h
	}
	return raw
}

// patchStatus writes Feed status with conflict retries so concurrent Subscription
// reconciles do not surface noisy "object has been modified" errors.
func (r *FeedReconciler) patchStatus(ctx context.Context, feed *weirv1a1.Feed) error {
	desired := feed.Status.DeepCopy()
	key := types.NamespacedName{Name: feed.Name, Namespace: feed.Namespace}
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		latest := &weirv1a1.Feed{}
		if err := r.Get(ctx, key, latest); err != nil {
			return err
		}
		latest.Status = *desired
		return r.Status().Update(ctx, latest)
	})
}

func (r *FeedReconciler) collectIcon(ctx context.Context, feed *weirv1a1.Feed, body []byte, replay bool) {
	if r.Store == nil || r.Fetch == nil {
		return
	}
	budget := r.IconBudget
	if budget <= 0 {
		budget = 5 * time.Second
	}
	ictx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	feedID := feed.Namespace + "/" + feed.Name
	prevRow, err := r.Store.GetFeedIcon(ictx, feedID)
	if err != nil {
		log.FromContext(ctx).Error(err, "load feed icon")
		return
	}
	if replay && prevRow == nil {
		metrics.IconResults.WithLabelValues(icon.ResultAbsent).Inc()
		return
	}
	var prev *icon.Row
	if prevRow != nil {
		parsed := iconFromStore(prevRow)
		prev = &parsed
	}
	next, result := icon.Collect(ictx, icon.ClientGetter{Client: r.Fetch}, feed.Spec.URL, body, prev, replay)
	if next.Candidates == nil {
		next.Candidates = []icon.StoredCandidate{}
	}
	raw, err := json.Marshal(next.Candidates)
	if err != nil {
		log.FromContext(ctx).Error(err, "encode icon candidates")
		return
	}
	if err := r.Store.SaveFeedIcon(ictx, store.FeedIcon{
		FeedID:        feedID,
		Content:       next.Content,
		MediaType:     next.MediaType,
		SourceKind:    next.SourceKind,
		SourceURL:     next.SourceURL,
		ContentSHA256: next.Hash,
		WebsiteURL:    next.WebsiteURL,
		Candidates:    raw,
	}); err != nil {
		log.FromContext(ctx).Error(err, "save feed icon")
		return
	}
	if result != "" {
		metrics.IconResults.WithLabelValues(result).Inc()
	}
}

func iconFromStore(row *store.FeedIcon) icon.Row {
	var cands []icon.StoredCandidate
	if len(row.Candidates) > 0 {
		_ = json.Unmarshal(row.Candidates, &cands)
	}
	return icon.Row{
		Content:    row.Content,
		MediaType:  row.MediaType,
		SourceKind: row.SourceKind,
		SourceURL:  row.SourceURL,
		Hash:       row.ContentSHA256,
		WebsiteURL: row.WebsiteURL,
		Candidates: cands,
	}
}

func (r *FeedReconciler) finalize(ctx context.Context, feed *weirv1a1.Feed) (ctrl.Result, error) {
	if !controllerutil.ContainsFinalizer(feed, feedFinalizer) {
		return ctrl.Result{}, nil
	}
	if r.Store != nil {
		feedID := feed.Namespace + "/" + feed.Name
		if err := r.Store.DeleteByFeed(ctx, feedID); err != nil {
			return ctrl.Result{}, err
		}
		if err := r.Store.DeleteFeedIcon(ctx, feedID); err != nil {
			return ctrl.Result{}, err
		}
	}
	controllerutil.RemoveFinalizer(feed, feedFinalizer)
	if err := r.Update(ctx, feed); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *FeedReconciler) countSubscriptions(ctx context.Context, ns, normalized string) (int, error) {
	var list weirv1a1.SubscriptionList
	if err := r.List(ctx, &list, client.InNamespace(ns)); err != nil {
		return 0, err
	}
	n := 0
	for i := range list.Items {
		s := &list.Items[i]
		if s.DeletionTimestamp != nil {
			continue
		}
		norm, err := urlhash.Normalize(s.Spec.URL)
		if err == nil && norm == normalized {
			n++
		}
	}
	if r.Store != nil {
		pgN, err := r.Store.CountSubscriptionsByNormalizedURL(ctx, normalized)
		if err != nil {
			return 0, err
		}
		n += int(pgN)
	}
	return n, nil
}

func (r *FeedReconciler) fail(ctx context.Context, feed *weirv1a1.Feed, reason, msg string) (ctrl.Result, error) {
	setReady(feed, metav1.ConditionFalse, reason, msg)
	if err := r.patchStatus(ctx, feed); err != nil && !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func reasonFromErr(err error) string {
	s := err.Error()
	for _, p := range []string{"BlockedTarget", "SizeLimit", "Timeout", "ParseFailed", "RedirectLimit", "FetchFailed"} {
		if strings.HasPrefix(s, p) || strings.Contains(s, p+":") {
			return p
		}
	}
	if strings.Contains(s, "context deadline") || strings.Contains(s, "Timeout") {
		return "Timeout"
	}
	return "FetchFailed"
}

func (r *FeedReconciler) SetupWithManager(mgr ctrl.Manager) error {
	n := r.Cfg.MaxConcurrent
	if n < 1 {
		n = fetch.Defaults().MaxConcurrent
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&weirv1a1.Feed{}).
		WithOptions(controller.Options{MaxConcurrentReconciles: n}).
		Complete(r)
}
