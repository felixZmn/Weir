---
description: "Task list for Identity and Multi-User API implementation"
---

# Tasks: Identity and Multi-User API

**Input**: Design documents from `/specs/002-multi-user-api/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included — spec FR-014, SC-002/003/007 and constitution XIII require API integration against ephemeral Postgres + containerized generic OIDC, plus negative isolation and auth 401 coverage.

**Organization**: Tasks grouped by user story for independent implementation and validation.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete work)
- **[Story]**: US1–US5 map to spec user stories
- Paths follow `plan.md` (`cmd/api`, `internal/api`, `charts/weir`, `db/migrations`, `test/api`)

## Path Conventions

Repository root: `cmd/`, `internal/`, `charts/weir/`, `db/migrations/`, `test/api/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Extend the existing Go module with API package layout and dependencies

- [x] T001 Create directory tree per plan (`cmd/api/`, `internal/api/{auth,httpserver,handlers}/`, `test/api/`) at repository root
- [x] T002 Add API dependencies to `go.mod`: `github.com/go-chi/chi/v5`, `github.com/coreos/go-oidc/v3` (generic OIDC only—no IdP product SDK), and confirm `jackc/pgx/v5` + `k8s.io/client-go` available for Feed ensure
- [x] T003 [P] Extend `Makefile` with `api-build`, `api-test`, and `ko-build-api` targets for `./cmd/api`
- [x] T004 [P] Document API image build via `ko` in `hack/ko-build.sh` (or sibling script) alongside operator

**Checkpoint**: `go build ./cmd/api/...` succeeds with a stub `main`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Schema, store, OIDC auth, HTTP skeleton, Feed bridge, and chart stubs every story needs

**⚠️ CRITICAL**: No user story work begins until this phase completes

- [x] T005 Create SQL migration `db/migrations/000002_create_users_subscriptions_folders_article_states.up.sql` / `.down.sql` for tables per `data-model.md`: `users` (`id` UUID PK, `oidc_sub` text UNIQUE NOT NULL, `email` text nullable, `created_at`/`updated_at` timestamptz); `folders` (`id` UUID PK, `user_id` UUID FK CASCADE, `name` text NOT NULL non-empty, `created_at`/`updated_at`, UNIQUE `(user_id, name)`); `subscriptions` (`id` UUID PK, `user_id` UUID FK CASCADE, `url` text NOT NULL, `normalized_url` text NOT NULL, `feed_name` text NOT NULL, `folder_id` UUID nullable FK folders ON DELETE SET NULL, `created_at`, UNIQUE `(user_id, normalized_url)`, index on `normalized_url`); `article_states` (`user_id` UUID FK CASCADE, `item_id` bigint FK items CASCADE, `read` boolean NOT NULL DEFAULT false, `starred` boolean NOT NULL DEFAULT false, `updated_at`, PRIMARY KEY `(user_id, item_id)`)
- [x] T006 [P] Extend store with user repository methods in `internal/store/users.go` (`UpsertByOIDCSub` keyed by `oidc_sub`; `GetByOIDCSub`; optional email update when present)
- [x] T007 [P] Extend store with subscription/folder/article_state method stubs in `internal/store/subscriptions.go`, `internal/store/folders.go`, `internal/store/article_states.go` (interfaces compiling; bodies filled per story)
- [x] T008 [P] Implement OIDC JWT verifier config in `internal/api/auth/oidc.go` (required `issuer`, required `audience`/`aud` match; reject missing `sub`; discovery + JWKS; zero IdP product names)
- [x] T009 Implement auth middleware in `internal/api/auth/middleware.go` that extracts Bearer token, validates JWT, loads/provisions principal, returns HTTP 401 (never 500) on missing/malformed/invalid/expired/wrong-issuer/wrong-audience/missing-`sub`
- [x] T010 [P] Unit tests for auth middleware claim failures in `internal/api/auth/middleware_test.go`
- [x] T011 Scaffold chi router + `/healthz` + JSON error helpers in `internal/api/httpserver/server.go` and wire config from env (`AUTH_ISSUER`, `AUTH_AUDIENCE`, `DATABASE_URL`, listen addr) in `cmd/api/main.go`
- [x] T012 Implement Feed ensure/delete helpers using shared `internal/urlhash` + client-go in `internal/api/feedbridge/bridge.go` (create-if-not-exists by hash name; delete Feed when instructed)
- [x] T013 Update Feed reconciler subscriber counting in `internal/controller/feed_controller.go` to treat data-plane `subscriptions` count ∪ Subscription CR count as “has subscribers” (skip fetch / allow GC when both zero)
- [x] T014 [P] Scaffold Helm API templates: `charts/weir/templates/deployment-api.yaml`, `service-api.yaml`, `rbac-api.yaml` (Feed create/get/list/watch/delete only), placeholders in `charts/weir/values.yaml` for `auth.issuer`, `auth.audience`, `auth.clientId`, `api.*`
- [x] T015 [P] Add API NetworkPolicy template `charts/weir/templates/networkpolicy-api.yaml` (egress DNS + Postgres + Kubernetes API + configured issuer host only; no general internet)
- [x] T016 [P] Bootstrap API integration test harness with ephemeral Postgres + containerized generic OIDC issuer in `test/api/harness_test.go` (no vendor IdP product APIs in app code)

**Checkpoint**: Migrations apply; API serves `/healthz`; auth middleware unit tests pass; chart templates render; Feed bridge compiles

---

## Phase 3: User Story 1 — Sign In and Private Workspace (Priority: P1) 🎯 MVP

**Goal**: Valid OIDC access token auto-provisions a user by `sub` and returns an empty workspace via `GET /v1/me`; invalid tokens → 401

**Independent Test**: Token for new `sub` → provisioned user + empty counts; same `sub` → same user id; missing/expired/wrong-aud → 401

### Tests for User Story 1

- [x] T017 [P] [US1] Integration: first token provisions user; second call reuses same `users.id` in `test/api/me_test.go`
- [x] T018 [P] [US1] Integration: missing, expired, wrong issuer, wrong audience, missing `sub` → 401 on `/v1/me` in `test/api/auth_test.go`
- [x] T019 [P] [US1] Contract alignment check for `GET /v1/me` vs `specs/002-multi-user-api/contracts/openapi.yaml` in `test/api/me_test.go` (status + required fields)

### Implementation for User Story 1

- [x] T020 [US1] Implement `GET /v1/me` handler in `internal/api/handlers/me.go` (auto-provision via store; return `user`, `subscriptionCount`, `folderCount`)
- [x] T021 [US1] Register protected `/v1/me` route with auth middleware in `internal/api/httpserver/server.go`
- [x] T022 [US1] Wire chart env (`AUTH_ISSUER`, `AUTH_AUDIENCE`, DB URI from PGO secret) into `charts/weir/templates/deployment-api.yaml` and document in `charts/weir/values.yaml`

**Checkpoint**: MVP — OIDC login path yields private empty workspace; auth failures are 401

---

## Phase 4: User Story 2 — Subscribe by URL with Shared Feed (Priority: P1)

**Goal**: Authenticated users create/list subscriptions in Postgres; API ensures exactly one Feed CR per normalized URL (including concurrent creates)

**Independent Test**: User A subscribes to U → one Feed; user B same U → still one Feed; concurrent A+B on fresh URL → one Feed

### Tests for User Story 2

- [x] T023 [P] [US2] Integration: create subscription persists row + ensures Feed in `test/api/subscriptions_test.go`
- [x] T024 [P] [US2] Integration: two users same URL → two subscriptions, one Feed in `test/api/subscriptions_test.go`
- [x] T025 [US2] Integration: concurrent subscribe same new URL → exactly one Feed (SC-004) in `test/api/subscribe_race_test.go`
- [x] T026 [P] [US2] Integration: invalid URL → 4xx and no Feed created in `test/api/subscriptions_test.go`
- [x] T027 [P] [US2] Integration: duplicate subscribe same user+URL is idempotent (200 + same id) in `test/api/subscriptions_test.go`

### Implementation for User Story 2

- [x] T028 [US2] Implement subscription store methods in `internal/store/subscriptions.go` (`Create` with UNIQUE `(user_id, normalized_url)` idempotency; `ListByUser`; `GetByIDForUser`; `CountByNormalizedURL`; normalize via `internal/urlhash`)
- [x] T029 [US2] Implement `POST /v1/subscriptions` and `GET /v1/subscriptions` in `internal/api/handlers/subscriptions.go` (absolute http(s) URL validation; insert then Feed ensure; lists scoped to caller)
- [x] T030 [US2] Implement `GET /v1/subscriptions/{id}` returning 404 for non-owned ids in `internal/api/handlers/subscriptions.go`
- [x] T031 [US2] Register subscription routes in `internal/api/httpserver/server.go` and grant API SA Feed create/get permissions already scaffolded in `charts/weir/templates/rbac-api.yaml`

**Checkpoint**: Shared Feed ensure works through the API; kubectl shows one Feed per URL

---

## Phase 5: User Story 3 — Private Read and Star State (Priority: P1)

**Goal**: Users list articles only from their subscriptions (default all, newest first; optional unread/starred filters) and maintain private read/star flags; cross-user access → 404

**Independent Test**: A and B share a feed; A marks read/starred; B unchanged; A cannot get B’s resources (404)

### Tests for User Story 3

- [x] T032 [P] [US3] Integration: default article list returns all subscribed items newest-first with caller flags in `test/api/articles_test.go`
- [x] T033 [P] [US3] Integration: `unread=true` / `starred=true` filters in `test/api/articles_test.go`
- [x] T034 [P] [US3] Integration: A marks read/starred; B’s flags unchanged; shared body visible to both in `test/api/articles_test.go`
- [x] T035 [US3] Integration: cross-user get/mutate subscription/article-state by id → 404 (never 403) in `test/api/isolation_test.go`

### Implementation for User Story 3

- [x] T036 [US3] Implement article list/get queries in `internal/store/articles.go` (join `items` to caller subscriptions; left-join `article_states`; default order `published_at DESC NULLS LAST`, `id DESC`; filters unread/starred; `limit` default 50 max 100 + opaque cursor)
- [x] T037 [US3] Implement article_state upsert in `internal/store/article_states.go` (`read`/`starred` booleans; absence ≡ unread+unstarred; never mutate `items` body)
- [x] T038 [US3] Implement `GET /v1/articles`, `GET /v1/articles/{id}`, `PATCH /v1/articles/{id}/state` in `internal/api/handlers/articles.go` (404 if item not in caller’s subscriptions)
- [x] T039 [US3] Register article routes in `internal/api/httpserver/server.go`

**Checkpoint**: Isolation + private flags proven by automated negatives (SC-003/SC-006)

---

## Phase 6: User Story 4 — Folders (Priority: P2)

**Goal**: Users create/rename/list/delete flat folders and assign subscriptions; folder delete unfiles subscriptions; foreign folder ids → 404

**Independent Test**: A creates folder, assigns subscription; B cannot read/modify A’s folder (404)

### Tests for User Story 4

- [x] T040 [P] [US4] Integration: create/list/rename/delete folder; delete unfiles subscriptions in `test/api/folders_test.go`
- [x] T041 [P] [US4] Integration: assign subscription `folderId`; foreign folder/subscription ids → 404 in `test/api/folders_test.go`

### Implementation for User Story 4

- [x] T042 [US4] Implement folder store in `internal/store/folders.go` (`Create` with UNIQUE `(user_id, name)`; `ListByUser`; `GetByIDForUser`; `Rename`; `Delete` with subscriptions `folder_id` SET NULL)
- [x] T043 [US4] Implement `GET/POST /v1/folders`, `GET/PATCH/DELETE /v1/folders/{id}` in `internal/api/handlers/folders.go` (name required non-empty trimmed; cross-user → 404)
- [x] T044 [US4] Implement `PATCH /v1/subscriptions/{id}` for `folderId` assign/unfile (must own folder when non-null) in `internal/api/handlers/subscriptions.go`
- [x] T045 [US4] Register folder routes in `internal/api/httpserver/server.go`

**Checkpoint**: Folder UX works with isolation; unfile-on-delete matches assumptions

---

## Phase 7: User Story 5 — Unsubscribe and Shared Feed GC (Priority: P2)

**Goal**: Delete own subscription only; when no PG subscriptions and no Subscription CRs remain for the URL, delete Feed; finalizer clears items

**Independent Test**: Two API subscribers → A deletes (Feed remains) → B deletes (Feed+items gone); non-owned delete → 404

### Tests for User Story 5

- [x] T046 [P] [US5] Integration: non-last unsubscribe leaves Feed; last unsubscribe deletes Feed and items in `test/api/unsubscribe_gc_test.go`
- [x] T047 [P] [US5] Integration: delete non-owned subscription id → 404 with no side effects in `test/api/unsubscribe_gc_test.go`
- [x] T048 [US5] Integration or envtest: concurrent last two unsubscribes still GC Feed exactly once in `test/api/unsubscribe_race_test.go`

### Implementation for User Story 5

- [x] T049 [US5] Implement `DeleteByIDForUser` in `internal/store/subscriptions.go` and subscriber count helper used by GC decision
- [x] T050 [US5] Implement `DELETE /v1/subscriptions/{id}` in `internal/api/handlers/subscriptions.go` (404 if not owned; after delete, if PG count + CR count == 0, delete Feed via `feedbridge`)
- [x] T051 [US5] Verify Feed finalizer still deletes `items` and reconciler dual-count path in `internal/controller/feed_controller.go` (adjust tests in `internal/controller/feed_controller_test.go` if needed)
- [x] T052 [US5] Ensure API RBAC includes Feed delete in `charts/weir/templates/rbac-api.yaml`

**Checkpoint**: SC-005 satisfied — last subscriber triggers end-to-end GC

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Observability, manifest assertions, docs, and quickstart validation

- [x] T053 [P] Add API Prometheus metrics + OTel handler spans (request latency/count by route/status; auth failure counter; no PII labels) in `internal/api/httpserver/metrics.go` and wire in `internal/api/httpserver/server.go`
- [x] T054 [P] Assert rendered API NetworkPolicy has no general internet egress and allows issuer host in `test/api/networkpolicy_test.go` (or helm unittest / template test under `charts/weir/`)
- [x] T055 [P] Add CI/Makefile target that fails if application imports under `internal/` reference known IdP product module paths in `hack/check-no-idp-products.sh`
- [x] T056 Update root `README.md` and `charts/weir/README.md` with API auth values, Service, and separation from operator
- [x] T057 Run `specs/002-multi-user-api/quickstart.md` scenarios A–F against a cluster install and record any chart/value gaps as follow-ups (PKCE public client; in-cluster Authentik discovery; Feed retained while CR `demo-alice` still references URL — expected dual-count GC)
- [x] T058 [P] Structured request logging (request id, user id, route, status) in `internal/api/httpserver/logging.go`

**Checkpoint**: Feature ready for `/speckit-implement`; quickstart paths validated

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup — **BLOCKS** all user stories
- **US1 (Phase 3)**: Depends on Foundational — MVP
- **US2 (Phase 4)**: Depends on Foundational (+ practical dependency on US1 auth/`/v1/me` wiring)
- **US3 (Phase 5)**: Depends on Foundational + US2 (needs subscriptions + items visibility)
- **US4 (Phase 6)**: Depends on Foundational + US2 (subscription assign)
- **US5 (Phase 7)**: Depends on Foundational + US2 (delete/GC path)
- **Polish (Phase 8)**: After desired stories complete

### User Story Dependencies

- **US1 (P1)**: After Foundational — no other story dependency
- **US2 (P1)**: After Foundational; uses auth from US1 middleware
- **US3 (P1)**: After US2 (articles require subscriptions)
- **US4 (P2)**: After US2 (folder assign on subscriptions)
- **US5 (P2)**: After US2 (unsubscribe/GC)

### Within Each User Story

- Tests written to fail first where practical
- Store methods before handlers
- Handlers before route registration
- Story checkpoint before next priority when sequential

### Parallel Opportunities

- Phase 1: T003–T004 in parallel after T001–T002
- Phase 2: T006–T008, T010, T014–T016 in parallel after T005/T009/T011 sequencing as noted
- US1 tests T017–T019 in parallel
- US2 tests T023–T024, T026–T027 in parallel; race T025 after create path exists
- US3 tests T032–T035 in parallel after article handlers land
- US4 tests T040–T041 in parallel
- US5 tests T046–T047 in parallel
- Polish T053–T055, T058 in parallel

---

## Parallel Example: User Story 1

```bash
# Tests in parallel:
Task: "Integration: first token provisions user in test/api/me_test.go"
Task: "Integration: auth failure matrix → 401 in test/api/auth_test.go"
Task: "Contract alignment for GET /v1/me in test/api/me_test.go"

# Then implementation:
Task: "Implement GET /v1/me in internal/api/handlers/me.go"
Task: "Register /v1/me in internal/api/httpserver/server.go"
```

---

## Parallel Example: User Story 2

```bash
Task: "Integration: create subscription + Feed in test/api/subscriptions_test.go"
Task: "Integration: two users one Feed in test/api/subscriptions_test.go"
Task: "Integration: invalid URL 4xx in test/api/subscriptions_test.go"
Task: "Integration: idempotent duplicate subscribe in test/api/subscriptions_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: US1 (OIDC → `/v1/me`)
4. **STOP and VALIDATE** with auth + provision tests
5. Demo empty workspace

### Incremental Delivery

1. Setup + Foundational → foundation ready
2. US1 → auth MVP
3. US2 → subscribe + shared Feed
4. US3 → articles + isolation
5. US4 → folders
6. US5 → unsubscribe + GC
7. Polish → NetworkPolicy proofs, metrics, quickstart

### Parallel Team Strategy

1. Team completes Setup + Foundational together
2. After Foundational:
   - Dev A: US1 then US3
   - Dev B: US2 then US5
   - Dev C: US4 + chart/NetworkPolicy polish
3. Integrate on shared OpenAPI contract

---

## Notes

- [P] = different files, no incomplete-task dependencies
- Cross-user denial is always **404**, never 403
- Audience validation is **required** deployment config
- Default article list = **all** subscribed articles newest-first
- Data-plane subscriptions are source of truth for humans; Subscription CRs remain for 001 kubectl path and count toward Feed GC
- No IdP product names/SDKs in `internal/`
- Suggested next command: `/speckit-implement`
