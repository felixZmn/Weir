package feedbridge

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/urlhash"
)

// Bridge ensures and deletes shared Feed CRs for data-plane subscriptions.
type Bridge struct {
	Client    client.Client
	Namespace string
}

// EnsureFeed creates the Feed for rawURL if missing; returns normalized URL and feed name.
func (b *Bridge) EnsureFeed(ctx context.Context, rawURL string) (normalized, feedName string, err error) {
	normalized, feedName, err = urlhash.NameFromURL(rawURL)
	if err != nil {
		return "", "", err
	}
	key := types.NamespacedName{Namespace: b.Namespace, Name: feedName}
	var existing weirv1a1.Feed
	err = b.Client.Get(ctx, key, &existing)
	if err == nil {
		return normalized, feedName, nil
	}
	if !apierrors.IsNotFound(err) {
		return "", "", err
	}
	feed := &weirv1a1.Feed{
		ObjectMeta: metav1.ObjectMeta{
			Name:      feedName,
			Namespace: b.Namespace,
		},
		Spec: weirv1a1.FeedSpec{URL: rawURL},
	}
	if err := b.Client.Create(ctx, feed); err != nil {
		if apierrors.IsAlreadyExists(err) {
			return normalized, feedName, nil
		}
		return "", "", fmt.Errorf("create feed: %w", err)
	}
	return normalized, feedName, nil
}

// DeleteFeed removes the Feed CR by name (finalizer cleans items).
func (b *Bridge) DeleteFeed(ctx context.Context, feedName string) error {
	var feed weirv1a1.Feed
	key := types.NamespacedName{Namespace: b.Namespace, Name: feedName}
	if err := b.Client.Get(ctx, key, &feed); err != nil {
		return client.IgnoreNotFound(err)
	}
	return client.IgnoreNotFound(b.Client.Delete(ctx, &feed))
}

// CountCRSubscriptions counts non-deleting Subscription CRs for a normalized URL.
func CountCRSubscriptions(ctx context.Context, c client.Client, ns, normalized string) (int, error) {
	var list weirv1a1.SubscriptionList
	if err := c.List(ctx, &list, client.InNamespace(ns)); err != nil {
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
	return n, nil
}
