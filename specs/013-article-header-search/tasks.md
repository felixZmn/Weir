---
description: "Task list for article header search"
---

# Tasks: Article Header Search

**Input**: Design documents from `/specs/013-article-header-search/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md, and constitution XIII require them. Write each story’s failing assertions before the code that makes them pass.

**Organization**: Tasks are grouped by user story. US1 and US2 are both P1 (MVP is US1; US2 adds scope indication). US3 is P2. Do not edit `web/src/reader/shell.tsx`, `web/src/reader/article-search.tsx`, or `web/e2e/article-search.spec.ts` in parallel across stories.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1–US3 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- API: `internal/api/handlers/`, `internal/store/`, `test/api/`
- Reader: `web/src/reader/`, `web/src/lib/`, `web/src/api/`
- Browser tests: `web/e2e/`
- Contracts: `specs/013-article-header-search/contracts/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Confirm the change stays on the existing list API and reader shell; no new package or migration.

- [x] T001 Read `internal/store/articles.go`, `internal/api/handlers/articles.go`, `web/src/reader/shell.tsx`, `web/src/lib/article-query.ts`, and `web/src/api/client.ts`. Confirm no new Go module, npm package, Helm value, or `db/migrations/` file is required. Note that production touchpoints are those files plus new `web/src/reader/article-search.tsx` (and its test) and `web/e2e/article-search.spec.ts`

**Checkpoint**: Feature scoped to existing API list path + reader header

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Optional `q` on `GET /v1/articles` and client query plumbing every story needs.

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [x] T002 Extend `ListArticlesOpts` in `internal/store/articles.go` with `Query string`. In `rebuildListQuery`, when `Query` is non-empty after trim, AND a case-insensitive substring predicate on `i.title` and `i.content_html` using `ILIKE`. Escape user `%` and `_` before building the pattern. Quote constraints from data-model.md: effective `q` is trimmed; empty/whitespace-only means no text filter; max length 200 is enforced in the handler (not the store); wildcards in user input are literals

- [x] T003 In `internal/api/handlers/articles.go` (`Articles.List`), read optional query param `q`. Trim it; omit the store filter when empty. If length after trim is greater than 200, return 400 with the existing error JSON shape. Pass the trimmed value into `ListArticlesOpts.Query` (depends on T002 field existing). Leave `subscriptionId` / `folderId` / `unread` / `starred` / `limit` / `cursor` behavior unchanged per `specs/013-article-header-search/contracts/openapi-articles-search.yaml`

- [x] T004 Add ephemeral-Postgres cases to `test/api/articles_test.go` (or a focused sibling under `test/api/`) covering: title match inside `folderId`; `content_html` match inside `subscriptionId`; `q` + `unread=true`; other user’s matching text never returned; literal `%` / `_` in `q` do not act as SQL wildcards; `q` longer than 200 → 400; empty match set → 200 with empty `items`; cursor with `q` stays inside the matched set. Expected to fail until T002–T003 land

- [x] T005 [P] In `web/src/api/client.ts`, add optional `q?: string` to `ArticleQuery` and append it from `articleSearch` only when non-empty after trim. Do not change other params

- [x] T006 [P] In `web/src/lib/article-query.ts`, extend `articleQueryParams` to accept an optional search string (or selection-adjacent argument) and set `query.q` when the trimmed value is non-empty. Extend `articleQueryKey` so the trimmed `q` (or `''`) is part of the key alongside feed/folder/mode. Whitespace-only must omit `q` and use `''` in the key

**Checkpoint**: `go test ./test/api/ -run Article -count=1` covers `q`; the web client can request and cache-key a search string. UI not wired yet

---

## Phase 3: User Story 1 — Find Articles in the Current Scope (Priority: P1) 🎯 MVP

**Goal**: Centered header search live-filters the article list within the current folder, feed, or All/Unread/Starred scope across the full scope (not only scrolled pages). Clearing restores the unfiltered list. The open article stays open if excluded from matches.

**Independent Test**: Select a folder with distinct article titles, type a matching term, confirm only in-scope matches (including not-yet-scrolled items), clear the field, confirm the full folder list returns; with an article open, a query that excludes it leaves the reading pane on that article.

### Tests for User Story 1

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T007 [P] [US1] Create `web/src/lib/article-query.test.ts` asserting `articleQueryParams` / `articleQueryKey` include trimmed `q`, omit whitespace-only `q`, and change the key when `q` changes. Expected to fail or be incomplete until T006 is solid; keep aligned with T006

- [x] T008 [P] [US1] Create `web/src/reader/article-search.test.tsx` that renders the search field (with a stub `onQueryChange`), types a value, and asserts the debounced callback (~250ms) fires with the trimmed string and that clearing restores empty. Stub timers as needed. Expected to fail before T010

- [x] T009 [P] [US1] Create `web/e2e/article-search.spec.ts` with US1 browser checks: centered search in `.shell-header`; seed a folder with at least 20 articles; type a unique title token and assert matching results appear within 2 seconds after typing pauses (SC-001); list shows only matches from that folder; clear field (delete all characters) restores folder list; open an article then search a term that excludes it and expect the reading pane / `article=` to remain; add smoke cases that search within a selected feed and within a smart view (Unread or Starred) returns only in-scope matches. Seed data the same way as existing reader e2e helpers. Expected to fail before T010–T012

### Implementation for User Story 1

- [x] T010 [US1] Create `web/src/reader/article-search.tsx` with a text input, controlled raw value, ~250ms debounce before calling `onQueryChange(effectiveQ)`, and `aria-label` for article search (accessible name must not rely on placeholder alone per `contracts/ui.md`). Do not put `q` in the URL. Leave placeholder / `/` / Escape for later stories if stubs help, but US1 must live-filter

- [x] T011 [US1] Add centered search styles in `web/src/reader/shell.css` for a field absolutely centered in `.shell-header` (`position: relative` already set). Keep height inside the 48px bar; ensure library button, “Weir”, and account menu remain usable at wide/medium/narrow; use existing focus-visible terracotta outline pattern

- [x] T012 [US1] In `web/src/reader/shell.tsx`, hold search string state (not URL). Mount `ArticleSearch` in `.shell-header`. Pass the debounced effective query into `ArticleList` (or through props/`articleQueryParams`) so `useInfiniteQuery` refetches with `q`. Changing the query MUST NOT clear `selection.article` / `?article=`. Wire empty/whitespace to omit `q` so the unfiltered scoped list returns

**Checkpoint**: US1 works on its own with server-backed scoped live search and keep-open article behavior

---

## Phase 4: User Story 2 — See What Scope Will Be Searched (Priority: P1)

**Goal**: Empty-field muted placeholder names the current folder, feed, or library view; placeholder updates on selection change; an active query re-runs against the new scope.

**Independent Test**: Switch folders/feeds/smart views and confirm placeholder names each; enter a query under one folder, switch folders, confirm placeholder and results follow the new folder with the same query string.

### Tests for User Story 2

- [x] T013 [P] [US2] Extend `web/src/reader/article-search.test.tsx` so the empty field’s `placeholder` includes the provided scope label (folder name, feed label, or All/Unread/Starred) and updates when the label prop changes. Expect muted styling class or equivalent. Expected to fail before T015

- [x] T014 [P] [US2] Extend `web/e2e/article-search.spec.ts`: with empty search, select folder “News” (or seeded name) and expect placeholder to include that name; select a feed and a smart view likewise; with a non-empty query, change folder and expect the same typed value to remain while the list reflects the new folder’s matches. Expected to fail before T015–T016

### Implementation for User Story 2

- [x] T015 [US2] In `web/src/reader/article-search.tsx` (and `shell.css` as needed), set placeholder from the shell’s existing `sourceName` (or equivalent label) so empty-field text indicates the scope, e.g. includes the folder/feed/view name. Use muted placeholder color `#7a7268`. Truncate long names gracefully so the centered layout stays intact

- [x] T016 [US2] In `web/src/reader/shell.tsx`, pass the current `sourceName` into `ArticleSearch`. Confirm selection changes keep the React search state and that `articleQueryKey` + params re-query the new scope with the same effective `q` (FR-010). No URL `q` parameter

**Checkpoint**: US1 + US2: users can see and trust the search scope before and while typing

---

## Phase 5: User Story 3 — Jump to Search with "/" (Priority: P2)

**Goal**: `/` focuses the header search without inserting `/`; ignored while typing in other editables; Escape blurs without clearing the query, selection, or open article.

**Independent Test**: Press `/` outside inputs → search focused, no leading `/`; press `/` inside another input → character typed there; Escape in search → blur, query and filter remain.

### Tests for User Story 3

- [x] T017 [P] [US3] Extend `web/src/reader/article-search.test.tsx` (and/or a shell-level test): simulate `/` when focus is on `document.body` → search input focused and value unchanged (no inserted `/`); simulate `/` when focus is in a secondary `<input>` → that input receives `/` and search is not focused; with search focused and non-empty value, Escape blurs and leaves the value intact. Expected to fail before T019

- [x] T018 [P] [US3] Extend `web/e2e/article-search.spec.ts` with the keyboard cases from `contracts/ui.md` (`/`, editable suppression, Escape blur-only). Assert that after pressing `/` outside editables, the search field is focused and ready for typing within 1 second (SC-003). Expected to fail before T019

### Implementation for User Story 3

- [x] T019 [US3] In `web/src/reader/article-search.tsx` (listener may live here or in `shell.tsx`), on document `keydown` for `/` when the event target is not an `input`, `textarea`, `select`, or `contentEditable`, `preventDefault` and focus the search field without inserting `/`. On Escape while the search field is focused, blur it without clearing the value, without changing selection, and without clearing `?article=`

**Checkpoint**: All three stories independently satisfy their acceptance scenarios

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Layout polish and quickstart validation across stories

- [x] T020 [P] Verify narrow/medium/wide header layout in `web/e2e/article-search.spec.ts` (or extend `web/e2e/layouts.spec.ts`): search remains centered and reachable; no horizontal page overflow; library and account controls still usable

- [x] T021 Confirm empty-match and loading list affordances still behave with active `q` (reuse existing list empty/loading UI in `web/src/reader/article-list.tsx`; adjust copy only if the empty state would otherwise look like a bare library with no feeds)

- [x] T022 Run the validation path in `specs/013-article-header-search/quickstart.md` (API tests, `cd web && npm test`, Playwright / `make web-e2e` as applicable) and fix any regressions in the files touched above

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup — BLOCKS all user stories
- **US1 (Phase 3)**: Depends on Foundational — MVP
- **US2 (Phase 4)**: Depends on Foundational; practically follows US1 because it extends `article-search` / shell wiring
- **US3 (Phase 5)**: Depends on Foundational; needs the search field from US1
- **Polish (Phase 6)**: After desired stories are complete

### User Story Dependencies

- **US1 (P1)**: After Phase 2 only (API + client plumbing)
- **US2 (P1)**: After US1 field exists (same component files)
- **US3 (P2)**: After US1 field exists; independent of placeholder copy in US2

### Parallel Opportunities

- T003 depends on T002 (`ListArticlesOpts.Query`); draft them together if useful, but merge T003 after the store field exists. T004 waits on both
- T005 and T006 are [P] with each other after API shape is known
- Within a story, test tasks marked [P] can be authored together before implementation
- Do not parallel-edit `shell.tsx` / `article-search.tsx` / `article-search.spec.ts` across US1–US3

### Parallel Example: User Story 1

```bash
# Author failing tests together:
Task: "article-query.test.ts for q key/params"
Task: "article-search.test.tsx debounce/clear"
Task: "e2e/article-search.spec.ts US1 flows"

# Then implement field + styles + shell wiring sequentially (shared files):
Task: "article-search.tsx"
Task: "shell.css centered field"
Task: "shell.tsx state + ArticleList q"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Phase 1 Setup
2. Phase 2 Foundational (`q` API + client)
3. Phase 3 US1 (centered live search)
4. **STOP and VALIDATE** with US1 independent test / quickstart API + e2e subset

### Incremental Delivery

1. Setup + Foundational → `q` works in API tests
2. US1 → demo scoped live search
3. US2 → placeholder trust
4. US3 → `/` and Escape
5. Polish → quickstart green

### Parallel Team Strategy

1. Complete Setup + Foundational together (Go owner + web owner can split T002–T004 vs T005–T006)
2. After Foundational: one developer drives US1→US2→US3 sequentially on the shared reader files; API owner supports failing `test/api` cases only

---

## Notes

- [P] = different files, no unfinished dependency
- Do not add an external search engine, migration, or URL `q` param unless a later spec amends this
- Commit after each task or logical group
- Stop at checkpoints to validate stories independently
