package controller

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/urlhash"
)

const subscriptionFinalizer = "weir.rss/subscription-finalizer"

// SubscriptionReconciler ensures Feed objects for Subscriptions.
type SubscriptionReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=weir.rss,resources=subscriptions,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=weir.rss,resources=subscriptions/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=weir.rss,resources=subscriptions/finalizers,verbs=update
// +kubebuilder:rbac:groups=weir.rss,resources=feeds,verbs=get;list;watch;create;update;patch;delete

func (r *SubscriptionReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	var sub weirv1a1.Subscription
	if err := r.Get(ctx, req.NamespacedName, &sub); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	normalized, feedName, err := urlhash.NameFromURL(sub.Spec.URL)
	if err != nil {
		logger.Error(err, "invalid subscription url")
		return ctrl.Result{}, nil
	}

	if !sub.DeletionTimestamp.IsZero() {
		return r.handleDelete(ctx, &sub, normalized, feedName)
	}

	if !controllerutil.ContainsFinalizer(&sub, subscriptionFinalizer) {
		controllerutil.AddFinalizer(&sub, subscriptionFinalizer)
		if err := r.Update(ctx, &sub); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{Requeue: true}, nil
	}

	feed := &weirv1a1.Feed{}
	err = r.Get(ctx, client.ObjectKey{Namespace: sub.Namespace, Name: feedName}, feed)
	if apierrors.IsNotFound(err) {
		feed = &weirv1a1.Feed{
			ObjectMeta: metav1.ObjectMeta{
				Name:      feedName,
				Namespace: sub.Namespace,
			},
			Spec: weirv1a1.FeedSpec{URL: sub.Spec.URL},
		}
		if err := r.Create(ctx, feed); err != nil {
			return ctrl.Result{}, err
		}
		logger.Info("created Feed", "feed", feedName, "normalized", normalized)
	} else if err != nil {
		return ctrl.Result{}, err
	} else {
		// Idempotent: existing Feed must match normalized identity
		existNorm, err := urlhash.Normalize(feed.Spec.URL)
		if err != nil || existNorm != normalized {
			return ctrl.Result{}, fmt.Errorf("feed %s url identity mismatch", feedName)
		}
	}

	desiredRef := &weirv1a1.ObjectRef{Name: feedName, Namespace: sub.Namespace}
	key := types.NamespacedName{Name: sub.Name, Namespace: sub.Namespace}
	if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		latest := &weirv1a1.Subscription{}
		if err := r.Get(ctx, key, latest); err != nil {
			return err
		}
		latest.Status.FeedRef = desiredRef
		return r.Status().Update(ctx, latest)
	}); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *SubscriptionReconciler) handleDelete(ctx context.Context, sub *weirv1a1.Subscription, normalized, feedName string) (ctrl.Result, error) {
	if !controllerutil.ContainsFinalizer(sub, subscriptionFinalizer) {
		return ctrl.Result{}, nil
	}
	// If no other Subscriptions reference this normalized URL, delete Feed.
	var list weirv1a1.SubscriptionList
	if err := r.List(ctx, &list, client.InNamespace(sub.Namespace)); err != nil {
		return ctrl.Result{}, err
	}
	others := 0
	for i := range list.Items {
		s := &list.Items[i]
		if s.Name == sub.Name && s.Namespace == sub.Namespace {
			continue
		}
		if s.DeletionTimestamp != nil {
			continue
		}
		n, err := urlhash.Normalize(s.Spec.URL)
		if err == nil && n == normalized {
			others++
		}
	}
	if others == 0 {
		feed := &weirv1a1.Feed{}
		err := r.Get(ctx, client.ObjectKey{Namespace: sub.Namespace, Name: feedName}, feed)
		if err == nil {
			if err := r.Delete(ctx, feed); err != nil && !apierrors.IsNotFound(err) {
				return ctrl.Result{}, err
			}
		} else if !apierrors.IsNotFound(err) {
			return ctrl.Result{}, err
		}
	}
	controllerutil.RemoveFinalizer(sub, subscriptionFinalizer)
	if err := r.Update(ctx, sub); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *SubscriptionReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&weirv1a1.Subscription{}).
		Complete(r)
}
