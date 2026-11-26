---
description: "Task list for showing each feed's own icon"
---

# Tasks: Show Feed Icons

**Input**: Design documents from `/specs/007-show-feed-icons/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md, and constitution XIII require document fixtures, an httptest collector, ephemeral Postgres for the icon row, an API isolation test, and a reader fallback test. Author each story's tests before its implementation. A test is expected to pass only after the implementation tasks named in its description exist.

**Organization**: Tasks are grouped by user story. US2 and US3 edit the collector and the Feed reconciler after US1. Do not implement those three stories in parallel.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1–US3 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- Collection: `internal/icon/`
- Fetch redirects: `internal/fetch/client.go`
- Reconciler: `internal/controller/feed_controller.go`
- Row: `internal/store/icons.go`, `db/migrations/000005_create_feed_icons.up.sql`, `charts/weir/migrations/000005_create_feed_icons.up.sql`
- API: `internal/api/handlers/icons.go`, `internal/api/handlers/subscriptions.go`, `internal/api/handlers/articles.go`, `internal/api/httpserver/server.go`
- Reader: `web/src/reader/feed-icon.tsx`, `web/src/reader/nav.tsx`, `web/src/reader/article-list.tsx`, `web/src/reader/article-pane.tsx`, `web/src/api/client.ts`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Give icon collection a package and the image-header library. No CRD change, no Helm value, no reader file yet.

- [X] T001 Add `golang.org/x/image` to `go.mod` and `go.sum` for WebP and ICO header checks. Do not add another module. `golang.org/x/net/html` is already in the module graph and is the HTML parser for favicon links

- [X] T002 [P] Add `internal/icon/doc.go` with package `icon`. The comment states that this package reads icon candidates from a feed document, chooses a favicon, and decides whether bytes are a usable picture. It does not import controller-runtime. It follows `specs/007-show-feed-icons/contracts/collection.md` and `specs/007-show-feed-icons/research.md`

**Checkpoint**: `go test ./internal/icon/...` compiles. No file was added under `web/` or `api/v1alpha1/`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The shared `feed_icons` row and the store calls every story uses. The reconciler does not collect yet.

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [X] T003 Add identical `db/migrations/000005_create_feed_icons.up.sql` and `charts/weir/migrations/000005_create_feed_icons.up.sql`, plus matching `.down.sql` files that contain only `DROP TABLE IF EXISTS feed_icons`. The up file creates `feed_icons` with columns from `specs/007-show-feed-icons/data-model.md`: `feed_id TEXT PRIMARY KEY`, `content BYTEA` NULL, `media_type TEXT` NULL, `source_kind TEXT` NULL, `source_url TEXT` NULL, `content_sha256 TEXT` NULL, `website_url TEXT` NULL, `candidates JSONB NOT NULL DEFAULT '[]'::jsonb`, `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`. Checks, quoted from that data model: `content`, `media_type`, `source_kind`, and `content_sha256` are all NULL or all set; `octet_length(content)` is NULL or at most 1,000,000; `source_kind`, when set, is `feed-icon`, `feed-logo`, `site-favicon`, or `host-favicon`; `media_type`, when set, is `image/png`, `image/jpeg`, `image/gif`, `image/webp`, `image/x-icon`, or `image/svg+xml`

- [X] T004 Register `000005_create_feed_icons.up.sql` in `charts/weir/templates/migrations-configmap.yaml` and run it from `charts/weir/templates/migration-job.yaml` immediately after `000004_subscription_title_website.up.sql`. Do not add a Helm value

- [X] T005 [P] In `test/api/harness_test.go`, create `feed_icons` with the same columns and checks as T003, using `CREATE TABLE IF NOT EXISTS`, so article and subscription tests keep working after the later join. Skip nothing when `DATABASE_URL` is already required by `startHarness`

- [X] T006 [P] Add `internal/store/icons_test.go`. Skip when `DATABASE_URL` is unset. Apply `db/migrations/000005_create_feed_icons.up.sql` before the assertions. A saved row round-trips `content`, `media_type`, `source_kind`, `source_url`, `content_sha256`, `website_url`, and `candidates`. A row with `content` set and `content_sha256` empty is rejected. A row whose `content` is longer than 1,000,000 bytes is rejected. `source_kind` `nope` and `media_type` `text/html` are rejected. `DeleteFeedIcon` removes that `feed_id` and leaves a different `feed_id` in place. Expected to pass after T007

- [X] T007 Add `internal/store/icons.go` with `SaveFeedIcon`, `GetFeedIcon`, `IconHash`, and `DeleteFeedIcon` on `*Store`. `feed_id` is the primary key. `SaveFeedIcon` writes `candidates` and `website_url` on every call and sets `updated_at` to `NOW()`. It writes `content`, `media_type`, `source_kind`, `source_url`, and `content_sha256` together. When the new `content_sha256` equals the stored hash, leave the stored `content` bytes in place. `IconHash` returns the lowercase hex when `content` is not NULL, and an empty string when the row is missing or `content` is NULL. Do not add a column to `subscriptions` or `items`

**Checkpoint**: With `DATABASE_URL` set, `go test ./internal/store/ -run Icon` passes. The Feed reconciler does not read `feed_icons` yet

---

## Phase 3: User Story 1 — Tell feeds apart by their icon (Priority: P1) 🎯 MVP

**Goal**: After a successful check, the feed's own picture is stored and shown in the library row, on the article card, and on the open article. A small feed icon beats a logo, a feed picture beats a website favicon, and a website favicon beats the feed host

**Independent Test**: Three httptest feeds publish a small icon, only a larger logo, and only a website favicon. After each successful check the stored bytes match that source, and a follower's subscription and article JSON carry the same `iconHash`. The reader draws that picture in all three places

### Tests for User Story 1

- [X] T008 [P] [US1] Add `internal/icon/document_test.go`. Cover quickstart section 1, without HTTP: Atom `icon` beats Atom `logo`; JSON Feed `favicon` beats JSON Feed `icon`; RSS `channel/image/url` is the only feed candidate when no small icon exists; a relative icon URL is resolved against the feed's stored address; a `data:` image is an embedded candidate and not a URL; an icon inside `item` or `entry` is ignored. Kinds are `feed-icon` then `feed-logo`. Expected to pass after T013

- [X] T009 [P] [US1] Add `internal/icon/favicon_test.go`. From a website page, a square 32-pixel icon beats a 180-pixel icon. `sizes="any"` beats a sized square. When no `sizes` is present, the first `rel="icon"` in document order wins. When the page names no icon, the candidate is `/favicon.ico` on that origin. Link URLs are resolved against the page address. Expected to pass after T014

- [X] T010 [P] [US1] Add `internal/icon/collect_test.go` with httptest. A feed picture and a different website favicon stores the feed picture and does not request the website. No feed picture and a website `link` stores that favicon. No website and a favicon only on the feed host stores the host favicon with kind `host-favicon`. An embedded `data:` image stores those bytes and makes no second request. The saved `content_sha256` is the lowercase hex SHA-256 of the bytes. `website_url` and the ordered `candidates` list are saved even when every candidate fails. Allow the test client to dial `127.0.0.1`. Expected to pass after T016

- [X] T011 [P] [US1] Add `test/api/feed_icon_test.go` using `startHarness`. The bridge namespace is `test`. Insert a `feed_icons` row at `test/{feedName}` and a subscription for the caller. `GET /v1/feeds/{feedName}/icon` returns the bytes, the stored media type, `X-Content-Type-Options: nosniff`, `Cache-Control: private, max-age=86400`, `Content-Security-Policy: default-src 'none'`, and an ETag that is the quoted `iconHash`. Subscription list, get, create, and patch JSON include `iconHash`. Article list and get JSON include the same `iconHash`. A feed with no bytes omits `iconHash`. No bearer token is 401. Expected to pass after T019 and T020

- [X] T012 [P] [US1] Add `web/src/reader/feed-icon.test.tsx`, and extend `web/src/reader/article-pane.test.tsx`. With `iconHash` set and the icon fetch returning a PNG blob, the library row (`LibraryNav` in `web/src/reader/nav.tsx`), the article card (`ArticleList` in `web/src/reader/article-list.tsx`), and the open article (`ArticlePane`) each show an `img` whose alternative text is empty and that is hidden from assistive technology. The image request uses the bearer token and `/v1/feeds/{feedName}/icon`. The feed name remains visible. All, Unread, Starred, and a folder do not render that picture. Expected to pass after T021

### Implementation for User Story 1

- [X] T013 [P] [US1] Implement document scanning in `internal/icon/document.go`. Do not read gofeed's single image field. If the trimmed body starts with `{`, read JSON Feed `favicon` (`feed-icon`), `icon` (`feed-logo`), and `home_page_url`. Otherwise read only direct channel or feed children, not elements inside `item` or `entry`: Atom `icon` (`feed-icon`), Atom `logo` (`feed-logo`), RSS `channel/image/url` (`feed-logo`), RSS `channel/link`, and the Atom alternate HTML `link`. A `data:` image is embedded. Resolve a relative URL against the feed's stored address. Ignore iTunes images

- [X] T014 [P] [US1] Implement favicon choice in `internal/icon/favicon.go` using `golang.org/x/net/html`. Follow the order in `specs/007-show-feed-icons/contracts/collection.md`: `link` elements in `head` whose `rel` contains `icon` or `apple-touch-icon`; prefer a square; `sizes="any"` wins; otherwise the size closest to 32; if none declare a size, the first `rel="icon"`; if the page names none, `/favicon.ico` on that origin. Read at most 1,000,000 bytes of HTML

- [X] T015 [P] [US1] Implement `Validate` in `internal/icon/validate.go` for PNG, JPEG, GIF, WebP, and ICO. Ignore the server content type and sniff the bytes. Reject a body larger than 1,000,000 bytes before decoding. Reject a raster whose longer side is greater than 1024. In an ICO, a zero dimension means 256, and any directory entry over 1024 rejects the file. Use header-only decode (`image.DecodeConfig`, `golang.org/x/image/webp`, `golang.org/x/image/ico`) so the pixel buffer is not allocated. Stored media types are `image/png`, `image/jpeg`, `image/gif`, `image/webp`, and `image/x-icon`. Reject SVG in this task; T026 replaces that rejection with the safe subset. Store the original bytes

- [X] T016 [US1] Implement `Collect` in `internal/icon/collect.go` for a full document. Try candidates in the contract order: `feed-icon`, `feed-logo`, `site-favicon`, `host-favicon`. Skip `host-favicon` when its origin equals the website origin. Use `fetch.Client.Get` for URL candidates. The first usable picture wins. Save `website_url` and the full candidate list, including failed ones, through `SaveFeedIcon`. A failed candidate does not stop the walk

- [X] T017 [P] [US1] Add counter `weir_feed_icon_results_total` with label `result` in `internal/metrics/metrics.go`. Register it on the existing controller-runtime registry. Do not add a `feed` label. Do not increment `weir_feed_fetch_outcomes_total` from this counter

- [X] T018 [US1] In `internal/controller/feed_controller.go`, after a successful article upsert inside `noteFetched`, call `Collect` with `feed_id` of `namespace/name` and a 5-second context. When `Store` is nil, skip collection. Log a collection error and do not return it. Do not change Ready, the schedule phrase, or `weir_feed_fetch_outcomes_total`. Do not collect from `noteFailure` or `noteParse`. Increment `weir_feed_icon_results_total` with `stored` when the hash is new or replaced, and `absent` when the check finishes with no bytes. This call stays inside the per-host gate that already wraps `check`

- [X] T019 [P] [US1] Add `GET /v1/feeds/{feedName}/icon` in `internal/api/handlers/icons.go` and register it inside the existing bearer group in `internal/api/httpserver/server.go`. `feed_id` is `Bridge.Namespace + "/" + feedName`. A caller with no subscription for that `feed_name`, or a row with no bytes, gets `404` and body `not found` for both cases. A missing bearer token stays `401`. `If-None-Match` equal to the quoted hash returns `304` and an empty body. A `200` sends the stored media type, `X-Content-Type-Options: nosniff`, `Cache-Control: private, max-age=86400`, `Content-Security-Policy: default-src 'none'`, and `ETag` as the quoted lowercase hash

- [X] T020 [US1] Add derived `iconHash` in `internal/api/handlers/subscriptions.go` and `internal/api/handlers/articles.go`. On subscription list, get, create, and patch, set it from `IconHash` for `Bridge.Namespace + "/" + feedName` before `subJSON`. Omit the field when the hash is empty or `Bridge` is nil. On `ListArticlesForUser` and `GetArticleForUser` in `internal/store/articles.go`, left-join `feed_icons` on `feed_id` where `content` is not NULL and return `content_sha256` as `iconHash`. Omit it from `articleJSON` when empty. Do not add the field to Google Reader or OPML responses

- [X] T021 [US1] Show the picture from `specs/007-show-feed-icons/contracts/ui.md` in `web/src/reader/feed-icon.tsx`, `web/src/reader/nav.tsx`, `web/src/reader/article-list.tsx`, `web/src/reader/article-pane.tsx`, `web/src/reader/shell.css`, and `web/src/api/client.ts`. Add optional `iconHash` to `Subscription` and `Article`. Fetch `/v1/feeds/{feedName}/icon` with the existing bearer helper and draw a blob URL. Do not assign a publisher address as an image source. The box is the current `1em` square, `object-fit: contain`, with the whole picture visible and not stretched. The image is decorative: empty `alt` and `aria-hidden`. The library row uses the subscription hash. The card and the open article use the article hash. Reuse one blob for the same feed name and hash for the session. Keep `RssIcon` when `iconHash` is absent. Do not change All, Unread, Starred, folder marks, thumbnails, or the page `img-src` policy

**Checkpoint**: T008 through T012 pass. A follower sees three different pictures. Opening the library does not request the publisher for the icon

---

## Phase 4: User Story 2 — Keep a clear mark when no icon can be shown (Priority: P1)

**Goal**: An unusable, hostile, or unreachable picture is skipped. Articles from that check are still stored. The reader keeps the generic mark and the feed name, with no broken-image marker

**Independent Test**: A feed whose only icon URL returns 404, a feed whose icon is not a picture, and a feed with no icon and no favicon still list their articles. Each library row shows the generic mark and the feed name. Ready stays a success

### Tests for User Story 2

- [X] T022 [P] [US2] Add `internal/icon/validate_test.go`. Reject a body larger than 1,000,000 bytes, a PNG whose longer side is 1025, an ICO entry whose side is 1025, and an ICO dimension of 0 treated as 256 that then exceeds 1024. Reject HTML bytes labeled `image/png`. Reject an SVG with a doctype, an entity declaration, `script`, `foreignObject`, `iframe`, `embed`, `object`, `image`, `use`, `animate`, `animateTransform`, `animateMotion`, `set`, an `on…` attribute, a style containing `url(` or `expression(`, an external `href` or `src`, or a pixel width or height above 1024. Accept a static SVG whose width and height are missing, and accept a GIF, JPEG, WebP, and ICO at or under those caps. Expected to pass after T026

- [X] T023 [P] [US2] Extend `internal/fetch/client_test.go`. `CheckRedirect` runs `ResolveAndCheck` on the next host with the same allow lists as the first hop. A redirect to a loopback host that is not in `AllowHosts` is refused. A redirect to `127.0.0.1` remains allowed when that host is allow-listed. The existing cap stays: stop when `len(via) >= RedirectLimit`. Do not raise the cap. Expected to pass after T027

- [X] T024 [P] [US2] Extend `internal/controller/feed_controller_test.go` and `internal/icon/collect_test.go`. Skip the reconciler case when `DATABASE_URL` is unset. A document whose icon URL returns 404 still stores the article, Ready is True, and the message contains `stored articles`. `weir_feed_fetch_outcomes_total` does not gain a `failed` result from the icon. `weir_feed_icon_results_total{result="absent"}` increases. A candidate that does not answer before the budget is skipped and a later PNG is stored; the test sets the budget below 5 seconds so it does not sleep 5 seconds. A redirect chain that trips the existing redirect cap is skipped and the next usable candidate is stored. Expected to pass after T026 and T028

- [X] T025 [P] [US2] Extend `web/src/reader/feed-icon.test.tsx`. A feed with no `iconHash`, and a feed whose icon fetch returns 404, render the generic feed mark. The feed name remains readable. No broken-image marker is shown. Expected to pass after T029

### Implementation for User Story 2

- [X] T026 [US2] Finish `Validate` in `internal/icon/validate.go` for SVG. Accept UTF-8 XML with an `svg` root and no doctype or entity declaration. Reject the elements and attributes listed in T022. A missing SVG width and height is allowed. A pixel width or height above 1024 is rejected. A `viewBox` alone is not a pixel size. Store `image/svg+xml` and the original bytes. `Collect` already skips an unusable candidate; do not stop the walk

- [X] T027 [P] [US2] In `internal/fetch/client.go`, call `ResolveAndCheck` from `CheckRedirect` on the next host, using `AllowCIDRs` and `AllowHosts`. Keep `RedirectLimit` at 5. A refused hop returns the existing redirect-style error so `Collect` treats that candidate as unusable

- [X] T028 [US2] In `internal/controller/feed_controller.go`, bound icon collection with `5 * time.Second` and allow a test to shorten that value. A cancelled or expired budget, a refused address, or a non-picture response logs and leaves Ready, the schedule, and the fetch outcome as the article check already set them. Do not add a Helm value

- [X] T029 [US2] In `web/src/reader/feed-icon.tsx`, a non-OK icon response or a response that cannot be drawn falls back to `RssIcon`. Do not leave an `img` in the document for that failure. The feed name is rendered by the existing row, card, and article source line and must not be removed

**Checkpoint**: T022 through T025 pass, and the US1 tests still pass. A missing icon does not drop articles

---

## Phase 5: User Story 3 — Share one current icon per feed address (Priority: P2)

**Goal**: One stored picture per feed address. A later check replaces it when the bytes change and keeps it when recollection fails. The last follower's feed deletion removes the row. A new follower sees the stored hash without another icon check

**Independent Test**: Two accounts that follow one address share one hash and one icon response. A not-modified feed check that serves a new PNG changes that hash. A failed recollection keeps the previous PNG. Deleting the feed removes the row

### Tests for User Story 3

- [X] T030 [P] [US3] Add `internal/icon/replay_test.go`. A not-modified replay walks the stored URL candidates and does not fetch an embedded candidate. When the stored picture came from an embedded candidate, the bytes stay and no URL is fetched. A new PNG replaces `content_sha256`. When every URL candidate fails, the previous bytes, media type, source kind, source URL, and hash stay. Expected to pass after T033

- [X] T031 [P] [US3] Extend `test/api/feed_icon_test.go` and `internal/controller/feed_controller_test.go`. Two subscriptions for one `feed_name` share one `feed_icons` row and the same `iconHash`. The account that does not follow it gets `404` `not found` from `GET /v1/feeds/{feedName}/icon`. `If-None-Match` of the current quoted hash returns `304`. After the feed finalizer runs, the row is gone and a follower's JSON omits `iconHash`. A second successful check whose icon URL returns a different PNG changes the hash. A following not-modified response whose icon URL fails leaves the previous hash. Skip the reconciler case when `DATABASE_URL` is unset. Expected to pass after T034

- [X] T032 [P] [US3] Extend `web/src/reader/feed-icon.test.tsx` or add `web/src/reader/icon-refresh.test.tsx`. When an article load includes an `iconHash` the cached subscription does not have, the subscription query is invalidated once. Fetch the icon again when the hash changes. There is no timer and no separate refresh control. Expected to pass after T035

### Implementation for User Story 3

- [X] T033 [US3] Add not-modified replay to `internal/icon/collect.go`. Walk the stored `candidates`. Do not fetch `embedded: true`. If the stored picture's `source_url` is empty and its kind is `feed-icon` or `feed-logo`, keep it and stop. Fetch URL candidates in order under the same budget. Replace stored bytes only when the new SHA-256 differs. If none succeed, keep the stored picture and do not clear `content`

- [X] T034 [US3] In `internal/controller/feed_controller.go`, call replay from `noteNotModified` after the quiet success is recorded, with the same error handling as `noteFetched`. Do not run replay when the article check failed. In `finalize`, call `DeleteFeedIcon` for `namespace/name` in addition to `DeleteByFeed`. A later subscribe must not see the deleted hash until the next successful check writes a new row. Increment `kept` when recollection fails or the hash matches and bytes remain

- [X] T035 [US3] In `web/src/reader/shell.tsx`, when an article result carries an `iconHash` for a subscription that lacks it, invalidate the `['subscriptions']` query once so the library row matches the card. Do not add a polling interval

**Checkpoint**: T030 through T032 pass. Two followers see one picture. The row disappears with the feed

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Confirm the feature stays inside the contracts

- [X] T036 Run the commands in `specs/007-show-feed-icons/quickstart.md` sections 1–4: `go test ./internal/icon/ ./internal/fetch/ ./internal/controller/ ./internal/store/ ./test/api/` and `npm test` in `web/`. Fix only failures that come from this feature

- [X] T037 [P] Leave `api/v1alpha1/feed_types.go`, `internal/api/greader/`, and `internal/opml/` without an icon field. Do not add `iconHash` to those responses and do not add a Feed status field

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup. Blocks every user story
- **User Story 1 (Phase 3)**: Depends on Foundational. No dependency on US2 or US3
- **User Story 2 (Phase 4)**: Depends on US1. It tightens `Validate`, the redirect hook, and the reader fallback in files US1 created
- **User Story 3 (Phase 5)**: Depends on US1 and US2. Replay and deletion assume the row and the success path exist
- **Polish (Phase 6)**: Depends on US1, US2, and US3

### User Story Dependencies

- **User Story 1 (P1)**: First story. Delivers distinct icons for usable pictures
- **User Story 2 (P1)**: After US1. Same priority, separate phase, because it edits `internal/icon/validate.go`, `internal/fetch/client.go`, `internal/controller/feed_controller.go`, and `web/src/reader/feed-icon.tsx`
- **User Story 3 (P2)**: After US2. Edits `internal/icon/collect.go` and `internal/controller/feed_controller.go` again

### Within Each User Story

- Tests are written first and pass after the implementation tasks named in each test
- Document scan, favicon choice, and raster validation are separate files and can be written together
- `Collect` follows those three
- The reconciler follows `Collect`
- The reader follows the JSON field names in the contracts

### Parallel Opportunities

- T002 can run with T001
- T005 and T006 can run with T004 after T003
- T008 through T012 can run together
- T013, T014, T015, and T017 can run together
- T019 can run with T013 through T017
- T022 through T025 can run together
- T026 and T027 can run together
- T030 through T032 can run together
- US2 and US3 cannot run with each other or with US1's reconciler edits

---

## Parallel Example: User Story 1

```bash
# Tests together:
# T008 internal/icon/document_test.go
# T009 internal/icon/favicon_test.go
# T010 internal/icon/collect_test.go
# T011 test/api/feed_icon_test.go
# T012 web/src/reader/feed-icon.test.tsx

# Pure implementation together, after those tests are written:
# T013 internal/icon/document.go
# T014 internal/icon/favicon.go
# T015 internal/icon/validate.go
# T017 internal/metrics/metrics.go
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2
2. Complete Phase 3
3. Stop and run T008 through T012
4. A follower can tell three feeds apart by picture

US2 is also P1. Do not treat the feature as finished until Phase 4 passes: a bad or missing picture must keep the generic mark and must not fail the article check.

### Incremental Delivery

1. Setup and the `feed_icons` row
2. User Story 1 stores and shows a usable picture
3. User Story 2 rejects hostile and unreachable pictures
4. User Story 3 shares, refreshes, and deletes that one row

### Parallel Team Strategy

After Phase 2, one person can write the US1 tests while another writes `document.go`, `favicon.go`, and `validate.go`. The reconciler, the collector, and the reader stay with one person at a time. US2 starts only after US1's checkpoint. US3 starts only after US2's checkpoint.

---

## Notes

- [P] tasks use different files and do not need an unfinished task
- The icon budget is the constant `5 * time.Second`. Tests may shorten it. There is no chart setting
- `feed_id` is `{namespace}/{feed name}`. The API namespace in `test/api/harness_test.go` is `test`
- Commit after each task or logical group
- Stop at a checkpoint to check that story on its own
