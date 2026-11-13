---
description: "Task list for Feed Ingestion Engine implementation"
---

# Tasks: Feed Ingestion Engine

**Input**: Design documents from `/specs/001-feed-ingestion/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included — spec FR-016/FR-017 and constitution XIII require envtest, corpus, and store integration tests.

**Organization**: Tasks grouped by user story for independent implementation and validation.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete work)
- **[Story]**: US1–US5 map to spec user stories
- Paths follow `plan.md` (Kubebuilder-style operator layout)

## Path Conventions

Repository root operator layout: `api/`, `cmd/`, `internal/`, `charts/weir/`, `db/`, `test/`, `config/`, `hack/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize the Go operator module and repository skeleton

- [x] T001 Create directory tree per plan (`api/v1alpha1/`, `cmd/`, `internal/{controller,fetch,parse,sanitize,store,urlhash,metrics}/`, `charts/weir/`, `db/migrations/`, `test/{corpus,integration}/`, `config/`, `hack/`) at repository root
- [x] T002 Initialize Go module `github.com/felix/weir` (or chosen module path) with Go 1.23+ in `go.mod` and scaffold Kubebuilder/controller-runtime manager entrypoint in `cmd/main.go`
- [x] T003 [P] Add core dependencies to `go.mod`: `sigs.k8s.io/controller-runtime`, `k8s.io/apimachinery`, `github.com/mmcdole/gofeed`, `github.com/microcosm-cc/bluemonday`, `github.com/jackc/pgx/v5`, OpenTelemetry + Prometheus client libraries
- [x] T004 [P] Configure linting/formatting via `.golangci.yml` and `Makefile` targets (`fmt`, `vet`, `lint`, `test`, `ko-build`)
- [x] T005 [P] Add `hack/ko-build.sh` documenting `ko` distroless non-root image build and cosign sign placeholder for CI

**Checkpoint**: Empty operator module builds (`go build ./cmd/...`)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: CRDs, shared libraries, DB schema, and minimal chart scaffolding that every story needs

**⚠️ CRITICAL**: No user story work begins until this phase completes

- [x] T006 Implement URL normalization + Feed name derivation in `internal/urlhash/urlhash.go` (lowercase scheme/host; strip default ports `:80`/`:443`; strip one trailing slash; preserve query; ignore fragment; SHA-256 → DNS-1123 `feed-<hex>` ≤63 chars) with unit tests in `internal/urlhash/urlhash_test.go`
- [x] T007 [P] Define `Subscription` types matching `specs/001-feed-ingestion/contracts/subscription.crd.yaml` in `api/v1alpha1/subscription_types.go` (`spec.url` required minLength 1; `spec.owner` required minLength 1; `status.feedRef`; conditions)
- [x] T008 [P] Define `Feed` types matching `specs/001-feed-ingestion/contracts/feed.crd.yaml` in `api/v1alpha1/feed_types.go` (`spec.url` required; `spec.intervalSeconds` minimum 60 default 900; status fields `normalizedURL`, `lastFetchTime`, `lastSuccessTime`, `itemCount`, `errorCount`, `etag`, `lastModified`, `Ready` condition; printer columns)
- [x] T009 Generate CRDs/RBAC/webhook manifests via Kubebuilder markers into `config/crd/bases/` and register schemes in `api/v1alpha1/groupversion_info.go` + `cmd/main.go`
- [x] T010 [P] Implement HTML sanitizer policy in `internal/sanitize/sanitize.go` (bluemonday UGC-style; no scripts/handlers) with tests in `internal/sanitize/sanitize_test.go`
- [x] T011 [P] Implement feed parse + item-key helper in `internal/parse/parse.go` (gofeed; identity precedence guid/id → link → hash(title+`\0`+published RFC3339)) with tests in `internal/parse/parse_test.go`
- [x] T012 Create SQL migration `db/migrations/000001_create_items.up.sql` / `.down.sql` for `items` table (`feed_id`, `item_key`, `title`, `link`, `published_at`, `content_html`, `raw_guid`, `first_seen_at`, `last_seen_at`, `updated_at`; `UNIQUE (feed_id, item_key)`; index on `feed_id`)
- [x] T013 Implement pgx store in `internal/store/store.go` (`UpsertItems`, `CountByFeed`, `DeleteByFeed`) and wire DSN from env in `internal/store/config.go`
- [x] T014 [P] Add store integration test harness against ephemeral Postgres in `test/integration/store_test.go`
- [x] T015 [P] Scaffold operator config (interval defaults, fetch timeout 30s, max body 5MiB, SSRF allow-list CIDRs/hosts, backoff 1m×2 cap 1h, per-host rate) in `internal/fetch/config.go`
- [x] T016 Scaffold empty `SubscriptionReconciler` / `FeedReconciler` stubs registering with manager in `internal/controller/subscription_controller.go`, `internal/controller/feed_controller.go`, and `cmd/main.go`
- [x] T017 [P] Scaffold minimal Helm chart skeleton in `charts/weir/` (Chart.yaml, values.yaml placeholders for image, `fetch.*`, ExternalSecret refs — no secrets in git)
- [x] T018 [P] Add structured logging + Prometheus metric stubs (`weir_feed_fetch_duration_seconds`, `weir_feed_fetch_outcomes_total`, `weir_feed_errors_total`) in `internal/metrics/metrics.go`
- [x] T019 Add envtest suite bootstrap in `internal/controller/suite_test.go` (real API server semantics)

**Checkpoint**: CRDs installable from `config/crd`; unit/integration foundations compile; chart skeleton exists

---

## Phase 3: User Story 1 — Fetch a Feed on Schedule (Priority: P1) 🎯 MVP

**Goal**: Subscription ensures a Feed; operator fetches on schedule, stores sanitized items in Postgres, exposes Ready / lastFetch / itemCount (cumulative) via `kubectl get feeds`

**Independent Test**: Helm-install operator+DB; apply one Subscription to a valid feed URL; Ready=True; itemCount matches stored rows; article bodies absent from Feed status

### Tests for User Story 1

- [x] T020 [P] [US1] envtest: creating Subscription ensures Feed named by urlhash in `internal/controller/subscription_controller_test.go`
- [x] T021 [P] [US1] Corpus fixtures (RSS 2.0, Atom, JSON Feed samples) under `test/corpus/testdata/` and parser coverage test in `test/corpus/corpus_test.go`
- [x] T022 [P] [US1] Integration test: upsert items then `CountByFeed` equals cumulative rows in `test/integration/store_test.go`
- [x] T023 [US1] envtest: Feed reconcile with httptest fake feed sets Ready=True, lastFetchTime, itemCount in `internal/controller/feed_controller_test.go`

### Implementation for User Story 1

- [x] T024 [US1] Implement Subscription reconciler ensure-Feed path in `internal/controller/subscription_controller.go` (normalize URL; create Feed if missing with hash name; set `status.feedRef`; default interval 900s)
- [x] T025 [P] [US1] Implement HTTP fetch client (timeout 30s, max body 5MiB, redirect limit 5) in `internal/fetch/client.go`
- [x] T026 [US1] Implement Feed reconciler happy path in `internal/controller/feed_controller.go`: skip if zero Subscriptions; else fetch→parse→sanitize→`UpsertItems`→set Ready=True, `lastSuccessTime`, `itemCount=CountByFeed` (cumulative), RequeueAfter `intervalSeconds` (default 900, minimum 60)
- [x] T027 [US1] Reject Feed `spec.url` changes that alter normalized identity in `internal/controller/feed_controller.go` (immutable identity)
- [x] T028 [US1] Wire DB pool lifecycle and reconciler dependencies in `cmd/main.go`
- [x] T029 [US1] Extend Helm chart to deploy operator Deployment (non-root), ServiceAccount, RBAC limited to Feed/Subscription CRDs, NetworkPolicy allowing operator egress DNS+HTTPS only in `charts/weir/templates/`
- [x] T030 [US1] Add PGO `PostgresCluster` template + ExternalSecret for DB credentials + pre-install/pre-upgrade migration Job in `charts/weir/templates/` (`postgrescluster.yaml`, `externalsecret.yaml`, `migration-job.yaml`)
- [x] T031 [US1] Document values interface (image, fetch defaults, secretStoreRef) in `charts/weir/values.yaml` and `charts/weir/README.md` with zero raw secrets

**Checkpoint**: MVP — one Subscription yields a Ready Feed with durable items; `kubectl get feeds` shows health

---

## Phase 4: User Story 2 — Converge Duplicate URLs (Priority: P1)

**Goal**: Two Subscriptions with same URL (different owners) share exactly one Feed and one fetch schedule

**Independent Test**: Apply two Subscriptions (alice/bob, same URL); assert one Feed; single fetch timeline

### Tests for User Story 2

- [x] T032 [P] [US2] envtest: two Subscriptions → one Feed object in `internal/controller/subscription_controller_test.go`
- [x] T033 [P] [US2] Unit tests for normalization equivalents mapping to same name (`HTTPS://Example.com/feed/` vs `https://example.com/feed`) in `internal/urlhash/urlhash_test.go`
- [x] T034 [US2] envtest or fake-transport assertion: duplicate Subscriptions do not cause double fetch per interval in `internal/controller/feed_controller_test.go`

### Implementation for User Story 2

- [x] T035 [US2] Make Subscription ensure path idempotent (Get-or-Create by hash name; no overwrite of unrelated Feed URL) in `internal/controller/subscription_controller.go`
- [x] T036 [US2] Ensure Feed reconciler is the sole fetch trigger (Subscriptions never fetch) — verify wiring in `internal/controller/*.go` and `cmd/main.go`
- [x] T037 [US2] Optional: application-level uniqueness note / validating comment for `(namespace, owner, normalizedURL)` in `api/v1alpha1/subscription_types.go` docs (no hard DB dependency)

**Checkpoint**: Convergence behavior matches SC-002

---

## Phase 5: User Story 3 — Garbage-Collect Orphan Feeds (Priority: P2)

**Goal**: Deleting the last Subscription finalizes the Feed, deletes SQL items, and stops fetching

**Independent Test**: Two Subs → delete one (Feed remains) → delete last (Feed+items gone; no further fetches)

### Tests for User Story 3

- [x] T038 [P] [US3] envtest: non-last Subscription delete leaves Feed in `internal/controller/subscription_controller_test.go`
- [x] T039 [US3] envtest: last Subscription delete removes Feed; finalizer clears items (store fake/integration) in `internal/controller/feed_controller_test.go`

### Implementation for User Story 3

- [x] T040 [US3] On Subscription delete, if no remaining Subscriptions reference Feed’s normalized URL, delete Feed in `internal/controller/subscription_controller.go`
- [x] T041 [US3] Add Feed finalizer that calls `store.DeleteByFeed` then removes finalizer in `internal/controller/feed_controller.go`
- [x] T042 [US3] Feed reconciler no-ops / exits when deletionTimestamp set or zero Subscriptions remain in `internal/controller/feed_controller.go`

**Checkpoint**: SC-003 satisfied — orphan Feeds and items do not linger

---

## Phase 6: User Story 4 — Fail Softly on Bad Feeds (Priority: P2)

**Goal**: Unreachable/malformed/blocked targets set Ready=False with message, increment errorCount, exponential backoff; SSRF default deny with allow-list

**Independent Test**: Non-routable or invalid body → Ready=False, growing retry gaps; private IP without allow-list blocked

### Tests for User Story 4

- [x] T043 [P] [US4] Unit tests for SSRF IP classification + allow-list override in `internal/fetch/ssrf_test.go`
- [x] T044 [P] [US4] envtest/httptest: unreachable and unparseable body → Ready=False, errorCount++, backoff requeue in `internal/controller/feed_controller_test.go`
- [x] T045 [US4] Tests for size-limit and timeout failure reasons in `internal/fetch/client_test.go`

### Implementation for User Story 4

- [x] T046 [US4] Implement SSRF resolve-and-dial guard (block private/loopback/link-local/metadata; `fetch.ssrfAllowCIDRs`/hosts override; re-check redirects) in `internal/fetch/ssrf.go` and integrate in `internal/fetch/client.go`
- [x] T047 [US4] Map failure classes to Ready condition reasons (`FetchFailed`, `ParseFailed`, `BlockedTarget`, `SizeLimit`, `Timeout`) and increment `errorCount` (not on success) in `internal/controller/feed_controller.go`
- [x] T048 [US4] Implement exponential backoff RequeueAfter (start 1m, factor 2, cap 1h) based on consecutive failures in `internal/controller/feed_controller.go`
- [x] T049 [US4] Expose SSRF allow-list and backoff knobs in `charts/weir/values.yaml` and operator config loading in `cmd/main.go`
- [x] T050 [US4] Record fetch failure metrics/outcomes in `internal/metrics/metrics.go` from Feed reconciler

**Checkpoint**: SC-004 and SC-009 satisfied; hosts are not hammered

---

## Phase 7: User Story 5 — Conditional GET Short-Circuit (Priority: P3)

**Goal**: ETag / Last-Modified validators on Feed status; 304 skips parse/store and is not an error

**Independent Test**: First fetch stores validators; second returns 304 → itemCount unchanged; Ready stays healthy

### Tests for User Story 5

- [x] T051 [P] [US5] httptest test: 200 with ETag then 304 → no second Upsert in `internal/fetch/client_test.go` / `internal/controller/feed_controller_test.go`
- [ ] T052 [US5] Test changed body after validators → upsert by item_key without duplicates in `test/integration/store_test.go`

### Implementation for User Story 5

- [x] T053 [US5] Persist `status.etag` / `status.lastModified` on successful body fetch in `internal/controller/feed_controller.go`
- [x] T054 [US5] Send `If-None-Match` / `If-Modified-Since` from stored validators in `internal/fetch/client.go`
- [x] T055 [US5] Treat HTTP 304 as success: Ready=True, update `lastFetchTime`/`lastSuccessTime`, do not parse, do not bump errorCount, do not change itemCount in `internal/controller/feed_controller.go`
- [x] T056 [US5] Add per-host politeness rate limiter shared across Feeds in `internal/fetch/ratelimit.go` and use from client

**Checkpoint**: SC-005 satisfied; polite conditional fetching works

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Observability, docs, and quickstart validation across stories

- [ ] T057 [P] Add OpenTelemetry trace spans around fetch/parse/store in `internal/controller/feed_controller.go` and `internal/fetch/client.go`
- [x] T058 [P] Ensure Feed printer columns (Ready, Items, Errors, LastFetch) match contract in `api/v1alpha1/feed_types.go` + generated CRD
- [x] T059 [P] Add example Subscription manifests under `charts/weir/examples/` (no secrets)
- [ ] T060 Run and fix full test suite (`go test ./...`, envtest, corpus, integration) until green
- [ ] T061 Execute `specs/001-feed-ingestion/quickstart.md` scenarios A–F on a real cluster; record gaps as follow-ups
- [x] T062 [P] Update root `README.md` with operator overview, constitution pointers, and link to `specs/001-feed-ingestion/quickstart.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: none
- **Phase 2 (Foundational)**: after Setup — **blocks all stories**
- **Phase 3 (US1)**: after Foundational — MVP
- **Phase 4 (US2)**: after US1 ensure/fetch path exists (extends Subscription/Feed controllers)
- **Phase 5 (US3)**: after US1/US2 Feed lifecycle (needs ensure + reference counting)
- **Phase 6 (US4)**: after US1 fetch path (can parallelize with US3 if careful on `feed_controller.go`)
- **Phase 7 (US5)**: after US1 fetch success path (ideally after US4 client hardening)
- **Phase 8 (Polish)**: after desired stories complete

### User Story Dependencies

- **US1 (P1)**: Foundation only — MVP
- **US2 (P1)**: Builds on US1 Subscription→Feed ensure
- **US3 (P2)**: Builds on US1/US2 lifecycle
- **US4 (P2)**: Builds on US1 fetch; SSRF/backoff independent of US3 data GC
- **US5 (P3)**: Builds on US1 success path + fetch client

### Parallel Opportunities

- T003–T005 (setup tooling) in parallel
- T007–T008 (CRD types), T010–T011 (sanitize/parse), T014–T015, T017–T018 in parallel within Phase 2 after T006/T009 sequencing as noted
- US1 tests T020–T022 in parallel before/with implementation
- US4 vs US3 can proceed in parallel on different concerns if `feed_controller.go` edits are coordinated
- Polish T057–T059, T062 in parallel

---

## Parallel Example: User Story 1

```bash
# Tests in parallel:
Task: "T020 envtest Subscription ensures Feed in internal/controller/subscription_controller_test.go"
Task: "T021 corpus fixtures + test/corpus/corpus_test.go"
Task: "T022 store CountByFeed integration in test/integration/store_test.go"

# Then implementation (T025 parallelizable with T024):
Task: "T024 Subscription reconciler in internal/controller/subscription_controller.go"
Task: "T025 HTTP fetch client in internal/fetch/client.go"
```

---

## Parallel Example: User Story 4

```bash
Task: "T043 SSRF unit tests in internal/fetch/ssrf_test.go"
Task: "T045 size/timeout tests in internal/fetch/client_test.go"
Task: "T046 SSRF implementation in internal/fetch/ssrf.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Phase 1 Setup  
2. Phase 2 Foundational  
3. Phase 3 US1  
4. **STOP** — validate quickstart Scenario A  
5. Demo: `kubectl get feeds -w`

### Incremental Delivery

1. US1 → scheduled fetch + durable items  
2. US2 → multi-owner convergence  
3. US3 → GC  
4. US4 → backoff + SSRF  
5. US5 → conditional GET + politeness  
6. Polish → OTel, examples, cluster validation  

### Parallel Team Strategy

1. Pair on Setup + Foundational  
2. Dev A: US1 chart/DB path; Dev B: fetch/parse/store libraries  
3. After US1: Dev A US2/US3 lifecycle; Dev B US4/US5 fetch hardening  

---

## Notes

- Constitution wins: no non-Kubernetes runtime, no article bodies on CRDs, no secrets in git, no CronJob-per-feed, no IdP code in 001
- `itemCount` is cumulative retained rows (clarification); no per-item prune until Feed GC
- Commit after each task or cohesive group; keep `feed_controller.go` merge conflicts in mind for US3–US5
- Suggested MVP scope: **Phases 1–3 (US1) only**
