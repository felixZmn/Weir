package retire

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
)

func TestRetireClearsFinalizerAndKeepsFeed(t *testing.T) {
	if os.Getenv("ENVTEST") == "" && os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("set ENVTEST=1 or KUBEBUILDER_ASSETS to run envtest")
	}
	ctx := context.Background()
	testEnv := &envtest.Environment{
		CRDDirectoryPaths: []string{
			filepath.Join("..", "..", "config", "crd", "bases"),
			"testdata",
		},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := testEnv.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = testEnv.Stop() })

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := weirv1a1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	k8s, err := client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		t.Fatal(err)
	}

	const ns = "default"
	const depName = "weir-operator"
	replicas := int32(1)
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: depName, Namespace: ns},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "weir"}},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "weir"}},
				Spec: corev1.PodSpec{Containers: []corev1.Container{{
					Name:  "manager",
					Image: "example.com/weir:test",
				}}},
			},
		},
	}
	if err := k8s.Create(ctx, dep); err != nil {
		t.Fatal(err)
	}
	if err := k8s.Get(ctx, types.NamespacedName{Name: depName, Namespace: ns}, dep); err != nil {
		t.Fatal(err)
	}
	dep.Status.ObservedGeneration = dep.Generation
	dep.Status.Replicas = 1
	dep.Status.UpdatedReplicas = 1
	dep.Status.ReadyReplicas = 1
	dep.Status.UnavailableReplicas = 0
	if err := k8s.Status().Update(ctx, dep); err != nil {
		t.Fatal(err)
	}

	feed := &weirv1a1.Feed{
		ObjectMeta: metav1.ObjectMeta{Name: "feed-left", Namespace: ns},
		Spec:       weirv1a1.FeedSpec{URL: "https://example.com/left.xml"},
	}
	if err := k8s.Create(ctx, feed); err != nil {
		t.Fatal(err)
	}
	sub := &unstructured.Unstructured{}
	sub.SetGroupVersionKind(schema.GroupVersionKind{Group: "weir.rss", Version: "v1alpha1", Kind: "Subscription"})
	sub.SetNamespace(ns)
	sub.SetName("left")
	sub.SetFinalizers([]string{"weir.rss/subscription-finalizer"})
	sub.Object["spec"] = map[string]any{"url": "https://example.com/left.xml", "owner": "ops"}
	if err := k8s.Create(ctx, sub); err != nil {
		t.Fatal(err)
	}

	if err := Retire(ctx, cfg, ns, depName, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	err = k8s.Get(ctx, types.NamespacedName{Name: "feed-left", Namespace: ns}, &weirv1a1.Feed{})
	if err != nil {
		t.Fatalf("feed: %v", err)
	}
	crd := &unstructured.Unstructured{}
	crd.SetGroupVersionKind(schema.GroupVersionKind{Group: "apiextensions.k8s.io", Version: "v1", Kind: "CustomResourceDefinition"})
	err = k8s.Get(ctx, client.ObjectKey{Name: "subscriptions.weir.rss"}, crd)
	if !apierrors.IsNotFound(err) {
		t.Fatalf("crd still present: %v", err)
	}
	if err := Retire(ctx, cfg, ns, depName, 5*time.Second); err != nil {
		t.Fatalf("second retire: %v", err)
	}
}
