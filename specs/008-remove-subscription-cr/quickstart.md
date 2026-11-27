# Quickstart: Remove the Subscription Control Object

**Feature**: `008-remove-subscription-cr` | **Date**: 2026-11-26

Prove the contracts in [feed-lifecycle.md](./contracts/feed-lifecycle.md)
and [retired-kind.md](./contracts/retired-kind.md). No new database
migration.

## Prerequisites

- Controller suite: `KUBEBUILDER_ASSETS` or `ENVTEST=1`, as today.
- Library-count case and API tests: `DATABASE_URL` pointing at an ephemeral Postgres.
- `helm` for the chart render.

## 1. Feed checks do not need the retired kind

Run the controller suite. `ensureFeed` creates a Feed directly. A reconcile
with no store fetches that feed and leaves it in place.

With `DATABASE_URL` set, the shared-feed case does all of the following:

- One successful check for one address.
- Deleting one of two library rows leaves the Feed and does not fetch again.
- Deleting the last library row removes the Feed on reconcile.
- A missing Feed on a later reconcile does not fetch.

## 2. Unfollow still removes only the last feed

Run `go test ./test/api/ ./internal/api/greader/ ./internal/controller/ -count=1`
with `DATABASE_URL` and the envtest assets.

Expect:

- Two people follow one address: one Feed. One unsubscribes: the Feed remains. The last unsubscribe deletes it.
- A sync unsubscribe of the last follower deletes the Feed.
- A URL change deletes the Feed for the old address only when no row remains.
- Existing subscription, folder, OPML, and article tests pass without a Subscription kind installed in the API's fake client.

## 3. The chart no longer installs the kind

```bash
helm template weir charts/weir --namespace weir \
  --set auth.issuer=https://idp.example/application/o/weir/ \
  --set auth.audience=weir-reader
```

Expect:

- No document with `kind: CustomResourceDefinition` and `name: subscriptions.weir.rss`.
- The Feed CRD is still rendered from `crds/` on a real install (template output omits `crds/`; confirm the file `charts/weir/crds/weir.rss_subscriptions.yaml` is gone and `charts/weir/crds/weir.rss_feeds.yaml` remains).
- The operator Role and the API Role mention `feeds` and do not mention `subscriptions`.
- A Job whose args include `--retire-subscription-crd`, with hook `post-install,post-upgrade` and weight `10`.
- That Job's ServiceAccount is not the operator ServiceAccount.

## 4. Upgrade of a cluster that still has the kind

On a cluster that already has `subscriptions.weir.rss` and library follows:

1. Upgrade the chart with the new operator and API images.
2. Wait for the retire Job to succeed.
3. `kubectl get crd subscriptions.weir.rss` is not found.
4. `kubectl get feeds -n <namespace>` still lists every feed that has a follower.
5. A feed that had no library row is gone.
6. Signing in shows the same follows, folders, and read state as before the upgrade.
7. A feed that is due still completes a check. Its Ready condition is not failed because the Subscription kind is gone.

Submitting `charts/weir/examples/subscription-demo.yaml` is not possible; that file is deleted. An old copy of the document is rejected and creates no Feed.
