// Package retire deletes the Subscription custom resource definition after
// the operator that no longer watches it is ready.
package retire

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const crdName = "subscriptions.weir.rss"

// Retire waits until the named operator Deployment is ready, clears finalizers
// on any Subscription objects, and deletes CRD subscriptions.weir.rss.
// A missing CRD is success. Feeds and the library are left untouched.
func Retire(ctx context.Context, cfg *rest.Config, namespace, deploymentName string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		return err
	}
	c, err := client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		return err
	}
	if err := waitReady(ctx, c, namespace, deploymentName); err != nil {
		return err
	}

	crd := &unstructured.Unstructured{}
	crd.SetGroupVersionKind(schema.GroupVersionKind{
		Group: "apiextensions.k8s.io", Version: "v1", Kind: "CustomResourceDefinition",
	})
	crd.SetName(crdName)
	if err := c.Get(ctx, client.ObjectKey{Name: crdName}, crd); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}

	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(schema.GroupVersionKind{Group: "weir.rss", Version: "v1alpha1", Kind: "SubscriptionList"})
	if err := c.List(ctx, list); err != nil {
		return err
	}
	patch := client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"finalizers":null}}`))
	for i := range list.Items {
		item := &list.Items[i]
		if len(item.GetFinalizers()) == 0 {
			continue
		}
		if err := c.Patch(ctx, item, patch); err != nil && !apierrors.IsNotFound(err) {
			return err
		}
	}
	if err := c.Delete(ctx, crd); err != nil && !apierrors.IsNotFound(err) {
		return err
	}
	return waitGone(ctx, c, crd)
}

func waitReady(ctx context.Context, c client.Client, namespace, name string) error {
	key := client.ObjectKey{Namespace: namespace, Name: name}
	for {
		var dep appsv1.Deployment
		err := c.Get(ctx, key, &dep)
		if err == nil && deploymentReady(&dep) {
			return nil
		}
		if ctx.Err() != nil {
			if err != nil {
				return fmt.Errorf("operator deployment not ready: %w", ctx.Err())
			}
			return fmt.Errorf("operator deployment not ready: %w", ctx.Err())
		}
		timer := time.NewTimer(50 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("operator deployment not ready: %w", ctx.Err())
		case <-timer.C:
		}
	}
}

func deploymentReady(dep *appsv1.Deployment) bool {
	want := int32(1)
	if dep.Spec.Replicas != nil {
		want = *dep.Spec.Replicas
	}
	return dep.Generation > 0 &&
		dep.Status.ObservedGeneration >= dep.Generation &&
		dep.Status.UpdatedReplicas == want &&
		dep.Status.ReadyReplicas == want &&
		dep.Status.UnavailableReplicas == 0
}

func waitGone(ctx context.Context, c client.Client, crd *unstructured.Unstructured) error {
	for {
		err := c.Get(ctx, client.ObjectKey{Name: crdName}, crd)
		if apierrors.IsNotFound(err) {
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("subscription CRD delete: %w", ctx.Err())
		}
		timer := time.NewTimer(50 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("subscription CRD delete: %w", ctx.Err())
		case <-timer.C:
		}
	}
}
