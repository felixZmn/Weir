# Research: Remove the Subscription Control Object

**Feature**: `008-remove-subscription-cr` | **Date**: 2026-11-26

Decisions for [plan.md](./plan.md). The spec left no `[NEEDS CLARIFICATION]`
markers. These resolve how an upgrade drops the kind without stopping feed
checks or deleting a feed that someone still follows.

## 1. The library row is the only follower

**Decision**: `FeedReconciler.countSubscriptions` returns
`Store.CountSubscriptionsByNormalizedURL` and nothing else. Delete
`CountCRSubscriptions`. On unsubscribe, on a URL change that releases the
old address, and on Google Reader unsubscribe, delete the Feed when that
count is zero. The reconciler keeps the same check at the start of every
reconcile, so a feed that existed only because a Subscription object named
it is removed on the next reconcile after the upgrade.

When `Store` is nil, skip that delete and continue the check. Do not treat
a missing library connection as zero followers.

**Rationale**: The API, OPML import, and sync already insert the library
row and call `EnsureFeed`. They never create a Subscription object. The
extra list is what fails the reconcile when the CRD is missing, and it
returns before the fetch, so the feed is not marked failed; the check
simply never runs. Counting only the library removes that dependency.
A nil store is the envtest setup and the operator's "no DSN" startup. Those
paths must not wipe every Feed.

**Alternatives considered**: Keep listing the CRD and ignore `NotFound`.
Rejected because the kind, the watch, and the RBAC would remain. Delete
the feed whenever the store is nil. Rejected because a missing DSN would
remove feeds people still follow.

## 2. Delete the type and the controller together

**Decision**: Remove `api/v1alpha1/subscription_types.go`, the generated
deep-copy methods for `Subscription`, `SubscriptionList`, `SubscriptionSpec`,
`SubscriptionStatus`, and `ObjectRef`, `SubscriptionReconciler`, and its
tests. Do not register a watch in `cmd/main.go`. Remove the kubebuilder
RBAC markers that grant `subscriptions` on the Feed reconciler. Drop
`subscriptions`, `subscriptions/status`, and `subscriptions/finalizers`
from `charts/weir/templates/rbac.yaml`, `charts/weir/templates/rbac-api.yaml`,
and `config/rbac/role.yaml`.

**Rationale**: A watch registered for a missing kind prevents the operator
from starting. That is what happened when the CRD was absent. Deleting the
watch, the list, and the type means the new process never asks for the
kind. `ObjectRef` is only the Subscription status field, so it goes with
the type. The API Role's list rule exists only for `CountCRSubscriptions`.

**Alternatives considered**: Leave the type in the scheme but never watch
it. Rejected because the CRD files, example, and RBAC would still ship the
kind. Gate the watch on CRD discovery. Rejected because the product would
still carry the controller.

## 3. Helm will not delete the CRD by itself

**Decision**: Remove `charts/weir/crds/weir.rss_subscriptions.yaml` and the
matching file in `config/crd/bases/`. Also remove
`charts/weir/examples/subscription-demo.yaml`. Add a post-install and
post-upgrade Job that runs the operator binary with
`--retire-subscription-crd`. The Job uses a dedicated ServiceAccount, not
the operator's. It waits until Deployment `{{ fullname }}-operator` is
updated and ready, then clears finalizers on any Subscription objects in
every namespace, then deletes CRD `subscriptions.weir.rss` and waits. If
the CRD is already absent, it exits 0. Hook weight is `10`, after the
migration Job at weight `5`. Delete policy is `before-hook-creation,hook-succeeded`.
The Job stays in the chart so a later upgrade still converges.

**Rationale**: Helm installs `crds/` on first install and does not upgrade
or delete those files. Removing the file makes a new install omit the kind,
and leaves an upgraded cluster with the kind still served. That fails the
requirement that listing the kind is rejected. Deleting the CRD while the
old operator is running is also wrong: its finalizer deletes the Feed when
no other Subscription object remains, even if library rows still exist.
Waiting for the new Deployment means the only process left does not handle
that finalizer. Clearing finalizers first stops the CRD sitting in
`Terminating` when an object still has `weir.rss/subscription-finalizer`.
The operator image is distroless and has no shell, so the flag is the
hook command. A separate kubectl image would add a root shell and a second
image. The Job must not use the operator NetworkPolicy labels; that policy
selects `component: operator` only, and the hook only needs the API server.

**Alternatives considered**: Document `kubectl delete crd` as a manual
step. Rejected because an upgrade must finish with no manual repair. Move
every CRD into `templates/` so Helm deletes it. Rejected because that
changes ownership of the Feed CRD, which Helm would then upgrade and could
delete on uninstall. Rely on garbage collection of the CRD without
stripping finalizers. Rejected because one leftover object with the
finalizer blocks CRD deletion forever once nothing runs the old controller.

## 4. Tests create a Feed directly

**Decision**: `ensureFeed` creates the Feed object and does not create a
Subscription. Delete `subscription_controller_test.go` and `reconcileSub`.
The case "one fetch for one feed, and the last follower removes it" inserts
library rows when `DATABASE_URL` is set: two rows keep the feed after one
delete; the last delete removes the feed on reconcile. Without
`DATABASE_URL`, keep the single-fetch assertion and skip the removal
assertion. API tests that unfollow keep their current expectations, with
the CR count no longer able to retain a feed.

**Rationale**: envtest loads CRDs from `config/crd/bases`. After the file
is gone, creating a Subscription does not compile and would not apply.
Most Feed tests use a nil store, which decision 1 leaves in place. The
removal rule needs a real library row, which is the same Postgres the icon
tests already open.

**Alternatives considered**: Keep a fake follower annotation on the Feed.
Rejected because the spec's rule is the library count, and a second
mechanism would reintroduce the overhead.

## 5. Reader and historical specs stay

**Decision**: Do not change the reader, `/v1/subscriptions`, OPML, or the
Google Reader routes. Update the operator row in `README.md` and the API
RBAC sentence in `charts/weir/README.md` so they describe a Feed-only
control plane. Leave `specs/001-feed-ingestion/` as history.

**Rationale**: The spec keeps the library vocabulary and the current ways
to follow a feed. Rewriting feature 001 would pretend the earlier design
never shipped.

**Alternatives considered**: Rename the Postgres table. Rejected because
that is a migration with no user-visible change.
