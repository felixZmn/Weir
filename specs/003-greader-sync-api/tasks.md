---
description: "Task list for Google Reader Compatible Sync API implementation"
---

# Tasks: Google Reader Compatible Sync API

**Input**: Design documents from `/specs/003-greader-sync-api/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included — FR-011 / SC-002–SC-008 require integration coverage and NetNewsWire + Reeder wire fixtures.

**Organization**: Tasks grouped by user story. Phases 1–9 complete (SC-002 wire fixtures on disk).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete work)
- **[Story]**: US1–US5 map to spec user stories
- Paths follow `plan.md` (`cmd/api`, `internal/api`, `internal/store`, `db/migrations`, `test/api`, `testdata/greader`)

## Path Conventions

Repository root: `cmd/`, `internal/`, `charts/weir/`, `db/migrations/`, `test/api/`, `testdata/greader/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Package layout and crypto dependency for sync-credential hashing

- [x] T001 Create `internal/api/greader/` package directory at repository root
- [x] T002 Add `golang.org/x/crypto` (argon2) to `go.mod` for sync-credential hashing
- [x] T003 [P] Document `go test ./test/api/... -run Greader` for greader-focused runs

**Checkpoint**: `go build ./cmd/api/...` succeeds

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Schema, stores, Auth middleware, router, harness

**⚠️ CRITICAL**: User stories depended on this phase

- [x] T004 Create `db/migrations/000003_create_sync_credentials_greader_auth.up.sql` / `.down.sql` per `data-model.md`
- [x] T005 [P] Mirror `000003` into `charts/weir/migrations/`
- [x] T006 [P] Implement argon2id hash/verify in `internal/api/greader/secret.go`
- [x] T007 [P] Implement item-id encode/decode + numeric `FeedStreamID` in `internal/api/greader/ids.go`
- [x] T008 Implement `GetByEmail` in `internal/store/users.go` (case-insensitive)
- [x] T009 Implement sync credential store in `internal/store/sync_credentials.go`
- [x] T010 [P] Implement greader sessions in `internal/store/greader_sessions.go` (hash + prefix; `expires_at = now+604800s`)
- [x] T011 [P] Implement edit tokens in `internal/store/greader_edit_tokens.go`
- [x] T012 Implement Auth middleware in `internal/api/greader/auth.go`
- [x] T013 Mount greader routes (root + `/api/greader.php`) from `internal/api/greader/api.go` / `internal/api/httpserver/`
- [x] T014 Extend `test/api/harness_test.go` for `000003` tables + ClientLogin helpers
- [x] T014a Create `db/migrations/000004_subscription_title_website.up.sql` / `.down.sql` and mirror under `charts/weir/migrations/`; wire migrate Job
- [x] T014b Extend `Subscription` + store scans/updates for `title`/`website`; `GetFolderByName` / `EnsureFolderByName` in `internal/store/`

**Checkpoint**: Migrations apply; dual-mount routes registered; harness boots

---

## Phase 3: User Story 1 — Connect Client With Sync Credential (Priority: P1) 🎯 MVP

**Goal**: Mint/list/revoke sync credentials; ClientLogin issues 2-week Auth; revoke kills sessions; `/token` issues edit tokens

**Independent Test**: Mint → ClientLogin(email+secret) → Auth works on `/reader/api/0/token`; wrong email/secret/revoked → fail; list never returns secret

### Tests for User Story 1

- [x] T016 [P] [US1] Integration: mint returns secret once; list omits secret in `test/api/sync_credentials_test.go` (or equivalent)
- [x] T017 [P] [US1] Integration: ClientLogin success (`SID`+`Auth` only); wrong email/secret; missing email in `test/api/greader_auth_test.go`
- [x] T018 [P] [US1] Integration: revoke invalidates Auth; sibling credential still works in `test/api/greader_auth_test.go`
- [x] T019 [P] [US1] Contract smoke: ClientLogin + `/token` vs NNW/Reeder fixtures in `test/api/greader_fixtures_test.go` (blocked on T061)

### Implementation for User Story 1

- [x] T020 [US1] Native handlers `POST/GET /v1/sync-credentials` and `DELETE /v1/sync-credentials/{id}` in `internal/api/handlers/sync_credentials.go`
- [x] T021 [US1] Register sync-credential routes behind OIDC in `internal/api/httpserver/`
- [x] T022 [US1] `POST|GET /accounts/ClientLogin` in `internal/api/greader/clientlogin.go` (`SID`+`Auth` id/hex; no `LSID`/`expires_in`)
- [x] T023 [US1] `GET /reader/api/0/token` in `internal/api/greader/token.go`
- [x] T024 [US1] `GET /reader/api/0/user-info` in `internal/api/greader/userinfo.go`
- [x] T025 [US1] Structured logging for mint/revoke/ClientLogin (no secret/Auth plaintext)

**Checkpoint**: Client can ClientLogin with email + minted secret and obtain Auth + edit token

---

## Phase 4: User Story 2 — Subscription List and Unread Counts (Priority: P1)

**Goal**: Authenticated session lists subscriptions with canonical `feed/<numeric>` ids and matching unread counts; optional title/website

**Independent Test**: Seed N subscriptions + unread via `/v1`; greader list/unread-count match; empty → empty/zero

### Tests for User Story 2

- [x] T026 [P] [US2] Integration: subscription list matches native set in `test/api/` greader subscription tests
- [x] T027 [P] [US2] Integration: unread-count matches native unread semantics
- [x] T028 [P] [US2] Fixture alignment for list/unread vs T061 fixtures in `test/api/greader_fixtures_test.go`

### Implementation for User Story 2

- [x] T029 [US2] `GET /reader/api/0/subscription/list` in `internal/api/greader/subscriptions.go` (`feed/<numeric>`; title/website → `title`/`htmlUrl`)
- [x] T030 [US2] `GET /reader/api/0/unread-count` in `internal/api/greader/unread.go` (per-feed + reading-list; same numeric ids)
- [x] T031 [P] [US2] `GET /reader/api/0/tag/list` in `internal/api/greader/tags.go`

**Checkpoint**: Connected client shows workspace subscriptions and unread totals with stable feed ids

---

## Phase 5: User Story 3 — Read/Star Round-Trip (Priority: P1)

**Goal**: `edit-tag` updates `article_states`; require valid `T`; unknown items success no-op

**Independent Test**: Mark via greader → native flags match; missing `T` rejected; user B unchanged

### Tests for User Story 3

- [x] T032 [P] [US3] Integration: edit-tag → native flags converge
- [x] T033 [P] [US3] Integration: native mark → greader state reflects
- [x] T034 [P] [US3] Integration: missing/invalid `T` rejects (`X-Reader-Google-Bad-Token`) in `test/api/greader_stream_feed_test.go` / edittag tests
- [x] T035 [P] [US3] Integration: foreign item id success no-op

### Implementation for User Story 3

- [x] T036 [US3] Edit-token validation in `internal/api/greader/edittoken.go` (reject missing/invalid; Auth is not `T`)
- [x] T037 [US3] `POST /reader/api/0/edit-tag` in `internal/api/greader/edittag.go`
- [x] T038 [US3] Unreadable item ids → success no-op in `edittag.go`

**Checkpoint**: Read/star converge; SC-008 satisfied

---

## Phase 6: User Story 4 — Fetch Article Streams (Priority: P1)

**Goal**: Stream contents/ids/contents with correct origin, decimal itemRefs, SQL-scoped per-feed pagination

**Independent Test**: Items only for subscribed feeds; origin matches list ids; per-feed `n=1` continuation stays in-feed

### Tests for User Story 4

- [x] T039 [P] [US4] Integration: reading-list / feed streams scoped to subscriptions
- [x] T040 [P] [US4] Integration: per-feed continuation in `test/api/greader_stream_feed_test.go`
- [x] T041 [P] [US4] Fixture alignment for stream/items vs T061 fixtures

### Implementation for User Story 4

- [x] T042 [US4] `GET /reader/api/0/stream/contents` + `…/*` in `internal/api/greader/stream.go` (`?s=` + path; `origin.streamId` = feed id; `FeedName` filter)
- [x] T043 [P] [US4] `GET /reader/api/0/stream/items/ids` in `internal/api/greader/stream_ids.go` (decimal `itemRefs`)
- [x] T044 [P] [US4] `GET|POST /reader/api/0/stream/items/contents` in `internal/api/greader/stream_contents.go`
- [x] T045 [US4] `ListArticlesOpts.FeedName` in `internal/store/articles.go` for in-query feed pagination
- [x] T045a [US4] Origin index + title/htmlUrl helpers in `internal/api/greader/origin.go`

**Checkpoint**: Client can pull/paginate streams; SC-007 origin binding holds

---

## Phase 7: User Story 5 — Subscribe/Unsubscribe/Edit From Client (Priority: P2)

**Goal**: subscribe/unsubscribe/quickadd + `ac=edit` title/folder; Feed ensure/GC; isolation

**Independent Test**: Subscribe → native + Feed; unsubscribe GC; edit renames; A cannot mutate B

### Tests for User Story 5

- [x] T046 [P] [US5] Integration: quickadd/edit subscribe ensures Feed + subscription
- [x] T047 [P] [US5] Integration: unsubscribe last subscriber GCs Feed; dual-user keeps Feed
- [x] T048 [P] [US5] Integration: invalid URL → failure, no Feed
- [x] T049 [US5] Integration: concurrent greader + native subscribe → one Feed (SC-005)
- [x] T050 [P] [US5] Integration: A cannot unsubscribe B’s feed
- [x] T051 [P] [US5] Fixture alignment for subscription/edit + quickadd vs T061 fixtures
- [x] T051a [P] [US5] Integration: subscribe with `t`/`a` and `ac=edit` rename in `test/api/greader_stream_feed_test.go`

### Implementation for User Story 5

- [x] T052 [US5] `GET|POST /reader/api/0/subscription/edit` in `internal/api/greader/subscription_edit.go` (`subscribe|unsubscribe|edit`, `t`/`a`/`r`, require `T`)
- [x] T053 [US5] `POST /reader/api/0/subscription/quickadd` in `internal/api/greader/quickadd.go`
- [x] T054 [US5] Surface Feed ensure/delete failures as protocol-visible errors

**Checkpoint**: Client-driven lifecycle matches native + GC

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Docs, metrics, quickstart (fixtures deferred to Phase 9)

- [x] T055 [P] Document sync-credential + greader setup in `charts/weir/README.md` / root `README.md` as applicable
- [x] T056 [P] Metrics/counters for ClientLogin, edit-tag, stream fetch in `internal/api/greader/`
- [x] T057 Align `specs/003-greader-sync-api/{spec,plan,research,data-model,quickstart,contracts}` with deployed behavior (2026-11-18 backfill)
- [x] T058 [P] Negative tests: expired Auth / list never returns secret / concurrent mark coherence as covered in `test/api/`

**Checkpoint**: Design artifacts match code; integration suite green without wire fixtures

---

## Phase 9: Acceptance Fixtures (SC-002)

**Purpose**: Close FR-011 / SC-002 with documented NNW + Reeder wire fixtures

**Independent Test**: `go test ./test/api/ -run GreaderFixtures` and fixture-alignment tests pass; quickstart Scenario H green

- [x] T061 [P] Author NetNewsWire wire fixtures under `testdata/greader/netnewswire/` for auth, subscription list, unread-count, stream, edit-tag, unsubscribe matching `contracts/greader-protocol.md` (numeric feed ids; `SID`+`Auth`; required `T`)
- [x] T062 [P] Author Reeder wire fixtures under `testdata/greader/reeder/` for the same operations vs `contracts/greader-protocol.md`
- [x] T063 Extend `test/api/greader_fixtures_test.go` beyond directory non-empty checks to assert key request/response shapes against T061/T062 files (covers former T019/T028/T041/T051)
- [x] T064 [P] Record lab notes or skip criteria for live NNW/Reeder (quickstart Scenario I) in `specs/003-greader-sync-api/quickstart.md` if fixtures alone satisfy SC-002 for CI

**Checkpoint**: SC-002 fixture path green in CI

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup → Foundational → US1 → US2/US3/US4 (parallel after Auth) → US5 → Polish**
- **Phase 9**: Can run now; only depends on stable `contracts/greader-protocol.md` (done)

### User Story Dependencies

- **US1**: Foundation only — MVP attach
- **US2**: Needs US1 Auth
- **US3**: Needs US1 `/token` + edit-token enforcement
- **US4**: Needs US1 Auth; independently testable from US3
- **US5**: Needs US1 `T` + US2 stream id conventions

### Parallel Opportunities

- T061 and T062 in parallel (different fixture trees)
- T063 after both fixture trees exist

---

## Parallel Example: Phase 9

```bash
Task: "Author NNW fixtures in testdata/greader/netnewswire/"
Task: "Author Reeder fixtures in testdata/greader/reeder/"
# Then:
Task: "Extend greader_fixtures_test.go shape assertions"
```

---

## Implementation Strategy

### MVP (already delivered)

US1–US5 protocol surface is implemented and deployed; edit tokens enforced; numeric feed ids + origin binding; title/website; dual mount.

### Next increment

1. Optional live client lab (quickstart Scenario I)
2. Out-of-scope extras (OPML / mark-all) only if a future feature justifies them

### Suggested next MVP scope

**Feature 003 complete for planned scope** — optional Scenario I lab only.

---

## Notes

- [P] = different files, no incomplete dependencies
- Do not invent a password store; hash sync secrets and Auth tokens only
- Zero IdP product names beyond generic OIDC
- Reuse `internal/store` — no parallel greader article tables
- OPML / mark-all-as-read / rename-tag / disable-tag remain **out of scope**
- Format: checkbox + Task ID + optional [P]/[USn] + path in description
