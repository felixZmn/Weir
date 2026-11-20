---
description: "Task list for editing folders and feeds and for OPML import and export"
---

# Tasks: Edit Library and OPML

**Input**: Design documents from `/specs/005-edit-library-opml/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md, and constitution XIII require parser tests, API cases on ephemeral Postgres and the fake Feed client, Vitest for the reader label, and Playwright against the built page. Author each story's tests before its implementation. A test is expected to pass only after the implementation tasks named in its description exist. A failing test before that point is the expected red state, not a defect in the test.

**Organization**: Tasks are grouped by user story so each story can be implemented and checked on its own.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1–US4 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- API: `internal/api/handlers/`, `internal/api/httpserver/server.go`, `internal/store/`, `internal/opml/`
- Reader: `web/src/reader/`, `web/src/api/client.ts`, `web/src/lib/feed-label.ts`
- Tests: `test/api/`, `internal/opml/*_test.go`, `web/src/lib/feed-label.test.ts`, `web/e2e/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Give OPML a package home. No new module, npm dependency, Helm value, or SQL migration. `title` and `website` already exist in `charts/weir/migrations/000004_subscription_title_website.up.sql`.

- [X] T001 Add `internal/opml/doc.go` with package `opml`. The comment states that this package parses and renders a subscription list with `encoding/xml` only, does not fetch any address, and follows `specs/005-edit-library-opml/contracts/opml.md`. Do not add a third-party XML library

**Checkpoint**: `go test ./internal/opml/...` compiles. No file was added under `charts/weir/migrations/`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: One test helper for Feed CR assertions. Auth, Postgres, the reader shell, and the existing folder and subscription routes are already in place.

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [X] T002 Add `feedPresent(t *testing.T, h *harness, name string) bool` in `test/api/harness_test.go`. It calls `h.Bridge.Client.Get` for a Feed named `name` in namespace `test`. `true` means the object exists and is not deleting. US2 and US4 use this instead of a cluster. Do not start envtest

**Checkpoint**: `go test ./test/api/ -count=0` still lists the existing tests. `feedPresent` is available to new tests

---

## Phase 3: User Story 1 — Edit a Folder (Priority: P1) 🎯 MVP

**Goal**: A signed-in person renames a folder. The feeds stay in it. A blank, too-long, or duplicate name is rejected and the stored name stays

**Independent Test**: Create `News`, put a feed in it, rename it to `World`, and confirm the feed's folder is unchanged. Blank, 201 code points, and a name already used leave `News` in place. Another person patching that folder gets 404

### Tests for User Story 1

- [X] T003 [P] [US1] Add `test/api/folder_rename_test.go`. Against the harness, create folder `News` and a subscription in it, then `PATCH /v1/folders/{id}` with `{"name":"World"}`. Expect 200 and a later list to show `World`. The subscription's `folderId` is unchanged. `{"name":"  "}` returns 400 `name required` and the stored name is unchanged. A name of 201 `a` characters returns 400 `name is too long` and the stored name is unchanged. A second folder already named `World` makes the rename return 400 `name already used` and `News` stays `News`. `News` and `news` may both exist. Saving the current name returns 200 and the same name. Insert a 201-character name with `h.Pool` and patch that same name: 200 and the long name stays. Patching that long name to a different 201-character name returns 400 `name is too long`. 200 `é` characters is 200 code points and is allowed (do not use byte length). Another subject patching the id gets 404 `not found` and the owner's name is unchanged. Expected to pass after T005 and T006

- [X] T004 [P] [US1] Add `web/e2e/folder-edit.spec.ts` using `signInThroughIssuer` from `web/e2e/session-setup.ts`. Create a folder, open Folder actions, and expect a menuitem `Edit` and no menuitem `Rename`. Save a new name and expect the toast `Folder updated` and the new name in navigation. Escape from Edit folder sends no rename: reopen and the previous name is still in the field. A duplicate name shows `name already used` and the dialog stays open. At 320×700, open Edit folder and assert `document.documentElement.scrollWidth <= document.documentElement.clientWidth`, then press Escape. Expected to pass after T007 and T008

### Implementation for User Story 1

- [X] T005 [US1] In `internal/store/folders.go` `RenameFolder`, trim the name with `strings.TrimSpace`. An empty result returns an error whose text is `name required`. On Postgres unique violation `23505`, return an error whose text is `name already used`. Do not change `CreateFolder`'s error text. `web/e2e/sources.spec.ts` still expects the create-duplicate message to match `/duplicate|unique|exists/i`

- [X] T006 [US1] In `internal/api/handlers/folders.go` `Patch`, load the caller's folder first. Trim the submitted name. Empty after trim is 400 `name required`. Longer than 200 Unicode code points (`utf8.RuneCountInString`, not `len`) is 400 `name is too long`, except when the trimmed value equals the stored name, which calls `RenameFolder` and returns 200. `name already used` and `name required` from the store are 400. A missing row is 404 `not found`. Any other store error is 500 `internal error`. Do not return a Postgres error string

- [X] T007 [P] [US1] In `web/src/reader/folder-feed-dialogs.tsx`, change `RenameFolderDialog` so the modal title is `Edit folder` and the save button is `Save`. Toast `Folder updated`. Cancel and the modal `onClose` send no request. On 400 or 404, keep the modal open, keep the typed name, and show the JSON `error` string on the name field. A 200 that returns the same name still closes and toasts

- [X] T008 [US1] After T007, in `web/src/reader/nav.tsx`, the folder menu items are `Add feed`, `Edit`, `Delete`, in that order. There is no `Rename` item. Wire `Edit` to the dialog from T007

**Checkpoint**: T003 and T004 pass. `web/e2e/sources.spec.ts` still passes. A folder rename does not move feeds

---

## Phase 4: User Story 2 — Edit a Feed (Priority: P1)

**Goal**: A signed-in person changes a feed's display name, address, site address, and folder in one save. Move still sends only a folder. A bad field changes nothing. A new address updates only this person's subscription and the shared Feed lifecycle

**Independent Test**: Set a title and site address, clear them, move with only `folderId`, reject a duplicate address with the row unchanged, and change to a new address while another person still follows the old one. This person's old articles disappear. The other person's row and articles stay

### Tests for User Story 2

- [X] T009 [P] [US2] Add `test/api/subscription_edit_test.go`. Preserve `test/api/folders_test.go` `TestFoldersCRUDAndAssign`, which patches `{"folderId":"<uuid>"}` only. Cover all of the following on `PATCH /v1/subscriptions/{id}`:
  - `{"folderId":"<uuid>"}` changes only the folder. `title`, `website`, `url`, and `feedName` stay
  - `{"folderId":null}` unfiles the feed. An omitted `folderId` does not
  - `{"title":"Example","website":"https://example.com/"}` returns 200 and a later GET shows both. `{"title":"","website":""}` and `{"title":null,"website":null}` clear them so GET omits `title` and `website`
  - A title of 201 `a` characters is 400 `title is too long` and no column changes. Two feeds may share a title
  - `{"website":"not-a-url"}` is 400 `invalid website` and no column changes. `{"url":"not-a-url"}` is 400 `invalid url` and no column changes. `feedPresent` is unchanged by either failure
  - `{"url":"https://example.com/feed.xml/"}` when the row is already `https://example.com/feed.xml` returns 200, keeps `feedName` and `normalizedUrl`, and stores the submitted spelling in `url`. Insert an `items` row with `feed_id` equal to that `feedName` and expect `GET /v1/articles?subscriptionId=` to still return it
  - A second subscription of the same user already has the normalized URL: 409 `already followed`, and the edited row's title, website, folder, url, and `feedName` are unchanged
  - `{"url":"https://example.com/other.xml"}` while another subject still follows the old URL: 200, this row's `feedName` changes, this subject's article list no longer includes the old `feed_id`, the other subject's GET still shows the old url and `feedName`, and `feedPresent` is true for both names. After the other subject is also off that normalized URL, `feedPresent` for the old name is false
  - When this subject is the only follower, the same address change leaves `feedPresent` true for the new name and false for the old name
  - A missing id and another subject's id are 404 `not found`
  - Follow `test/api/greader_flow_test.go` ClientLogin, then `GET /reader/api/0/subscription/list`. After a title, website, and folder patch, that list shows the title, the website as `htmlUrl`, and the folder label. Do not add an OPML route under `/reader`
  Expected to pass after T011 and T013

- [X] T010 [P] [US2] Add `web/e2e/feed-edit.spec.ts`. The feed menu items are `Edit`, `Move`, `Unsubscribe`, in that order. `Move` still toasts `Feed moved`. Edit feed opens with the stored address, an empty name when no title is stored, and Unfiled when there is no folder. The name field's hint says to leave it empty to use the address. Save a name and a site address `https://example.com/` and expect toast `Feed updated`. Reopen Edit and those values are present. Clear the name, save, and the navigation label is the address label again. Cancel sends no PATCH. An invalid address shows `invalid url` in the dialog and the feed label is unchanged. Change the address to `https://example.net/weir-e2e.xml` and expect the selection to stay on that feed. At 320×700 the dialog does not make `scrollWidth` exceed `clientWidth`, and Escape closes it. The toast does not contain `fetch`. Expected to pass after T014 and T015

### Implementation for User Story 2

- [X] T011 [P] [US2] Add one transactional update in `internal/store/subscriptions.go` using `s.pool.Begin`. It updates only the columns the caller marks as set. Empty or nil title stores NULL. Empty or nil website stores NULL. `folder_id` NULL means unfiled. A new normalized URL that another row of this user already has returns an error whose text is `already followed` and rolls back. A successful commit returns the row. Do not call `EnsureFeed` from the store

- [X] T012 [P] [US2] In `web/src/api/client.ts`, add `patchSubscription(id, body)` for `PATCH /v1/subscriptions/{id}`. The Edit caller sends `title`, `url`, `website`, and `folderId` together. `moveSubscription` keeps sending only `folderId`. Do not change `moveSubscription` to send the other fields

- [X] T013 [US2] Extend `Patch` in `internal/api/handlers/subscriptions.go`. Decode with presence tracking, not `*string`: `encoding/json` cannot tell an omitted field from JSON `null`. Omitted `title`, `url`, `website`, and `folderId` stay as stored. Present `title` or `website` of `""` or `null` clears that column. Present `folderId` of `null` or `""` unfiles. A present `folderId` uuid must be this user's folder or the response is 404 `not found`. A malformed folder id is 400 `invalid folderId`. A present title longer than 200 Unicode code points is 400 `title is too long`. A present non-empty website that `urlhash.Normalize` rejects is 400 `invalid website`. A present url that `urlhash.Normalize` rejects is 400 `invalid url`. Any of those rejections writes no column and does not call `EnsureFeed`. When the normalized URL differs from this row, call `EnsureFeed` before the store commit. A nil bridge is 503 `feed control plane unavailable` and writes nothing. An `EnsureFeed` error is 500 `feed ensure failed` and writes nothing. If the store update then fails, `DeleteFeed` the new name only when `CountSubscriptionsByNormalizedURL` and `feedbridge.CountCRSubscriptions` are both zero. `already followed` is 409. A missing row is 404 `not found`. When the update commits and the normalized URL changed, `DeleteFeed` the previous name only when both of those counts are zero. The same normalized URL does not call `EnsureFeed` or `DeleteFeed`. Do not delete `items` or `article_states`

- [X] T014 [US2] Add `EditFeedDialog` in `web/src/reader/folder-feed-dialogs.tsx`. Modal title `Edit feed`. Fields: Name (stored `title` or empty, hint `Leave empty to use the address`), Feed address (stored `url`), Site address (stored `website` or empty), Folder (the feed's folder or `Unfiled`). Save calls `patchSubscription` with all four. Empty name and empty site address are `""`. Unfiled is `folderId: null`. Cancel and `onClose` send nothing. On 400, 404, or 409, stay open and show the `error` string. On 200, close and toast `Feed updated`. The toast does not say the feed was fetched

- [X] T015 [US2] In `web/src/reader/nav.tsx` and both `LibraryNav` call sites in `web/src/reader/shell.tsx`, add Edit as the first feed-menu item, ahead of Move and Unsubscribe. On a 200 whose `feedName` differs from the value the dialog opened with, replace the selection with that same subscription id and `article: null`. When `feedName` is unchanged, do not clear `article`. Do not call `onSelectFeed` for every save: `onSelectFeed` always clears the article. Refresh folder, subscription, and article queries

**Checkpoint**: T009 and T010 pass. A folder-only patch still moves a feed. A failed address edit leaves the row and the Feed list unchanged

---

## Phase 5: User Story 3 — Export an OPML Subscription List (Priority: P2)

**Goal**: A signed-in person downloads one OPML 2.0 file of their whole library, including empty folders, with the label the reader shows

**Independent Test**: Export a library with an empty folder, a filed feed that has a title and a site address, and an unfiled feed. The file matches `contracts/opml.md`. Another person's feeds are absent. An empty library is still valid OPML

### Tests for User Story 3

- [X] T016 [P] [US3] Add `web/src/lib/feed-label.test.ts` for `feedLabel` in `web/src/lib/feed-label.ts`. A stored title wins. A blank title becomes the lowercase host. Two feeds on `example.com` with paths `/a/x` and `/b` become `example.com/a` and `example.com/b`, and a titled feed on that host still counts as sharing it. One feed on that host stays `example.com`. `https://Example.com:443/feed` uses host `example.com`. An unparseable value is returned unchanged

- [X] T017 [P] [US3] Add `internal/opml/render_test.go`. The same label table as T016, implemented for the exporter, plus a render assertion: root `opml` `version="2.0"`, `head/title` `Weir subscriptions`, folder `A & B` escaped, a feed nested in its folder with `text` and `title` equal, `type="rss"`, `xmlUrl` the stored url, and `htmlUrl` only when website is set. Unfiled feeds follow folder outlines. Folder names and feed labels sort in Unicode code point order (`sort.Strings`, which compares UTF-8 bytes), not browser `localeCompare`. An empty library renders an empty `body`. The document contains no article title

- [X] T018 [P] [US3] Add `test/api/opml_export_test.go`. `GET /v1/opml` without a token is 401. With a token, status 200, `Content-Type` includes `text/x-opml`, and `Content-Disposition` is `attachment; filename="weir-subscriptions.opml"`. Seed one empty folder, one filed feed with title and website, and one unfiled feed with no title. The body matches T017. A second subject's feed is absent. An empty library is 200 with an empty `body`. Insert 500 subscription rows for one user through the database, not through 500 subscribe requests, then `GET /v1/opml`. The response finishes in under 10 seconds and the body contains 500 `xmlUrl` values. Expected to pass after T020 and T021

- [X] T019 [P] [US3] Add `web/e2e/opml-export.spec.ts`. Open Account and expect `Export OPML`. The download is named `weir-subscriptions.opml` and starts with `<opml version="2.0">`. Toast `Subscriptions exported` does not contain `fetch`. Expected to pass after T022

### Implementation for User Story 3

- [X] T020 [US3] Implement the reader label and the OPML 2.0 writer in `internal/opml/render.go`. Label rules are T016, using the stored `url` rather than `normalized_url`, and `subscriptionDisplayTitle` in `internal/api/greader/origin.go` is not the export label. Escape with `encoding/xml`. Attribute order on a feed outline is `text`, `title`, `type`, `xmlUrl`, `htmlUrl`. A folder outline has `text` and `title` only. Do not write articles, read marks, or stars

- [X] T021 [US3] Add `Export` on a handler in `internal/api/handlers/opml.go` and register `GET /v1/opml` inside the authenticated group in `internal/api/httpserver/server.go`, wrapped with `Metrics`. Read only the caller's folders and subscriptions. Write `text/x-opml; charset=utf-8` and `Content-Disposition: attachment; filename="weir-subscriptions.opml"`. Do not call `EnsureFeed`

- [X] T022 [US3] In `web/src/api/client.ts`, add `exportOpml()` that GETs `/v1/opml` with the bearer token and returns the blob. In `web/src/reader/account-menu.tsx`, insert `Export OPML` after the username divider and before `Sign out`, with another divider before `Sign out`. Save the blob as `weir-subscriptions.opml` and toast `Subscriptions exported`. Leave a single slot so T029 can place `Import OPML` directly above `Export OPML`

**Checkpoint**: T016, T017, T018, and T019 pass. Export does not include another person's rows and does not fetch

---

## Phase 6: User Story 4 — Import an OPML Subscription List (Priority: P2)

**Goal**: A signed-in person previews an OPML file, then confirms. Confirm adds the plan. It does not rewrite a subscription they already follow, and cancel writes nothing

**Independent Test**: Preview a file with a new feed, an address already followed, a nested `News` / `World` feed, a repeated address, and one non-http outline. Counts match and the library is unchanged until confirm. Confirm adds only the new feed and folders. A second confirm of a plan that now overlaps the library adds nothing

### Tests for User Story 4

- [X] T023 [P] [US4] Add `internal/opml/parse_test.go`. Build XML in the test, not as a committed blob. Assert:
  - `News` containing `World` containing a feed yields folder `News / World` and does not also yield `News`. A feed directly in `News` yields folder `News`
  - An empty named outline with no children is an empty folder. A file of only those folders is valid. A file with no feeds and no folders returns `file contains no feeds and no folders`
  - A blank folder segment is dropped and its children stay on the parent path
  - A feed's display name is trimmed `title`, otherwise trimmed `text`, otherwise no title. `htmlUrl` maps to website
  - A non-http `xmlUrl` is skipped. A non-empty `htmlUrl` that is not http(s) omits the site address and the feed is still returned. A display name or joined folder name over 200 Unicode code points is skipped
  - The second outline with the same normalized URL is skipped. The first is kept
  - Child outlines under a feed are skipped and are not folders. A child `xmlUrl` still counts toward the 2,000 cap
  - `category="News"` on a top-level feed files it in `News`. The same attribute on a feed already inside a folder outline is ignored. `category` is not split on commas
  - Version `1.0`, `2.0`, and a missing version all parse. A root that is not `opml` returns `file is not an OPML subscription list`
  - The 2,001st outline with a non-empty `xmlUrl` returns `file has more than 2000 feeds` and no plan
  - An outline deeper than 32 is skipped, still scanned for that cap, and is not a folder or a feed
  - `&amp;` in a name round-trips to `&`

- [X] T024 [P] [US4] Add `test/api/opml_import_test.go`. `POST /v1/opml/preview` and `POST /v1/opml/import`:
  - No token is 401. Preview of the T023 nested file returns `feedsToAdd`, `feedsAlreadyFollowed`, `foldersToCreate`, and `outlinesSkipped`, and the plan folder for the nested feed is `News / World`. Folder and subscription counts are unchanged and `feedPresent` gains nothing
  - A feed this user already follows is counted in `feedsAlreadyFollowed` and is absent from `plan.feeds`. Its stored title and folder stay
  - A body of 1,048,577 bytes is 400 `file is larger than 1 MB`. A non-opml body is 400 `file is not an OPML subscription list`. 2,001 `xmlUrl` outlines is 400 `file has more than 2000 feeds`. No feeds and no folders is 400 `file contains no feeds and no folders`
  - `POST /v1/opml/import` of that plan returns 200 with `feedsAdded` and `foldersCreated`. A second user's rows are unchanged. The new row has the plan title, website, and folder. An existing folder name is reused, not duplicated. Re-posting the same plan after the feeds exist is 409 `import did not complete` and does not add the plan's other feeds
  - A plan with two feeds that normalize to one URL is 400 and writes nothing. A title over 200 code points in the plan is 400 `title is too long` and writes nothing
  - A JSON body larger than 2,097,152 bytes is 400 `import is too large`
  - After a successful import, the sync subscription list from T009 shows the new feed. There is still no OPML route under `/reader`
  - A feed whose `htmlUrl` is not http(s) is in `plan.feeds` and has no website
  - Export user A's library with `GET /v1/opml`, then preview and import that document as user B, who has an empty library. B's folder names, feed addresses, display names, and site addresses match the file. B has no `article_states` rows
  - A plan of 100 new feeds returns 200 with `feedsAdded` 100 in under 2 minutes
  - A plan that includes one address this user already follows and one new address returns 409 `import did not complete`, adds neither feed, and `feedPresent` is false for the new address
  Expected to pass after T026 and T027

- [X] T025 [P] [US4] Add `web/e2e/opml-import.spec.ts`. Account menu order is the username, a divider, `Import OPML`, `Export OPML`, a divider, `Sign out`. Choose a small `.opml` file and expect the four counts. Escape and expect the folder not to exist. Confirm a second time and expect toast `Imported N feeds` with that N, and no `fetch` in the toast. A file of `not xml` shows `file is not an OPML subscription list`. At 320×700 the summary does not widen the page, and Escape closes it. Expected to pass after T029

### Implementation for User Story 4

- [X] T026 [US4] Implement the iterative `encoding/xml` walk in `internal/opml/parse.go`. Do not set a `CharsetReader` and do not resolve external entities. Ignore `version`. Depth starts at 1. Past depth 32, count the outline as skipped and do not make it a folder or a feed, while still counting a non-empty `xmlUrl` toward 2,000. Return the candidate feeds and the folder names they use, plus empty-folder names, plus the skip count. Structural failures use the exact strings in T023. Do not touch the database and do not call `EnsureFeed`

- [X] T027 [US4] Add `Preview` and `Import` in `internal/api/handlers/opml.go` and register `POST /v1/opml/preview` and `POST /v1/opml/import` in the authenticated group in `internal/api/httpserver/server.go`. Preview reads at most 1,048,576 bytes via `http.MaxBytesReader` and, when present, `Content-Length`. Over that size is 400 `file is larger than 1 MB`. Judge the bytes as OPML regardless of `Content-Type`. Split the parser's feeds into `plan.feeds` (not already followed) and `feedsAlreadyFollowed` using `urlhash.Normalize` against this user's subscriptions only. `plan.folders` lists only names this user does not already have, matched exactly after trim, so `News` and `news` differ. `foldersToCreate` is `len(plan.folders)`. Preview writes nothing and does not call `EnsureFeed`. Import reads at most 2,097,152 bytes or returns 400 `import is too large`. Call `EnsureFeed` for every plan address before any write. If any call fails, write nothing, return 500 `feed ensure failed`, and `DeleteFeed` a Feed this attempt created when `CountSubscriptionsByNormalizedURL` and `feedbridge.CountCRSubscriptions` are both zero. Then, in one transaction, reuse or insert each distinct non-empty folder name from `plan.folders` and from `feeds[].folder`, then insert each feed. A normalized URL this user already has rolls back with 409 `import did not complete`. If the transaction rolls back, apply that same delete. Two plan feeds with one normalized URL, a title or folder name over 200 code points, or a bad url or website is 400 with `invalid url`, `title is too long`, `name is too long`, or `invalid website`, and writes nothing and does not call `EnsureFeed`. An empty plan returns 200 with `feedsAdded` 0 and `foldersCreated` 0 and does not call `EnsureFeed`. A committed import does not leave a new address without a Feed. Do not delete `article_states` and do not fetch

- [X] T028 [P] [US4] In `web/src/api/client.ts`, add `previewOpml(file: Blob)` posting the raw bytes to `/v1/opml/preview` with `Content-Type: application/xml`, and `importOpml(plan)` posting the JSON plan to `/v1/opml/import`. A file whose `size` is greater than 1,048,576 throws `file is larger than 1 MB` and does not call preview

- [X] T029 [US4] Add `web/src/reader/opml-dialogs.tsx` and wire it from `web/src/reader/account-menu.tsx`. Final menu order is the username, a divider, `Import OPML`, `Export OPML`, a divider, `Sign out`. If T022 has not landed, add `Export OPML` in that same order. `Import OPML` opens a file input that accepts `.opml` and `.xml`. Show a 400 `error` string and do not offer a writing confirm. On 200, a Mantine modal states feeds to add, feeds already in the library, folders to create, and outlines to skip, using `feedsToAdd`, `feedsAlreadyFollowed`, `foldersToCreate`, and `outlinesSkipped`. Cancel, Escape, and dismiss do not call import. Confirm posts that same `plan` once and ignores further clicks until the request settles. On 200, close and toast `Imported N feeds` with `feedsAdded`. On 400, 409, or 500, show the `error` string and invalidate folder and subscription queries. Do not render names as HTML

**Checkpoint**: T023, T024, and T025 pass. Cancel leaves counts unchanged. A conflicting confirm leaves the library as it was before that confirm

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Run the quickstart and confirm earlier reader flows still pass

- [X] T030 Run `go test ./internal/opml/... ./test/api/...` from the repository root and confirm the cases in `specs/005-edit-library-opml/quickstart.md` scenarios A through E

- [X] T031 [P] Run `make web-e2e` and confirm `web/e2e/folder-edit.spec.ts`, `web/e2e/feed-edit.spec.ts`, `web/e2e/opml-export.spec.ts`, `web/e2e/opml-import.spec.ts`, and the existing `web/e2e/sources.spec.ts` pass. Scenario F in `specs/005-edit-library-opml/quickstart.md` is the 320px keyboard check already covered by those new specs

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup. Blocks every user story
- **User Stories (Phase 3+)**: Depend on Foundational. US1 and US2 touch different handler files and can proceed in parallel. US3 then US4 share `internal/api/handlers/opml.go`, `internal/api/httpserver/server.go`, and `web/src/reader/account-menu.tsx`, so those three files are edited by US3 first and extended by US4
- **Polish (Phase 7)**: Depends on the stories you include

### User Story Dependencies

- **User Story 1 (P1)**: After Foundational. No dependency on US2, US3, or US4
- **User Story 2 (P1)**: After Foundational. No dependency on US1. Does not require OPML
- **User Story 3 (P2)**: After Foundational. Export does not require edit dialogs. `internal/opml/render.go` is separate from the parser
- **User Story 4 (P2)**: After Foundational for the parser and the API tests. T027 and T029 extend files T021 and T022 create, so land those US3 edits first when both stories are in the same tree

### Within Each User Story

- Tests are written first and pass only after the implementation tasks named in the test
- Store rules before the handler that returns them
- Handler before the reader that calls it
- The reader label tests (T016) and the Go render tests (T017) lock one table so the file matches the navigation

### Parallel Opportunities

- T003 and T004 together
- T007 after T005 and T006, then T008
- T009 and T010 together
- T011 and T012 together
- T016, T017, T018, and T019 together
- T023, T024, and T025 together
- T026 and T028 together, then T027, then T029
- US1 and US2 together once Foundational is done, as long as they do not edit the same file

---

## Parallel Example: User Story 2

```bash
# Tests together:
Task: "Add test/api/subscription_edit_test.go"
Task: "Add web/e2e/feed-edit.spec.ts"

# Store and browser client together, different files:
Task: "Transactional update in internal/store/subscriptions.go"
Task: "patchSubscription in web/src/api/client.ts"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2
2. Complete Phase 3 (folder edit)
3. Stop and run `go test ./test/api/ -run FolderRename` and `web/e2e/folder-edit.spec.ts`

### Incremental Delivery

1. Setup and Foundational
2. User Story 1: rename a folder without unfiling its feeds
3. User Story 2: edit a feed, including an address change that leaves other people alone
4. User Story 3: download OPML
5. User Story 4: preview, cancel, and confirm an import
6. Polish: `go test ./internal/opml/... ./test/api/...` and `make web-e2e`

### Parallel Team Strategy

1. Finish Setup and Foundational together
2. One person takes User Story 1, another takes User Story 2
3. After those land, one person takes export (User Story 3), then import (User Story 4) extends the same HTTP file and account menu

---

## Notes

- [P] tasks use different files and do not wait on each other
- Setup, Foundational, and Polish have no story label
- Quote the 200-code-point, 1,048,576-byte, 2,097,152-byte, and 2,000-feed limits as written. Do not substitute `len` or a decimal megabyte
- Do not add a migration, a sync-API OPML method, or a fetch of any address in an edit or import
- Commit after each task or logical group
- Stop at any checkpoint and validate that story by itself
