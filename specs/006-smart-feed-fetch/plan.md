# Implementation Plan: Smart Feed Fetching

**Branch**: `006-smart-feed-fetch` | **Date**: 2026-11-20 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/006-smart-feed-fetch/spec.md`

## Summary

Replace the fixed fetch gap and the one-minute failure retry with one
decision per Feed. After each check, the operator records the next time and
a single schedule reason on the Feed status. The reconciler contacts the
server only when that time has arrived, then waits out a process-wide cap of
8 checks and a per-host gate of one check at a time, 10 seconds between
starts. Publisher hints, quiet streaks, failures, skip windows, and
Retry-After come from the document and the response. Articles stay in
Postgres. The reader does not change.

## Technical Context

**Language/Version**: Go 1.27.4 (existing module). No reader changes.

**Primary Dependencies**: Existing controller-runtime Feed reconciler,
`internal/fetch` HTTP client, `mmcdole/gofeed` plus the standard library
`encoding/xml` for publisher hints, `internal/store` pgx upsert, and the
existing Prometheus registry. No new module.

**Storage**: Feed CR status holds the check plan (next time, reason, streaks,
publisher interval, cache interval, skip window). Postgres items are
unchanged; an upsert reports whether any article was inserted or updated.
No migration. Site turn and the 8-check cap live in the operator process.
Run totals are the existing Prometheus counters.

**Testing**: Pure tests for the schedule decision and the host gate with a
fake clock, so a 15-minute or 24-hour wait is asserted without sleeping.
envtest plus httptest for the reconciler: status reason, `RequeueAfter`, and
one contact per address. Ephemeral Postgres for the upsert change flag.
Parser fixtures for ttl, syndication, and skip lists.

**Target Platform**: Kubernetes only. The existing operator Deployment
fetches. `operator.replicaCount` stays 1 because the pace gates are in
memory. The API is not on this path and gains no egress.

**Project Type**: Change to the operator's Feed reconcile loop. No new
Deployment, CRD kind, table, or reader control.

**Performance Goals**: Politeness over throughput. Default and floor 15
minutes, ceiling 24 hours, quiet stretch at most 4×, per-host gap 10
seconds, at most 8 checks in flight. A backlog keeps that pace. There is no
catch-up deadline. Conditional GET, the 30-second timeout, and the 5 MiB
body cap stay.

**Constraints**: Constitution v1.0.0. Fetching stays a level-triggered
reconcile with `RequeueAfter`. `spec.intervalSeconds` remains on the CRD and
is ignored. Invalid installation limits are logged and the compiled defaults
are kept. No WebSub, no on-demand refresh, no per-feed schedule.

**Scale/Scope**: One schedule per feed address. Hundreds or thousands of
Feeds share one operator process. Order among feeds that are due together
is the work queue's order. The spec does not require oldest-first.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Operator Deployment only. No new runtime |
| II. Cloud-native multi-user | PASS | One Feed per address, shared by every subscriber. No per-user fetch state |
| III. CRDs control / PG data | PASS | Schedule and health are small status fields. Articles stay in Postgres. No new column |
| IV. No secrets in git | PASS | No new secret. Limits are durations in chart values |
| V. Reconciliation over orchestration | PASS | The Feed controller decides, fetches, and requeues. No CronJob and no fetch loop in the API |
| VI. Identity by URL hash | PASS | Unchanged. Two subscribers still cause one check |
| VII. Process isolation by risk | PASS | Fetch stays in the operator. The API does not gain egress |
| VIII. Untrusted input is hostile | PASS | Existing size, timeout, sanitization, and SSRF checks stay. Hints are read from the same capped body. A bad hint is ignored |
| IX. Standard OIDC | PASS | No identity change. The reader gains no fetch control |
| X. Least privilege | PASS | No new RBAC. The operator already updates Feed status |
| XI. GitOps-able | PASS | CRD schema and chart values ship in the existing chart. No migration Job |
| XII. Observability | PASS | Next time and the schedule phrase are on the Feed. Outcome counters stay on the existing Prometheus registry. No custom database metrics |
| XIII. Test the contract | PASS | envtest for reconcile timing. Parser fixtures for real hint markup. Store change flag against ephemeral Postgres |
| Tech mandates | PASS | Go, controller-runtime, PGO unchanged, Helm values only |
| Simplicity gates | PASS | No broker, search, GraphQL, feature flags, or leader-election RBAC. The pace gate is a mutex and a counter in the operator process |

**Post-design re-check**: PASS. The design adds status fields, a pure
decision function, and an in-process gate. It does not add a queue, a
table, or a second fetcher. `spec.intervalSeconds` is ignored rather than
removed, so existing Feed objects still validate. No gate is waived.

## Project Structure

### Documentation (this feature)

```text
specs/006-smart-feed-fetch/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── feed-status.md
│   └── metrics.md
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
api/v1alpha1/feed_types.go          # status fields; intervalSeconds ignored
internal/schedule/                  # pure next-time decision and jitter
internal/fetch/
├── client.go                       # status, Retry-After, cache lifetime
├── gate.go                         # 8-wide cap and per-host turn
└── config.go                       # floor, ceiling, default, host gap, cap
internal/parse/parse.go             # items plus publisher hints and skip lists
internal/store/store.go             # upsert reports whether an article changed
internal/controller/feed_controller.go
internal/metrics/metrics.go         # four outcome totals
cmd/main.go                         # read limits from the environment
charts/weir/values.yaml             # operator.fetch.*
charts/weir/crds/weir.rss_feeds.yaml
config/crd/bases/weir.rss_feeds.yaml
```

**Structure Decision**: Stay inside the existing operator module. The
schedule math is a pure package so tests can assert a 24-hour wait without
sleeping and without a cluster. The reconciler remains the only thing that
fetches.

## Complexity Tracking

No constitution violations.
