---
description: "Task list for smart feed fetching"
---

# Tasks: Smart Feed Fetching

**Input**: Design documents from `/specs/006-smart-feed-fetch/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md, and constitution XIII require a pure schedule test, a fake-clock host gate, parser fixtures, an ephemeral-Postgres change check, and envtest for the reconciler. Author each story's tests before its implementation. A test is expected to pass only after the implementation tasks named in its description exist.

**Organization**: Tasks are grouped by user story so each story can be checked on its own. US2, US3, and US4 edit the reconciler after US1; do not implement those stories in parallel with each other.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1–US4 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- Schedule math: `internal/schedule/`
- Fetch and gate: `internal/fetch/`
- Reconciler: `internal/controller/feed_controller.go`
- Status: `api/v1alpha1/feed_types.go`, `config/crd/bases/weir.rss_feeds.yaml`, `charts/weir/crds/weir.rss_feeds.yaml`
- Chart: `charts/weir/values.yaml`, `charts/weir/templates/deployment.yaml`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Give the schedule decision a package. No new module, table, migration, or reader file.

- [X] T001 Add `internal/schedule/doc.go` with package `schedule`. The comment states that this package only computes the next check time and one schedule phrase from Feed status, installation limits, and the Feed name. It does not fetch, parse, or import controller-runtime. It follows `specs/006-smart-feed-fetch/data-model.md` and `specs/006-smart-feed-fetch/contracts/feed-status.md`

**Checkpoint**: `go test ./internal/schedule/...` compiles. No file was added under `web/` or `charts/weir/migrations/`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Limits, Feed status fields, and chart wiring that every story reads. The reconciler still uses the old gap until US1.

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [X] T002 [P] Add `internal/fetch/config_test.go`. `Defaults()` has floor 15m, ceiling 24h, default interval 15m, per-host gap 10s, and max concurrent 8. A config with floor `30s` (below 1m), ceiling `8 * 24h` (above 7d), ceiling equal to the floor, default outside the floor and ceiling, per-host `500ms` or `2h`, or max concurrent `0` or `65` is invalid. An invalid config does not return a mix of the bad value and a default. Expected to pass after T003

- [X] T003 Add `Floor`, `Ceiling`, and `MaxConcurrent` to `fetch.Config` in `internal/fetch/config.go`. `Defaults()` sets floor `15 * time.Minute`, ceiling `24 * time.Hour`, `DefaultInterval` `15 * time.Minute`, `PerHostInterval` `10 * time.Second`, and `MaxConcurrent` 8. Add `Normalize(c Config) (Config, error)`. Accepted ranges, quoted from data-model.md: floor at least 1m; ceiling longer than the floor and at most 7d; default gap between floor and ceiling; per-host gap 1s through 1h; simultaneous checks 1 through 64. If any value is outside its range, or the default does not lie between floor and ceiling, return `Defaults()` and a non-nil error. Do not replace only the bad field

- [X] T004 [P] Add `operator.fetch` to `charts/weir/values.yaml`: `floor: 15m`, `ceiling: 24h`, `default: 15m`, `perHost: 10s`, `maxConcurrent: 8`. Comment that `operator.replicaCount` stays 1 because the pace gate is inside one process. In `charts/weir/templates/deployment.yaml`, pass `WEIR_FETCH_FLOOR`, `WEIR_FETCH_CEILING`, `WEIR_FETCH_DEFAULT`, `WEIR_FETCH_PER_HOST`, and `WEIR_FETCH_MAX_CONCURRENT` from those values. Do not add `--leader-elect` and do not add lease RBAC

- [X] T005 In `cmd/main.go`, read those five environment variables onto `fetch.Config` before `fetch.NewClient`. Empty means the `Defaults()` value. Parse durations with `time.ParseDuration` and the concurrent limit with `strconv.Atoi`. Call `fetch.Normalize`. On error, log the error and keep the normalized defaults. Do not exit

- [X] T006 Add the status fields from `specs/006-smart-feed-fetch/data-model.md` to `FeedStatus` in `api/v1alpha1/feed_types.go`: `consecutiveNotFound` int32 minimum 0, `quietStreak` int32 minimum 0, `documentIntervalSeconds` int64 minimum 0, `cacheIntervalSeconds` int64 minimum 0, `serverWaitSeconds` int64 minimum 0, `skipHours` int32, `skipDays` int32, `nextCheckTime` date-time, `scheduleReason` string. Keep `spec.intervalSeconds` minimum 60 and change its comment to say the reconciler ignores it. Add printer columns `Next` (date, `.status.nextCheckTime`) and `Schedule` (string, `.status.scheduleReason`). Regenerate `api/v1alpha1/zz_generated.deepcopy.go` with controller-gen object output. Copy the Feed CRD into both `config/crd/bases/weir.rss_feeds.yaml` and `charts/weir/crds/weir.rss_feeds.yaml`, including the new columns and fields. Do not remove `intervalSeconds`

**Checkpoint**: `go test ./api/v1alpha1/ ./internal/fetch/ ./cmd/` compiles. `operator.replicaCount` is still 1. The reconciler does not yet read the new fields

---

## Phase 3: User Story 1 — Follow the publisher's rhythm (Priority: P1) 🎯 MVP

**Goal**: A feed with a publisher rhythm, a quiet run, or no hint gets one next time and one phrase. The server is not contacted before that time. A stored `intervalSeconds` does not change the wait. Failures still use the existing one-minute curve until US2

**Independent Test**: With a fake clock, a 60-minute ttl lands 60 to 66 minutes later with `Following the publisher's schedule`; no hint lands 15 to 16.5 minutes later with `On the default schedule`; ttl 5 stays on the 15-minute floor with the publisher phrase; a 7-day ttl clamps to 24 hours through 26.4 hours; six quiet successes then a seventh stay at 60 to 66 minutes with `Waiting longer because nothing new was published`; a changed article clears the streak. A reconcile before `nextCheckTime` does not dial the server

### Tests for User Story 1

- [X] T007 [P] [US1] Add `internal/schedule/decide_test.go`. Call the decision with a fixed `lastFetchTime` and Feed names `feed-a` and `feed-b`. Cover quickstart section 1: ttl 60 changed; no hint changed; ttl 5; ttl of 7 days; quiet streak 6 and 7; a changed success after streak 6; `intervalSeconds` 300 and 7200 ignored. Also: the same inputs return the same `nextCheckTime`; `feed-a` and `feed-b` with the same wait do not share that instant; jitter is 0% through 10% and is omitted when `lastFetchTime` is nil; a skip hour with at least 30 minutes left and an otherwise 15-minute wait ends at or after the next UTC hour and uses `Waiting because the publisher asked not to be checked now`; a skip set that leaves under one hour per week is ignored; ttl `0`, a negative ttl, and a non-numeric ttl do not set a document interval. Phrases are exactly the strings in `specs/006-smart-feed-fetch/contracts/feed-status.md`. Expected to pass after T011

- [X] T008 [P] [US1] Add hint fixtures in `internal/parse/hints_test.go`. A document `<ttl>60</ttl>` yields 60 minutes. `<sy:updatePeriod>hourly</sy:updatePeriod>` and `<sy:updateFrequency>2</sy:updateFrequency>` in namespace `http://purl.org/rss/1.0/modules/syndication/` yields 30 minutes. `<ttl>60</ttl>` plus a daily period yields the longer one, 24 hours. `<ttl>0</ttl>` and `<ttl>soon</ttl>` yield no document interval. `<skipHours><hour>0</hour></skipHours>` sets bit 0. `<skipDays><day>Saturday</day></skipDays>` sets the Saturday bit (bit 5 if Monday is bit 0). A skip list that leaves less than one hour in the week yields zero skip bits. Expected to pass after T012

- [X] T009 [P] [US1] Add `internal/store/items_change_test.go` against ephemeral Postgres. Upsert one sanitized item, then upsert the same `title`, `link`, `published_at` (UTC, truncated to one second), and `content_html`: the change flag is false. Change the title: the flag is true. A new `item_key` is true. Expected to pass after T014

- [X] T010 [US1] Add cases to `internal/controller/feed_controller_test.go`. A Feed whose `nextCheckTime` is 10 minutes ahead and whose site is an httptest server is reconciled: the server receives no request, and `status.nextCheckTime` is unchanged. A Feed with `spec.intervalSeconds` 300, no publisher signal, and a successful body is rescheduled 15 to 16.5 minutes after `lastFetchTime`, not 5 minutes. A Feed with no `lastFetchTime`, a free host, and fewer than 8 checks in flight receives its first request within 60 seconds. Two Subscriptions for the same address produce one request for one reconcile. Deleting one Subscription leaves the Feed and does not cause a second request. Deleting the last Subscription removes the Feed, and a later reconcile of that address makes no request. Expected to pass after T015

### Implementation for User Story 1

- [X] T011 [US1] Implement `Decide` in `internal/schedule/decide.go` for the success path and the never-checked path in `specs/006-smart-feed-fetch/data-model.md`. No `lastFetchTime`: due now, phrase `Waiting for the first check`, no floor and no jitter. After success, candidates are the content wait and a valid skip window. Quiet streak below 3 uses the base gap. Streak 3, 4, or 5 uses twice the base, then the ceiling. Streak 6 or more uses four times the base, then the ceiling. Base is the longer of `documentIntervalSeconds` and `cacheIntervalSeconds`, then clamped to floor and ceiling; 0 and 0 means the default gap. A valid publisher signal that the floor or ceiling clamps still uses `Following the publisher's schedule`. Quiet streak at least 3 uses `Waiting longer because nothing new was published` when that stretch sets the wait. Equal candidates use the contract order: nothing new, then publisher schedule, then default schedule. Jitter is `SHA-256(feed name)` mapped onto 0% through 10% of the un-jittered wait, in integer arithmetic, anchored to `lastFetchTime`. Do not implement the failure curve in this task

- [X] T012 [P] [US1] In `internal/parse/parse.go`, return items and hints from the same body. Keep gofeed for items. Use `encoding/xml` only to read `ttl`, `updatePeriod`, `updateFrequency` (syndication namespace `http://purl.org/rss/1.0/modules/syndication/`), `skipHours`/`hour`, and `skipDays`/`day`. Apply the validity rules in T008. Do not add a feed-parser dependency

- [X] T013 [P] [US1] On HTTP 200 and 304, copy `Cache-Control` and `Expires` onto `fetch.Result` in `internal/fetch/client.go`. Do not change non-2xx errors in this task. A `max-age` from 1 minute through 30 days, or a future `Expires` in that same span, is a cache interval. `max-age=0`, `no-cache`, `no-store`, and a past `Expires` are not a signal and must not clear a stored cache interval

- [X] T014 [US1] Change `UpsertItems` in `internal/store/store.go` to return `(changed bool, err error)`. `changed` is true when `item_key` is new or when `title`, `link`, `published_at` truncated to one UTC second, or `content_html` differs from the stored row. Update every current caller. A 304 must not call `UpsertItems`

- [X] T015 [US1] In `internal/controller/feed_controller.go`, stop reading `spec.intervalSeconds`. If `lastFetchTime` is set and `Decide` says the next time is in the future, patch `nextCheckTime` and `scheduleReason` when they differ and return `RequeueAfter` without fetching. The first attempt (nil `lastFetchTime`) still fetches. On success, update document and cache intervals only when the response carries a new valid signal, set `quietStreak` from the upsert flag (304 counts as quiet and clears `consecutiveFails`), set Ready True with message containing `nothing new` or `stored articles from this check`, and store the decided next time. Leave the existing failure `backoff` in place for US2

**Checkpoint**: T007 through T010 pass. Two subscribers of one address still cause one fetch. A reconcile before the next time does not dial out

---

## Phase 4: User Story 2 — Back off when checks are failing (Priority: P1)

**Goal**: Failures wait 15 minutes, then double, up to the ceiling. The third consecutive 404 or 410 waits the ceiling and is described as unavailable. A 429 or a 503 with Retry-After waits at least as long as the server asked, up to 7 days. A success clears the failure state

**Independent Test**: First, second, and third timeouts wait 15–16.5m, 30–33m, and 60–66m with `Waiting after a failed check`. A 2-hour Retry-After waits 2 hours to 2 hours 12 minutes with `Waiting because the server asked`. The third consecutive 404 waits 24 to 26.4 hours with `Waiting because the feed address is unavailable`. One 404 does not use that phrase. A later success returns to the base gap

### Tests for User Story 2

- [X] T016 [P] [US2] Add `internal/schedule/failure_test.go`. From a fixed `lastFetchTime` and floor 15m: failure counts 1, 2, and 3 wait 15–16.5m, 30–33m, and 60–66m with `Waiting after a failed check`. A quiet streak of 6 does not lengthen a failure wait. `serverWaitSeconds` of 7200 on a failure beats the curve and uses `Waiting because the server asked`, and the wait is at most 7 days plus 10% jitter. `consecutiveNotFound` 1 or 2 uses the failure curve and not the unavailable phrase. `consecutiveNotFound` 3 uses the 24h ceiling and `Waiting because the feed address is unavailable`. A blocked-target input uses the ceiling and `Waiting after a failed check`. A following success clears fails, not-found, and server wait and returns to the base gap. Expected to pass after T018

- [X] T017 [P] [US2] Extend `internal/fetch/client_test.go`. A 404 and a 410 return a structured error that exposes status 404 or 410. A 429 with `Retry-After: 7200` exposes 7200 seconds. A 503 with an HTTP-date `Retry-After` two hours ahead exposes a wait within a second of two hours. A 503 without `Retry-After` exposes status 503 and no wait. A 200 that includes `Retry-After` does not expose a server wait. `Retry-After` above 7 days is capped at 7 days. Expected to pass after T019

### Implementation for User Story 2

- [X] T018 [US2] Extend `Decide` in `internal/schedule/decide.go` with the failure candidates from data-model.md. Wait is `floor × 2^(consecutiveFails-1)`, capped at the ceiling. The third or later `consecutiveNotFound` replaces that curve with the ceiling. A blocked target uses the ceiling. `serverWaitSeconds` is a candidate only when it is non-zero, capped at 7 days. The quiet streak is not a candidate. Skip windows already known remain a candidate and may extend past the ceiling. When candidates tie, use the contract order: server asked, skip window, address unavailable, failed check

- [X] T019 [US2] Stop collapsing every non-2xx into one string in `internal/fetch/client.go`. Return the status code. Parse `Retry-After` only for 429 and 503, as delta-seconds or an HTTP date, and cap it at 7 days. Keep `BlockedTarget`, `SizeLimit`, `Timeout`, and redirect-limit errors distinct. A redirect limit of 5 stays

- [X] T020 [US2] In `internal/controller/feed_controller.go`, delete the one-minute `backoff` requeue. On failure, increment `consecutiveFails` and `errorCount`. 404 and 410 increment `consecutiveNotFound`; every other outcome, including success, sets `consecutiveNotFound` to 0. Store `serverWaitSeconds` only for a 429 or a 503 with a usable wait; clear it on success and on any other failure. Ready is False. Messages contain the contract text: `timed out`, `too large`, `unreadable document`, `not found`, `feed address is unavailable` (only when `consecutiveNotFound` is 3 or more), `access refused`, `server error`, `blocked address`, `too many redirects`, `could not connect`. Reasons are `Timeout`, `SizeLimit`, `ParseFailed`, `NotFound`, `Unavailable`, `AccessRefused`, `ServerError`, `BlockedTarget`, `RedirectLimit`, `FetchFailed`. A blocked target waits the ceiling. A success clears `consecutiveFails` and `serverWaitSeconds`

**Checkpoint**: T016 and T017 pass, and the US1 tests still pass. In the hour after a first timeout the decided times show at most three contacts

---

## Phase 5: User Story 3 — Leave each news site room (Priority: P2)

**Goal**: One check at a time per host, at least 10 seconds between starts, and at most 8 checks in flight. A due feed that is held shows `Waiting for this site's turn` and keeps its decided `nextCheckTime`. A backlog is not sped up. A future next time survives a new gate

**Independent Test**: With a fake clock, 20 due feeds on one host start one at a time, 10 to 20 seconds apart. 100 due feeds on one host still do, and the last start is at least 15 minutes after the first. Eight hosts never exceed 8 in flight. Rebuilding the gate does not start a feed whose next time is ahead

### Tests for User Story 3

- [X] T021 [P] [US3] Add `internal/fetch/gate_test.go` with a fake clock. Default gap 10s and max concurrent 8. Twenty due feeds on host `news.example` start one at a time with 10 to 20 seconds between starts. One hundred due feeds on that host do too, and the 100th start is at least 15 minutes after the first. Eight feeds on eight hosts never have more than 8 starts in flight. A feed whose next time is in the future is not started. A second `TryStart` while one check for that host is in flight is refused. After `Release`, the next start is still at least 10 seconds after the previous start. Expected to pass after T022

### Implementation for User Story 3

- [X] T022 [US3] Add `internal/fetch/gate.go`. `TryStart(host string, now time.Time) bool` takes a global slot only when fewer than `MaxConcurrent` fetches are in flight, the host has none in flight, and `now` is at least `PerHostInterval` after that host's last start. `NextStart(host string, now time.Time) time.Time` is when a refused host may try again. `Release(host string)` drops the in-flight count. Do not block. Do not use `rate.Limiter` for this gate. The existing `HostLimiter` must no longer be called from `Client.Get`

- [X] T023 [US3] In `internal/controller/feed_controller.go` `SetupWithManager`, set `MaxConcurrentReconciles` to `Cfg.MaxConcurrent` (default 8). Pass the host name of `spec.url` to `TryStart`, `NextStart`, and `Release`. `www.example.com` and `example.com` are different hosts. Do not use a redirect target as the host key. When the feed is due and `TryStart` is false, set `scheduleReason` to `Waiting for this site's turn`, do not change `nextCheckTime`, and `RequeueAfter` until `NextStart`. Do not raise `MaxConcurrent` because many feeds are due. On fetch return, `Release` the host, including on error. A feed that is not yet due does not call `TryStart`

**Checkpoint**: T021 passes. A Feed with `nextCheckTime` in the future is not fetched when the process starts again. `charts/weir/values.yaml` still has `operator.replicaCount: 1`

---

## Phase 6: User Story 4 — See why the next check waits (Priority: P2)

**Goal**: `kubectl` shows the next time, one schedule phrase, and Ready. The process counters split changed, unchanged, failed, and server-asked. The reader gains no fetch control

**Independent Test**: After a changed check, an unchanged check, a timeout, and a 429, the matching outcome counter increases by one and the other three do not. Ready is not True before the first attempt finishes. Restarting does not clear `nextCheckTime` or `scheduleReason`

### Tests for User Story 4

- [X] T024 [P] [US4] Extend `internal/controller/feed_controller_test.go`. One changed body increments `weir_feed_fetch_outcomes_total{result="changed"}`. A 304 increments `unchanged`. A timeout increments `failed`. A 429 increments `retry_after`. Each check increments exactly one of those four. A 503 with `Retry-After` increments `retry_after` and does not increment `weir_feed_errors_total`. A 503 without it increments `failed` and `weir_feed_errors_total{reason="ServerError"}`. The third consecutive 404 increments `failed` and `weir_feed_errors_total{reason="Unavailable"}`. Do not add `internal/metrics/outcomes_test.go`. Expected to pass after T025 and T026

### Implementation for User Story 4

- [X] T025 [US4] In `internal/metrics/metrics.go`, accept outcome results `changed`, `unchanged`, `failed`, and `retry_after` only. Stop incrementing `success`, `not_modified`, `error`, and `parse_error`. Keep `weir_feed_fetch_duration_seconds` labeled by feed and `weir_feed_errors_total` labeled by the Ready reason. Do not add a second outcome metric

- [X] T026 [US4] In `internal/controller/feed_controller.go`, increment exactly one outcome per completed check, using the rules in `specs/006-smart-feed-fetch/contracts/metrics.md`. Before any attempt has completed, do not set Ready True; the schedule phrase remains `Waiting for the first check` unless the gate is holding the feed. Do not clear `nextCheckTime`, `scheduleReason`, streaks, publisher intervals, or skip bits on startup

- [X] T027 [US4] Do not add a fetch or refresh control, and do not change the empty-feed copy. No file under `web/` is part of this feature. If a search shows a new control, remove it

**Checkpoint**: T024 passes. `kubectl get feed <name> -o jsonpath='{.status.nextCheckTime} {.status.scheduleReason}'` can show a time and one contract phrase. The reader empty state is unchanged

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Quickstart commands and leftover old schedule behavior

- [X] T028 [P] Run the quickstart commands in `specs/006-smart-feed-fetch/quickstart.md` sections 1 through 4: `go test ./internal/schedule/ ./internal/fetch/ ./internal/parse/ ./internal/controller/ ./internal/store/`. Fix only failures that come from this feature

- [X] T029 Search `internal/controller/feed_controller.go` for the old backoff (`BackoffInitial`, a one-minute requeue, and any read of `Spec.IntervalSeconds`). Remove leftover uses. `spec.intervalSeconds` remains on the CRD

- [X] T030 [P] Confirm `charts/weir/templates/deployment.yaml` passes the five `WEIR_FETCH_*` variables and does not set `replicaCount` above the values default of 1

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup. Blocks every story
- **US1 (Phase 3)**: Depends on Foundational. No dependency on US2–US4
- **US2 (Phase 4)**: Depends on US1 (`Decide` and `fetch.Result` exist)
- **US3 (Phase 5)**: Depends on US1 (the reconciler already skips early fetches). Can follow US2 so failure waits and the gate land in one controller edit sequence
- **US4 (Phase 6)**: Depends on US1 and US2 so every outcome exists to count. The gate phrase from US3 should already be set
- **Polish (Phase 7)**: Depends on the stories being present

### User Story Dependencies

- **US1 (P1)**: First implementable story. MVP
- **US2 (P1)**: Extends `internal/schedule/decide.go`, `internal/fetch/client.go`, and the reconciler. Not parallel with US1
- **US3 (P2)**: Adds `internal/fetch/gate.go` and edits the reconciler. Not parallel with US2
- **US4 (P2)**: Edits metrics and the reconciler. Not parallel with US3

### Within Each User Story

- Tests are written first and fail until the named implementation tasks exist
- Pure decision and parser before the reconciler
- US1 checkpoint before replacing the failure curve

### Parallel Opportunities

- T002 and T004 can run together
- T007, T008, and T009 can run together
- T012 and T013 can run together after T011 has defined the hint types they fill
- T016 and T017 can run together
- T028 and T030 can run together

---

## Parallel Example: User Story 1

```bash
# Tests together, before implementation:
# T007 internal/schedule/decide_test.go
# T008 internal/parse/hints_test.go
# T009 internal/store/items_change_test.go

# After Decide exists, hints and cache headers together:
# T012 internal/parse/parse.go
# T013 internal/fetch/client.go
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2
2. Complete Phase 3 (US1)
3. Stop and run `go test ./internal/schedule/ ./internal/parse/ ./internal/store/ ./internal/controller/`
4. Publisher rhythm, quiet stretch, and "do not fetch early" are in place. Failures still use the old one-minute curve until US2

### Incremental Delivery

1. Setup + Foundational
2. US1 → rhythm and early-fetch guard
3. US2 → failure curve, unavailable, Retry-After
4. US3 → host gate and the 8-check cap, including a 100-feed backlog
5. US4 → phrases already stored, outcome counters, no reader control
6. Polish → quickstart `go test` line

### Parallel Team Strategy

One person should own `internal/controller/feed_controller.go` through US1–US4 in order. A second person can take T007–T009, then T012 and T013, while the first owns `Decide` and the reconciler.

---

## Notes

- [P] tasks use different files
- Quote schedule phrases exactly. They are the operator-visible contract
- Do not add a table, a migration, a WebSub client, or a reader refresh control
- `spec.intervalSeconds` stays and is ignored
- Commit after each phase checkpoint
