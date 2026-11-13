# Implementation Plan: Feed Ingestion Engine

**Branch**: `001-feed-ingestion` | **Date**: 2026-11-13 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-feed-ingestion/spec.md`

## Summary

Ship the Kubernetes operator core of Weir: Subscription/Feed CRDs, a
controller-runtime reconciler that fetches feeds on a schedule (with
conditional GET, SSRF guards, sanitization, and exponential backoff), durable
item storage in PostgreSQL via PGO, and a minimal Helm chart that installs
operator + database with zero manual steps beyond chart install. No HTTP API,
auth, or UI in this feature—`kubectl` against CRDs is the only interface.

## Technical Context

**Language/Version**: Go 1.23+ (constitution: Go for operator)

**Primary Dependencies**: Kubebuilder / controller-runtime; `mmcdole/gofeed`
(RSS/Atom + JSON Feed); `microcosm-cc/bluemonday` (HTML sanitize); `jackc/pgx`;
schema migrations via golang-migrate (pre-install/pre-upgrade Job); ko; Helm 3;
OpenTelemetry + Prometheus client; Crunchy PGO `PostgresCluster`; DB DSN from
PGO-generated Secret (`uri`); ESO only for future external secrets

**Storage**: PostgreSQL (PGO-managed). CRDs hold identity, schedule, conditions,
and small fetch validators only—never article bodies.

**Testing**: envtest (controller-runtime); corpus tests under `test/corpus`;
ephemeral Postgres for store integration tests; fake HTTP feed server for
conditional-GET / failure paths

**Target Platform**: Kubernetes cluster only (no local/compose/bare-metal mode)

**Project Type**: Kubernetes operator + Helm chart (single Go module monorepo)

**Performance Goals**: Correct polite fetching over raw throughput—default 15m
interval; per-host rate limit; fetch timeout and response size caps; backoff
cap 1h. Target: hundreds of Feeds without CronJob-per-feed or broker.

**Constraints**: Constitution v1.0.0 non-negotiables (K8s-only, CRD/PG split,
no secrets in git, reconciliation-only fetch, URL-hash identity, operator
egress isolation, least privilege, GitOps chart, observability). No message
broker, GraphQL, feature flags, or IdP bundling.

**Scale/Scope**: Feature 001 delivers operator + minimal chart + CRDs + item
store. Multi-user OIDC API and UI are later features; `Subscription.owner` is
an opaque string.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Operator + chart only; no local runtime |
| II. Cloud-native multi-user from first commit | PASS | Owner string + shared Feed; no embedded auth; state in DB/PVC via PGO |
| III. CRDs control / PG data | PASS | Items in Postgres; status = conditions + counts + validators |
| IV. No secrets in git | PASS | DB creds from PGO-managed Secret (not git); no raw secrets in values |
| V. Reconciliation over orchestration | PASS | Feed controller + RequeueAfter; no CronJob-per-feed |
| VI. Identity by URL hash | PASS | Normalized URL → Feed name; Subscription ensures Feed; GC at zero Subs |
| VII. Process isolation by risk | PASS | Operator Deployment only in 001; NetworkPolicy egress for operator; API deferred |
| VIII. Untrusted input hostile | PASS | Sanitize, size/timeout caps, politeness, SSRF allow-list |
| IX. Standard OIDC | N/A (001) | No API/auth surface; must not introduce IdP-specific code |
| X. Least privilege | PASS | CRD-scoped RBAC; non-root distroless via ko; cosign in CI path |
| XI. GitOps-able | PASS | One Helm chart + CRDs; migration Job pre-install/upgrade |
| XII. Observability | PASS | Conditions + OTel traces + per-feed Prometheus metrics; PGO exporter for DB |
| XIII. Test the contract | PASS | envtest, corpus, ephemeral PG for store |
| Tech mandates | PASS | Go, kubebuilder, PGO, ko, Helm; no IdP product refs |
| Simplicity gates | PASS | No broker/search/GraphQL/feature-flags/IdP bundle |

**Post-design re-check**: PASS — contracts are CRDs only; data model keeps
articles in SQL; chart plan includes PostgresCluster + PGO Secret wiring +
migration Job; no unjustified complexity.

## Project Structure

### Documentation (this feature)

```text
specs/001-feed-ingestion/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── feed.crd.yaml
│   └── subscription.crd.yaml
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
api/v1alpha1/                # Feed + Subscription CRD types
cmd/main.go                  # operator manager entrypoint
internal/
├── controller/              # SubscriptionReconciler, FeedReconciler
├── fetch/                   # HTTP client, SSRF dial, conditional GET, limits
├── parse/                   # gofeed wrapper + identity helpers
├── sanitize/                # bluemonday policy
├── store/                   # pgx item repository
├── urlhash/                 # normalize + Feed name derivation
└── metrics/                 # Prometheus / OTel instrumentation
config/
├── crd/                     # generated CRDs (kubebuilder)
├── rbac/
└── networkpolicy/
charts/weir/                 # minimal Helm chart (CRDs, operator, PGO, migrate Job)
db/migrations/               # SQL migrations
test/
├── corpus/                  # RSS/Atom/JSON Feed samples + parser tests
├── envtest/                 # controller tests (or *_controller_test.go)
└── integration/             # store + ephemeral Postgres
hack/                        # ko/helm helpers
```

**Structure Decision**: Single Go module Kubebuilder-style operator layout with
an in-repo Helm chart. No API server binary in 001. Future API can add
`cmd/api` without splitting modules.

## Complexity Tracking

> No constitution violations requiring justification.
