# Contract: Retired Subscription Kind

**Feature**: `008-remove-subscription-cr` | **Date**: 2026-11-26

## Kind

| | |
|---|---|
| Group / version | `weir.rss/v1alpha1` |
| Kind | `Subscription` |
| Plural | `subscriptions` |
| CRD name | `subscriptions.weir.rss` |

After install or upgrade this CRD is absent. `kubectl get subscriptions`
reports that the kind is not found. `kubectl get feeds` still lists feeds.

Applying a manifest with `kind: Subscription` fails and creates no Feed.
The apply does not recreate the CRD.

## Chart

`charts/weir/crds/` contains the Feed CRD only.

The operator Role and the API Role grant `feeds` and do not grant
`subscriptions`.

A post-install, post-upgrade Job runs the operator image with
`--retire-subscription-crd`:

1. Wait until the operator Deployment is rolled out and ready.
2. If CRD `subscriptions.weir.rss` does not exist, exit 0.
3. On every remaining object, clear finalizers. Do not delete those
   objects' Feeds from this step.
4. Delete the CRD and wait until it is gone.

The Job uses its own ServiceAccount. That account may delete only the
named CRD, get and patch `subscriptions.weir.rss` so step 3 can run, and
read the operator Deployment. The Job pod is not selected by the operator
NetworkPolicy.

The Job remains in later versions of the chart. A second run, or a run
when the kind was never installed, exits 0.

## What the hook must not do

- It must not delete a Feed.
- It must not insert or delete library rows.
- It must not start the manager or open a feed fetch.
- It must not require `DATABASE_URL`.
