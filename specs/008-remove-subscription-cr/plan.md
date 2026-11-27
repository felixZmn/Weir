# Implementation Plan: Remove the Subscription Control Object

**Branch**: `008-remove-subscription-cr` | **Date**: 2026-11-26 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/008-remove-subscription-cr/spec.md`

## Summary

Stop treating the Subscription custom resource as a follower. A feed stays
while at least one library row names its address, and it is removed when
the last row leaves. Delete the kind, its controller, and the RBAC that
lists it, so a missing definition can no longer stop a feed check. An
upgrade hook in the existing operator image removes the kind after the new
operator is ready, including any leftover objects, without a manual step.

## Technical Context

**Language/Version**: Go 1.27.4 for the operator and API. The reader is unchanged.

**Primary Dependencies**: controller-runtime and client-go, already used by
the operator. The retire path uses a dynamic client so the typed
Subscription scheme can be deleted. No new module.

**Storage**: No schema change. Library follows stay in Postgres
`subscriptions`. Articles stay in `items`. The Feed CRD is unchanged.
`subscriptions.weir.rss` is removed from the cluster.

**Testing**: envtest for the Feed reconciler, with the feed created
directly. Ephemeral Postgres for "one follow keeps the feed, zero follows
remove it." Existing API tests for unsubscribe, OPML, and sync. `helm template`
asserts the chart no longer installs the kind and does include the retire hook.

**Target Platform**: Kubernetes only. One operator Deployment and one API
Deployment, as today. The retire hook is a post-install and post-upgrade Job.

**Project Type**: Removal inside the existing operator, API, and Helm chart.
No reader change and no new HTTP route.

**Performance Goals**: A feed check no longer lists a second kind. The
upgrade hook runs once per install or upgrade and exits as soon as the
kind is gone.

**Constraints**: Constitution v1.0.0. Helm does not delete files removed
from `crds/` on upgrade, so the chart must delete `subscriptions.weir.rss`
itself. The operator image is distroless, so the hook is a flag on that
binary, not a shell. Library routes, OPML, and Google Reader sync keep
the word "subscription" for a person's follow.

**Scale/Scope**: One less watch on the operator. Follower counts stay one
indexed lookup on `subscriptions.normalized_url`. Expected live state is
zero Subscription objects; the hook still clears any that exist.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Operator, API, and one chart hook. No new runtime |
| II. Cloud-native multi-user | PASS | Each follow stays a per-user library row. The shared feed stays one object per address |
| III. CRDs control / PG data | PASS | The feed remains the only control object. Follows and articles stay in Postgres. Nothing new is written to etcd |
| IV. No secrets in git | PASS | No new secret |
| V. Reconciliation over orchestration | PASS | Fetching stays in the Feed reconciler. The hook is a one-shot upgrade step, the same class as the existing migration Job, not a fetch loop |
| VI. Identity by URL hash | PASS | The feed name stays the URL hash. The finalizer on the feed still deletes stored articles with it. "Zero remaining subscriptions" is the library count, which is already what creates the feed |
| VII. Process isolation by risk | PASS | The hook talks only to the API server. It does not fetch feeds. The API gains no egress |
| VIII. Untrusted input is hostile | PASS | No new parser or fetch |
| IX. Standard OIDC | PASS | Sign-in is unchanged |
| X. Least privilege | PASS | The operator Role loses the Subscription rules. The hook uses its own ServiceAccount, limited to deleting the one named CRD, patching that kind so finalizers can be cleared, and reading the operator Deployment. The container is the existing non-root distroless image |
| XI. GitOps-able | PASS | New installs omit the CRD because the file leaves `charts/weir/crds/`. Upgrades delete it with a hook, so Flux or Argo CD needs no manual step. The hook is idempotent |
| XII. Observability | PASS | `kubectl get feeds` remains the health view. No new metric. A missing kind must not be reported as a failed fetch |
| XIII. Test the contract | PASS | envtest covers keep-or-remove against Postgres. API tests cover the last unfollow. The chart render covers the absent kind |
| Tech mandates | PASS | Go, controller-runtime, Helm, ko. No new product |
| Simplicity gates | PASS | This removes a controller, a CRD, and a second follower count |

**Post-design re-check**: PASS. The design deletes the Subscription type,
stops every list of that kind, and adds one upgrade flag plus a chart
hook. Library SQL, the Feed CRD, the reader, OPML, and sync requests stay.
No gate is waived.

## Project Structure

### Documentation (this feature)

```text
specs/008-remove-subscription-cr/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── feed-lifecycle.md
│   └── retired-kind.md
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
api/v1alpha1/subscription_types.go          # delete
api/v1alpha1/zz_generated.deepcopy.go       # drop the removed types
cmd/main.go                                 # drop the Subscription controller; add the retire flag
internal/controller/subscription_controller.go
internal/controller/subscription_controller_test.go
internal/controller/feed_controller.go      # count library rows only
internal/controller/feed_controller_test.go # create Feed directly
internal/api/feedbridge/bridge.go           # drop CountCRSubscriptions
internal/api/handlers/subscriptions.go      # GC from the library count
internal/api/greader/subscription_edit.go   # same for unsubscribe
charts/weir/crds/weir.rss_subscriptions.yaml
charts/weir/examples/subscription-demo.yaml
charts/weir/templates/rbac.yaml
charts/weir/templates/rbac-api.yaml
charts/weir/templates/retire-subscription-crd-job.yaml
config/crd/bases/weir.rss_subscriptions.yaml
config/rbac/role.yaml
README.md
charts/weir/README.md
```

**Structure Decision**: Stay in the operator, the API, and the chart.
The reader and the Postgres schema do not change. Historical specs under
`specs/001-feed-ingestion/` stay as the record of the retired design and
are not rewritten.

## Complexity Tracking

No constitution violations.
