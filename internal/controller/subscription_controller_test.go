package controller_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/controller"
	"github.com/felix/weir/internal/urlhash"
)

func reconcileSub(ctx context.Context, name, ns string) {
	r := &controller.SubscriptionReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
	req := ctrl.Request{NamespacedName: types.NamespacedName{Name: name, Namespace: ns}}
	_, err := r.Reconcile(ctx, req)
	Expect(err).NotTo(HaveOccurred())
	_, err = r.Reconcile(ctx, req)
	Expect(err).NotTo(HaveOccurred())
}

var _ = Describe("SubscriptionReconciler", func() {
	It("ensures one Feed for a Subscription URL", func() {
		ctx := context.Background()
		ns := "default"
		url := "https://example.com/feed-us1.xml"
		_, feedName, err := urlhash.NameFromURL(url)
		Expect(err).NotTo(HaveOccurred())

		sub := &weirv1a1.Subscription{
			ObjectMeta: metav1.ObjectMeta{Name: "us1-alice", Namespace: ns},
			Spec:       weirv1a1.SubscriptionSpec{Owner: "alice", URL: url},
		}
		Expect(k8sClient.Create(ctx, sub)).To(Succeed())
		reconcileSub(ctx, "us1-alice", ns)

		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: ns}, feed)).To(Succeed())
		Expect(feed.Spec.URL).To(Equal(url))
	})

	It("converges two Subscriptions to one Feed", func() {
		ctx := context.Background()
		ns := "default"
		url := "https://example.com/shared-feed.xml"
		_, feedName, err := urlhash.NameFromURL(url)
		Expect(err).NotTo(HaveOccurred())

		Expect(k8sClient.Create(ctx, &weirv1a1.Subscription{
			ObjectMeta: metav1.ObjectMeta{Name: "us2-alice", Namespace: ns},
			Spec:       weirv1a1.SubscriptionSpec{Owner: "alice", URL: url},
		})).To(Succeed())
		Expect(k8sClient.Create(ctx, &weirv1a1.Subscription{
			ObjectMeta: metav1.ObjectMeta{Name: "us2-bob", Namespace: ns},
			Spec:       weirv1a1.SubscriptionSpec{Owner: "bob", URL: url},
		})).To(Succeed())
		reconcileSub(ctx, "us2-alice", ns)
		reconcileSub(ctx, "us2-bob", ns)

		var feeds weirv1a1.FeedList
		Expect(k8sClient.List(ctx, &feeds, client.InNamespace(ns))).To(Succeed())
		count := 0
		for _, f := range feeds.Items {
			if f.Name == feedName {
				count++
			}
		}
		Expect(count).To(Equal(1))
	})

	It("keeps Feed when non-last Subscription is deleted", func() {
		ctx := context.Background()
		ns := "default"
		url := "https://example.com/gc-feed.xml"
		_, feedName, err := urlhash.NameFromURL(url)
		Expect(err).NotTo(HaveOccurred())

		Expect(k8sClient.Create(ctx, &weirv1a1.Subscription{
			ObjectMeta: metav1.ObjectMeta{Name: "us3-a", Namespace: ns},
			Spec:       weirv1a1.SubscriptionSpec{Owner: "a", URL: url},
		})).To(Succeed())
		Expect(k8sClient.Create(ctx, &weirv1a1.Subscription{
			ObjectMeta: metav1.ObjectMeta{Name: "us3-b", Namespace: ns},
			Spec:       weirv1a1.SubscriptionSpec{Owner: "b", URL: url},
		})).To(Succeed())
		reconcileSub(ctx, "us3-a", ns)
		reconcileSub(ctx, "us3-b", ns)

		sub := &weirv1a1.Subscription{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "us3-a", Namespace: ns}, sub)).To(Succeed())
		Expect(k8sClient.Delete(ctx, sub)).To(Succeed())
		reconcileSub(ctx, "us3-a", ns)

		feed := &weirv1a1.Feed{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedName, Namespace: ns}, feed)).To(Succeed())
	})
})
