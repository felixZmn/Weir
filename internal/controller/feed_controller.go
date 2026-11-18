package controller

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/fetch"
	"github.com/felix/weir/internal/metrics"
	"github.com/felix/weir/internal/parse"
	"github.com/felix/weir/internal/sanitize"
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
}

// +kubebuilder:rbac:groups=weir.rss,resources=feeds,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=weir.rss,resources=feeds/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=weir.rss,resources=feeds/finalizers,verbs=update
// +kubebuilder:rbac:groups=weir.rss,resources=subscriptions,verbs=get;list;watch

func (r *FeedReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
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
		return ctrl.Result{Requeue: true}, nil
	}

	normalized, expectName, err := urlhash.NameFromURL(feed.Spec.URL)
	if err != nil {
		return r.fail(ctx, &feed, "ParseFailed", err.Error(), false)
	}
	if feed.Name != expectName {
		return r.fail(ctx, &feed, "IdentityMismatch", "feed name must match url hash", false)
	}
	if feed.Status.NormalizedURL != "" && feed.Status.NormalizedURL != normalized {
		return r.fail(ctx, &feed, "ImmutableURL", "spec.url normalized identity changed", false)
	}

	subs, err := r.countSubscriptions(ctx, feed.Namespace, normalized)
	if err != nil {
		return ctrl.Result{}, err
	}
	if subs == 0 {
		// Orphan — delete self
		if err := r.Delete(ctx, &feed); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	interval := r.Cfg.DefaultInterval
	if feed.Spec.IntervalSeconds != nil {
		sec := *feed.Spec.IntervalSeconds
		if sec < 60 {
			sec = 60
		}
		interval = time.Duration(sec) * time.Second
	}

	start := time.Now()
	res, err := r.Fetch.Get(ctx, feed.Spec.URL, feed.Status.ETag, feed.Status.LastModified)
	metrics.FetchDuration.WithLabelValues(feed.Name).Observe(time.Since(start).Seconds())
	now := metav1.Now()
	feed.Status.LastFetchTime = &now
	feed.Status.NormalizedURL = normalized
	feed.Status.ObservedGeneration = feed.Generation

	if err != nil {
		reason := reasonFromErr(err)
		metrics.FetchOutcomes.WithLabelValues("error").Inc()
		metrics.FetchErrors.WithLabelValues(reason).Inc()
		feed.Status.ErrorCount++
		feed.Status.ConsecutiveFails++
		meta.SetStatusCondition(&feed.Status.Conditions, metav1.Condition{
			Type:               "Ready",
			Status:             metav1.ConditionFalse,
			Reason:             reason,
			Message:            err.Error(),
			ObservedGeneration: feed.Generation,
		})
		if err := r.patchStatus(ctx, &feed); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: r.backoff(feed.Status.ConsecutiveFails)}, nil
	}

	if res.NotModified {
		metrics.FetchOutcomes.WithLabelValues("not_modified").Inc()
		feed.Status.LastSuccessTime = &now
		feed.Status.ConsecutiveFails = 0
		if res.ETag != "" {
			feed.Status.ETag = res.ETag
		}
		if res.LastModified != "" {
			feed.Status.LastModified = res.LastModified
		}
		meta.SetStatusCondition(&feed.Status.Conditions, metav1.Condition{
			Type:               "Ready",
			Status:             metav1.ConditionTrue,
			Reason:             "NotModified",
			Message:            "conditional GET returned 304",
			ObservedGeneration: feed.Generation,
		})
		if err := r.patchStatus(ctx, &feed); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: interval}, nil
	}

	items, err := parse.ParseBody(res.Body)
	if err != nil {
		metrics.FetchOutcomes.WithLabelValues("parse_error").Inc()
		metrics.FetchErrors.WithLabelValues("ParseFailed").Inc()
		feed.Status.ErrorCount++
		feed.Status.ConsecutiveFails++
		meta.SetStatusCondition(&feed.Status.Conditions, metav1.Condition{
			Type:               "Ready",
			Status:             metav1.ConditionFalse,
			Reason:             "ParseFailed",
			Message:            err.Error(),
			ObservedGeneration: feed.Generation,
		})
		if err := r.patchStatus(ctx, &feed); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: r.backoff(feed.Status.ConsecutiveFails)}, nil
	}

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
	if r.Store != nil && len(storeItems) > 0 {
		if err := r.Store.UpsertItems(ctx, storeItems); err != nil {
			logger.Error(err, "upsert items")
			return ctrl.Result{}, err
		}
	}
	var count int64
	if r.Store != nil {
		count, err = r.Store.CountByFeed(ctx, feedID)
		if err != nil {
			return ctrl.Result{}, err
		}
	} else {
		count = feed.Status.ItemCount + int64(len(storeItems))
	}

	metrics.FetchOutcomes.WithLabelValues("success").Inc()
	feed.Status.ItemCount = count
	feed.Status.LastSuccessTime = &now
	feed.Status.ConsecutiveFails = 0
	feed.Status.ETag = res.ETag
	feed.Status.LastModified = res.LastModified
	meta.SetStatusCondition(&feed.Status.Conditions, metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionTrue,
		Reason:             "Fetched",
		Message:            fmt.Sprintf("stored %d items from last parse; cumulative %d", len(items), count),
		ObservedGeneration: feed.Generation,
	})
	if err := r.patchStatus(ctx, &feed); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: interval}, nil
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

func (r *FeedReconciler) finalize(ctx context.Context, feed *weirv1a1.Feed) (ctrl.Result, error) {
	if !controllerutil.ContainsFinalizer(feed, feedFinalizer) {
		return ctrl.Result{}, nil
	}
	if r.Store != nil {
		feedID := feed.Namespace + "/" + feed.Name
		if err := r.Store.DeleteByFeed(ctx, feedID); err != nil {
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
	// Feature 002: data-plane subscriptions also keep a Feed alive.
	if r.Store != nil {
		pgN, err := r.Store.CountSubscriptionsByNormalizedURL(ctx, normalized)
		if err != nil {
			return 0, err
		}
		n += int(pgN)
	}
	return n, nil
}

func (r *FeedReconciler) fail(ctx context.Context, feed *weirv1a1.Feed, reason, msg string, requeue bool) (ctrl.Result, error) {
	meta.SetStatusCondition(&feed.Status.Conditions, metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionFalse,
		Reason:             reason,
		Message:            msg,
		ObservedGeneration: feed.Generation,
	})
	if err := r.patchStatus(ctx, feed); err != nil && !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}
	if requeue {
		return ctrl.Result{RequeueAfter: r.backoff(1)}, nil
	}
	return ctrl.Result{}, nil
}

func (r *FeedReconciler) backoff(fails int32) time.Duration {
	if fails < 1 {
		fails = 1
	}
	d := float64(r.Cfg.BackoffInitial) * math.Pow(r.Cfg.BackoffFactor, float64(fails-1))
	if time.Duration(d) > r.Cfg.BackoffCap {
		return r.Cfg.BackoffCap
	}
	return time.Duration(d)
}

func reasonFromErr(err error) string {
	s := err.Error()
	for _, p := range []string{"BlockedTarget", "SizeLimit", "Timeout", "ParseFailed", "FetchFailed"} {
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
	return ctrl.NewControllerManagedBy(mgr).
		For(&weirv1a1.Feed{}).
		Complete(r)
}
