---
description: "Task list for the responsive RSS reader"
---

# Tasks: Responsive RSS Reader

**Input**: Design documents from `/specs/004-responsive-rss-reader/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md Automated checks, and constitution XIII require the article-limit integration cases, Vitest for the presentation rules, and Playwright against the built Go API binary. Author each story's tests before its implementation. A test is expected to pass only after the implementation tasks named in its description exist. A failing test before that point is the expected red state, not a defect in the test.

**Organization**: Tasks are grouped by user story so each story can be implemented and checked on its own.

**Refinements**: Phase 9 is the reading layout after the first implementation. Where an earlier task describes a loaded-count line, a list filter, a compact view, an article overflow menu, Add feed on a feed menu, an email as the account label, or a white header, Phase 9 is the product. T056 is still open.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1–US5 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- Page: `web/`
- API: `internal/api/`, `internal/store/`, `cmd/api/`, `charts/weir/`, `hack/ko-build.sh`
- Tests: `test/api/`, `web/src/**/*.test.ts(x)`, `web/e2e/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create the page project, the committed fallback, and the gitignored Vite output

- [x] T001 Create the Vite React + TypeScript app at `web/` (`web/package.json`, `web/index.html`, `web/vite.config.ts`, `web/tsconfig.json`, `web/src/main.tsx`) on Node 22. Set `engines.node` to `22`. In `web/vite.config.ts` set `build.outDir` to `../internal/api/webui/dist`, `build.emptyOutDir` to `true`, and `build.assetsDir` to `assets`. Put an empty `<meta name="csp-nonce" content="">` in `web/index.html` for T010 to fill
- [x] T002 Add runtime dependencies to `web/package.json` and commit `web/package-lock.json`. `react` and `react-dom` are the same version, 19.2.0 or later. `@mantine/core`, `@mantine/hooks`, and `@mantine/notifications` share one 9.x version. Also add `@phosphor-icons/react`, `@tanstack/react-query`, `react-oidc-context`, `oidc-client-ts`, `react-router`, and `dompurify`. DevDependencies: `vitest`, `@testing-library/react`, `jsdom`, and `@playwright/test`. `@playwright/test` is not imported by the reader. Do not add a second component library
- [x] T003 [P] Update `Makefile` and `hack/ko-build.sh`. `web-build` runs `npm ci` in `web/`, then the Vite build, then fails unless `internal/api/webui/dist/index.html` contains `/assets/` and `internal/api/webui/dist/assets/` is non-empty. `web-test` runs Vitest. `web-e2e` depends on `web-build`, starts `test/oidc/compose.yaml`, builds `bin/api` with `GOFLAGS=-tags=weirweb`, points that process at the container's issuer, client id, and audience, and runs Playwright against that binary rather than `vite dev`. The compose file runs one container that publishes `authorization_endpoint`, `token_endpoint`, `jwks_uri`, and `end_session_endpoint`, accepts a public PKCE client, and returns a refresh token for `offline_access`. Pin the image in that file only. Do not import an identity SDK into the Go module or `web/package.json`. `web-e2e` fails unless discovery contains all four of those endpoints. `api-build` and `ko-build-api` depend on `web-build` and use `GOFLAGS=-tags=weirweb`. `hack/ko-build.sh` builds the API image by calling `make ko-build-api` and does not run a bare `ko build ./cmd/api`. Ignore `internal/api/webui/dist/` entirely in `.gitignore`. A second `web-build` leaves `git status` clean
- [x] T004 [P] Add a one-line `internal/api/webui/placeholder/index.html`. Do not put it under `internal/api/webui/dist/`. Vite's `emptyOutDir` must not be able to delete it

**Checkpoint**: `npm ci` in `web/` succeeds from the lockfile. `go test ./internal/api/...` compiles without Node and without `internal/api/webui/dist`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Public sign-in settings, static hosting that does not swallow API routes, and the page shell every story renders inside

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [x] T005 [P] Add `test/api/config_test.go`: unauthenticated `GET /v1/config` returns 200 with `issuer`, `clientId`, and `audience`, and the body contains no secret fields. When `AUTH_CLIENT_ID` is empty, `clientId` equals `AUTH_AUDIENCE`. Expected to pass after T007 and T008
- [x] T006 [P] Add `test/api/static_routes_test.go`: `GET /healthz` stays plain `ok`; unauthenticated `GET /reader/api/0/user-info` is not `index.html`; unauthenticated `GET /v1/articles` is 401 JSON and not `index.html`. Expected to pass after T010
- [x] T007 Implement `GET /v1/config` in `internal/api/handlers/config.go` and register it outside the auth group in `internal/api/httpserver/server.go`. `clientId` is `AUTH_CLIENT_ID`, or `AUTH_AUDIENCE` when that env var is empty. Do not return `discoveryURL` or `rewriteBase`
- [x] T008 Read `AUTH_CLIENT_ID` in `cmd/api/main.go` and pass it into the config handler from T007
- [x] T009 [P] Set env `AUTH_CLIENT_ID` from `.Values.auth.clientId` in `charts/weir/templates/deployment-api.yaml`. Leave the env unset when `clientId` is empty so the process uses the audience fallback from T007
- [x] T010 Add `internal/api/webui/static.go` with `//go:build !weirweb` embedding `placeholder/index.html`, and `internal/api/webui/static_release.go` with `//go:build weirweb` and `//go:embed all:dist`. Serve the embedded page from `internal/api/httpserver/server.go` only after `/healthz`, `/metrics`, `/accounts`, `/reader`, `/api/greader.php`, and `/v1`. Existing files, including `/assets/*`, are served as files. A GET whose `Accept` includes `text/html` and whose path is not one of those prefixes receives `index.html`. Set `Cache-Control: public, max-age=31536000, immutable` on `/assets/*` and `Cache-Control: no-cache` on `index.html`. For each HTML response, generate a new nonce and set `Content-Security-Policy` to `default-src 'self'; script-src 'self'; style-src 'self' 'nonce-<value>'; img-src 'self' data: blob: http: https:; font-src 'self' data:; connect-src 'self' <discovery-origins>; frame-src 'none'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'`. `<discovery-origins>` are the origins of `authorization_endpoint`, `token_endpoint`, `userinfo_endpoint`, `jwks_uri`, `revocation_endpoint`, and `end_session_endpoint` when those fields are present in the discovery document this process already loaded. Do not add an origin the document does not contain. Write the nonce into `<meta name="csp-nonce">`. Do not set `style-src-attr`. Do not add `'unsafe-inline'` or `'unsafe-eval'`
- [x] T011 [P] Add a typed client in `web/src/api/client.ts` for `GET /v1/me`, `/v1/folders`, `/v1/subscriptions`, `/v1/articles` (`unread`, `starred`, `subscriptionId`, `folderId`, `limit`, `cursor`), `GET /v1/articles/{id}`, `PATCH /v1/articles/{id}/state`, and folder and subscription create, update, and delete. Send `Authorization: Bearer`. The reader requests `limit` 30. The API default stays 50 and the API maximum stays 100
- [x] T012 [P] Build the OIDC provider in `web/src/auth/provider.tsx`. Load `/v1/config`. Use `react-oidc-context` with Authorization Code + PKCE, scope `openid profile email offline_access`, `automaticSilentRenew: false`, `silent_redirect_uri: ''`, and `userStore: new WebStorageStateStore({ store: window.localStorage })`. Do not call `startSilentRenew()` and do not pass `forceIframeAuth`. `redirect_uri` and `post_logout_redirect_uri` are `origin + '/'`. Strip `code` and `state` after redirect. Do not put a client secret in the bundle. Register `events.addAccessTokenExpiring` once. If `getUser()` has no `refresh_token`, return without calling `signinSilent`. If a `refresh_token` exists, call `signinSilent()` once. Ignore another expiring event until that call settles. `storeUser` persists the result: a new `refresh_token` replaces the stored one, and a response that omits `refresh_token` keeps the previous one because the library builds `new User({ ...previousState, ...tokenResponse })`. If `signinSilent()` rejects, call `removeUser()` and show sign-in. Do not schedule a retry. Register `events.addAccessTokenExpired` to call `removeUser()` and show sign-in, once. The in-repo test issuer has no authorization or token endpoint; do not extend it into one
- [x] T013 [P] Define the Mantine theme in `web/src/theme.ts`: ivory page background, white cards, charcoal text, terracotta primary, 1px borders, 8px radius on cards and overlays, and one soft shadow on cards and overlays only. No page gradient. Do not set `forceColorScheme` in this file and do not add a dark scheme
- [x] T014 [P] Implement the query model in `web/src/lib/selection.ts`. `view` is `all` | `unread` | `starred`. `feed` is a subscription uuid. `folder` is a folder uuid. `filter` is `all` | `unread` | `starred`. `article` is a decimal id string. `view`, `feed`, and `folder` are mutually exclusive. Default is `view=all` and no `article`. `filter` is used only with `feed` or `folder` and defaults to `all`. Changing `view`, `feed`, `folder`, or `filter` drops the article cursor
- [x] T015 Compose `MantineProvider`, `Notifications`, `QueryClientProvider`, the OIDC provider, and `BrowserRouter` in `web/src/main.tsx`. Pass the theme from T013 and `forceColorScheme="light"` on `MantineProvider`. Import `@mantine/core/styles.css` and the notifications stylesheet from the same origin. Set `getStyleNonce` to the `content` of `<meta name="csp-nonce">`. If T055 later reports a style-tag violation from `react-remove-scroll`, call `setNonce` from `get-nonce` with that same value, adding `get-nonce` as a direct dependency only when the import is not already resolvable. Add `web/src/auth/gate.tsx` so the library is not rendered until an OIDC user exists

**Checkpoint**: `GET /v1/config` passes T005. `/healthz` and `/v1/articles` still pass T006. `go test` without `weirweb` still embeds the placeholder. The page shows sign-in and no articles before a session

---

## Phase 3: User Story 1 — Read My Library (Priority: P1) 🎯 MVP

**Goal**: A signed-in person sees All, Unread, and Starred on a wide screen, opens a saved article, and nothing is marked read until they do

**Independent Test**: On a viewport at least 1280px wide, switch All / Unread / Starred, open an article and read its saved body, and confirm a new account sees an empty library rather than sample articles. The reading region prompts to choose an article, and no article is marked read before that choice

### Tests for User Story 1

- [x] T016 [P] [US1] Vitest `web/src/lib/article-query.test.ts`: `view=all` sends neither `unread` nor `starred`; `view=unread` sends only `unread=true`; `view=starred` sends only `starred=true`; both flags are never sent together. Expected to pass after T014 and the query helper this story adds
- [x] T017 [P] [US1] Vitest `web/src/reader/article-pane.test.tsx`: with no article selected, the pane shows a prompt and does not call `PATCH /v1/articles/{id}/state`. Expected to pass after T021

### Implementation for User Story 1

- [x] T018 [US1] Build the wide shell in `web/src/reader/shell.tsx`: header text `Weir` and no search or refresh control; columns `280px`, `400px`, and `minmax(0, 1fr)`; the navigation and list columns do not shrink; height `100dvh`; the page does not scroll; each column scrolls on its own
- [x] T019 [P] [US1] Render smart views in `web/src/reader/nav.tsx` in this order: All articles, Unread, Starred. Mark the current one. Use Phosphor icons at Regular weight only. Do not render an unread count. The original layout wanted counts beside feeds and folders; this page does not compute them from loaded rows and does not call the sync unread-count route. `subJSON` in `internal/api/handlers/subscriptions.go` has no icon or favicon field, so a feed uses the generic Phosphor icon. Do not request `website` as an image and do not call a favicon host
- [x] T020 [P] [US1] Render the list in `web/src/reader/article-list.tsx` with a TanStack infinite query, `limit` 30. The header shows the source name, the count, an All / Unread / Starred control, and the card/compact switch. On a smart view that control sets `view` and clears `feed` and `folder`. When `nextCursor` is null the count is `N articles`; when it is set the count is `N articles loaded — more available`. Use the words unread or starred in that sentence when that filter is active. Load older articles appends the next page and does not jump to the top. Show a distinct loading state, an error state with Try again, an empty library that invites adding a feed and contains no sample articles, and, when a feed or folder is selected and has no saved articles, the text that articles appear after the next update with no fetch control. Phase 9 (T059) supersedes the count, the list filter, the density switch, and the load button
- [x] T021 [P] [US1] Render the pane in `web/src/reader/article-pane.tsx`. With no `article` query, show the prompt. Otherwise show the headline at 1.75rem and line height 1.25 (`Untitled` when `title` is null), source, `publishedAt` when it is non-null, and the body at most 66ch wide, 1.125rem, line height 1.6. When `contentHtml` has no text, say there is no saved text and still show the original link when `link` is set. A broken image must not remove that text. Opening an unread article sends `read: true`. A failed PATCH leaves `read` false and shows the error
- [x] T022 [US1] Connect `web/src/reader/nav.tsx`, `web/src/reader/article-list.tsx`, and `web/src/reader/article-pane.tsx` to `web/src/lib/selection.ts` from `web/src/reader/shell.tsx`. Choosing a smart view sets `view` and clears `feed`, `folder`, and `article`

**Checkpoint**: Wide-screen All / Unread / Starred reading works against the existing article API. No feed or folder tree is required yet

---

## Phase 4: User Story 2 — Read Comfortably at Any Width (Priority: P1)

**Goal**: The same library becomes a 64px rail and a 360px list on a medium screen, and a single column on a narrow screen, without losing the selection

**Independent Test**: With a feed selected and an article open, resize across 1280px and 768px, open and close navigation, and on a narrow screen open an article and go back. Selection, filter, and list position survive, and 320px width does not scroll sideways

### Tests for User Story 2

- [x] T023 [P] [US2] Vitest `web/src/lib/breakpoints.test.ts`: width ≥1280 is wide, 768–1279 is medium, below 768 is narrow. Do not change 1280 or 768. Expected to pass after T025
- [x] T024 [P] [US2] Playwright `web/e2e/layouts.spec.ts`, driven by `bin/api` from `make web-e2e`: 1280px shows columns of 280px, 400px, and the remainder; 1000px shows a 64px rail and a 360px list with the reader in the remainder; 390px shows one column; at 320px the page does not scroll horizontally, including while the Navigation drawer is open. Author it now. It passes after T026, T027, and T028

### Implementation for User Story 2

- [x] T025 [US2] Implement `useBreakpoint` in `web/src/lib/breakpoints.ts` with the cutoffs locked by T023
- [x] T026 [US2] Add the medium layout to `web/src/reader/shell.tsx`: a `64px` rail with All, Unread, and Starred, a `360px` list that does not shrink, and a reader of `minmax(0, 1fr)`. At 768px the reader is about 344px. The header button named Navigation opens a Mantine Drawer with the tree. Opening or closing the drawer must not change the query
- [x] T027 [US2] Add the narrow layout to `web/src/reader/shell.tsx`: one column at `width: 100%` and `min-width: 0`; the same header button named Navigation opens the tree drawer; the list is the primary view; an `article` query shows the pane full width; Back removes `article` and restores list `scrollTop`, filter, and selection
- [x] T028 [US2] In `web/src/reader/shell.tsx`, keep selection, filter, and the open article when the breakpoint changes. Reset list scroll to the top only when `view`, `feed`, or `folder` changes. Set `box-sizing: border-box`, `min-width: 0` on the reader, and `overflow-x: hidden` on the shell so a 320px viewport does not scroll horizontally

**Checkpoint**: Stories 1 and 2 both pass. The medium reader is the space left after 64px and 360px, and the open article survives a resize

---

## Phase 5: User Story 3 — Organize Feeds and Folders (Priority: P2)

**Goal**: The person files feeds in one folder level, and choosing a feed or folder lists only that source from the server

**Independent Test**: Create a folder, add a feed into it, move the feed, and confirm each selected source lists only its own articles. Delete the folder and the feed remains unfiled. Unsubscribe removes it for this person only. Menus do not offer refresh, mark-all-as-read, or rename

### Tests for User Story 3

- [x] T029 [US3] Extend `test/api/articles_test.go` on ephemeral Postgres with these cases: (1) the caller's `subscriptionId` returns only that feed, newest first; (2) the caller's `folderId` returns only articles from feeds in that folder, newest first; (3) both parameters return 400; (4) a malformed uuid returns 400; (5) another person's `subscriptionId` returns 404 and none of their articles; (6) another person's `folderId` returns 404 and none of their articles; (7) the caller's feed with no saved articles returns 200 and `items: []`; (8) `subscriptionId` plus `unread=true` excludes articles that person has marked read and the remaining rows stay newest first; (9) a `cursor` on a `subscriptionId` query returns older rows of that same feed only, in `published_at DESC, id DESC` order; (10) neither id still returns the caller's whole library. Author before T032 and T033. Expected to pass after those two
- [x] T030 [US3] In `test/api/articles_test.go`, add order cases that keep the existing cursor: two articles with the same `published_at` page by `id DESC` with no shared id; an article with a null `published_at` sorts after dated articles (`NULLS LAST`); walking `nextCursor` until it is null returns each article once and skips none. The cursor comparison stays `(COALESCE(published_at, to_timestamp(0)), id)`. Author before T032. Expected to pass after T032
- [x] T031 [P] [US3] Playwright `web/e2e/sources.spec.ts` against `bin/api`. Author it before the UI below. It is expected to pass only after T033, T035, T036, T037, T038, and a signed-in session from T012. Cover: create a folder; add a feed into that folder; move the feed to another folder; move the feed to unfiled (`folderId` null); delete the folder and keep the feed; unsubscribe; deleting the selected folder or unsubscribing from the selected feed returns to All articles and clears the open article; another account cannot see or change these rows; subscribing a URL this person already follows selects the existing feed and says so; an invalid URL and a duplicate folder name show the API error and create nothing; each success shows a short confirmation that does not claim a fetch

### Implementation for User Story 3

- [x] T032 [US3] Add `SubscriptionID` and `FolderID` to `ListArticlesOpts` in `internal/store/articles.go`. When set, AND `s.id` or `s.folder_id` onto the existing join that already restricts `subscriptions.user_id` to the caller, together with unread, starred, and the cursor. Keep `ORDER BY published_at DESC NULLS LAST, id DESC`. Keep the limit default of 50 and the cap of 100. Apply the cursor inside the filtered set so page two of one feed cannot include another feed. Keep the tuple comparison `(COALESCE(published_at, to_timestamp(0)), id)` so equal timestamps and null timestamps stay stable
- [x] T033 [US3] In `internal/api/handlers/articles.go` `List`, accept optional `subscriptionId` and `folderId`. They are mutually exclusive. Return 400 `invalid filter` when both are set, and 400 when an id is not a uuid. Resolve each id only among the caller's rows. Return 404 when the id is missing or belongs to another account, and do not say which of those two it was. Return 200 with empty `items` when the owned source has no articles. Do not add a table or an unread-count query
- [x] T034 [P] [US3] Implement labels in `web/src/lib/feed-label.ts`: use `title` when it is non-empty; otherwise the host of `url`; when two of the person's feeds share that host, append the first path segment
- [x] T035 [P] [US3] Add Mantine dialogs in `web/src/reader/folder-feed-dialogs.tsx`. Create folder rejects a blank name and shows the API error when the name already exists for this user. Add feed accepts an `http` or `https` url and an optional `folderId`. An invalid url shows the API error and does not create a feed. Posting a url this person already follows selects that feed and confirms it was already in the library
- [x] T036 [P] [US3] In `web/src/lib/article-query.ts`, send `subscriptionId` or `folderId` and never both, and map `filter` to `unread` or `starred` but not both. The list header control from T020, while `feed` or `folder` is set, writes `filter` and leaves that source selected. Drop the cursor when `view`, `feed`, `folder`, or `filter` changes. When a scoped list returns 404, replace the query with `view=all`. Do not hide rows of a mixed page in the browser and present them as a feed or folder
- [x] T037 [US3] Extend `web/src/reader/nav.tsx` with the tree: folders alphabetical by `name`; feeds alphabetical by the label from T034; a Feeds heading when the person has no folders; an Unfiled heading when at least one folder exists and some feeds have `folderId` null; hide Unfiled when every feed has a `folderId`. Every feed uses the same generic Phosphor icon, because the subscription payload has no icon field. Each folder expands and collapses. Show names only, with no unread badge. Folder and feed names occupy one line; the full name is available on hover or focus and the row does not widen the page
- [x] T038 [US3] Add Mantine menus on `web/src/reader/nav.tsx`. Folder actions: add, rename, delete. Feed actions: add, move to a folder or to unfiled (`folderId` null), unsubscribe. Delete and unsubscribe require a confirm modal. Cancel changes nothing. Delete copy states that feeds remain and become unfiled. Do not offer refresh, mark all as read, or rename feed. A successful add, move, rename, delete, or unsubscribe shows a short confirmation that does not say a feed was fetched or that an unread total changed. Unsubscribing from the feed that is selected, or deleting the folder that is selected, sets `view=all` and clears `article`

**Checkpoint**: T029 and T030 pass against the API. T031 passes against the page. Feed and folder lists come from the server limits

---

## Phase 6: User Story 4 — Scan Articles and Act on Them (Priority: P2)

**Goal**: The list is cards, and star, copy, open-original, and in-body links do what the account and the clarifications allow. Phase 9 removes the compact list and the article overflow menu

**Independent Test**: Star and unstar, mark unread, copy the link, and open the original. The list and the pane agree, including after a later visit. An article with no `link` does not show open or copy. An external article link opens a new tab and leaves the reader in place. Hostile HTML does not run. There is no compact switch and no button named Article actions

### Tests for User Story 4

- [x] T039 [P] [US4] Vitest `web/src/lib/article-present.test.ts`: excerpt is plain text capped at 160 characters and is omitted when the body has no text; thumbnail is the first `http` or `https` image and is omitted otherwise; a null title becomes `Untitled`. Expected to pass after T043
- [x] T040 [P] [US4] Vitest `web/src/lib/article-html.test.ts`: after sanitizing, an `http` or `https` anchor has `target="_blank"` and `rel="noopener noreferrer"`; `script`, `iframe`, `object`, `embed`, `form`, `base`, `meta`, and `link` are removed; a `javascript:` URL does not remain; `target` values `_self`, `_parent`, and `_top` are removed. Expected to pass after T043
- [x] T041 [P] [US4] Playwright `web/e2e/actions.spec.ts` against `bin/api`. Author it before T043 and T045. It passes after those tasks. Clicking an `https` article link opens a new tab and the original page stays on the same `article` query. A `javascript:` URL and a `<script>` do not run and do not navigate the reader. Starring an article and then forcing the state PATCH to fail restores the last confirmed flags
- [x] T042 [P] [US4] Vitest `web/src/reader/article-mutations.test.tsx`: an optimistic read or star update is visible in the TanStack infinite-query cache; a rejected PATCH restores the last confirmed `read` and `starred`; two overlapping mutations on one article apply in request order so the older response does not overwrite the newer one. Expected to pass after T045

### Implementation for User Story 4

- [x] T043 [US4] Implement `web/src/lib/article-present.ts` and `web/src/lib/article-html.ts`. Run DOMPurify with `USE_PROFILES: { html: true }` and `FORBID_TAGS: ['script', 'iframe', 'object', 'embed', 'form', 'base', 'meta', 'link']`, and keep its default rejection of `javascript:` URLs. In `afterSanitizeAttributes`, set `target="_blank"` and `rel="noopener noreferrer"` on every `http` or `https` anchor, and remove `target` values `_self`, `_parent`, and `_top`
- [x] T044 [US4] Add card and compact rows to `web/src/reader/article-list.tsx`. Card shows source, the generic Phosphor icon, a title that wraps to at most three lines, relative time, the calendar date in a Mantine Tooltip, excerpt, thumbnail only when one exists (no empty image frame), unread versus read treatment, a visible hover state, a visible selected state, a star control, and a menu. Compact shows a single-line title (full title on hover or focus), source, time, unread treatment, and the same actions. A long title does not widen the page. Switching density keeps the same articles, filter, and open article
- [x] T045 [US4] Add actions to `web/src/reader/article-pane.tsx` and the list menu: mark read or unread, star or unstar, open original in a new tab when `link` is non-null, copy `link`, and `navigator.share` only when the browser provides it. Omit link actions when `link` is null. A successful star and a successful copy each show a short confirmation. Copy failure shows an error and leaves the link text visible. Render the body from T043. On a click whose nearest anchor has an `http:` or `https:` `href` and `target="_blank"`, do not call `preventDefault`; the new tab opens and the reader stays. On every other activation in the article body, call `preventDefault` and do not assign `window.location`. Update the TanStack cache optimistically. On PATCH failure, restore the last confirmed `read` and `starred` and show an error. If a second mutation for the same article is in flight, ignore the older response. When the Unread filter is on and mark-read succeeds, remove that row without scrolling the list to the top and leave the article open. Unstarring on the Starred filter does the same
- [x] T046 [US4] In `web/src/reader/article-list.tsx`, ArrowUp and ArrowDown move the selected article while the list is focused and write the `article` query. Use Mantine Menu and Modal so Escape dismisses overlays, Tab keeps focus inside the open overlay, and the focused control shows an outline of at least 2px. In `web/e2e/actions.spec.ts`, open the article menu with the keyboard, press Tab once and expect focus to remain inside it, then press Escape and expect it to close

**Checkpoint**: Cards show the articles. Star and read match a later `GET /v1/articles` for this person. An external link opens a new tab. Unsafe URLs do not navigate the reader. Phase 9 is the list and toolbar that shipped

---

## Phase 7: User Story 5 — Stay Signed In and Remember Presentation (Priority: P3)

**Goal**: Reload and a new browser start stay signed in, and this device restores expanded folders and the last selection. The list stays cards

**Independent Test**: Reload, then close and reopen the browser, and confirm the same person is still signed in. Collapse a folder, select Starred, sign out, sign back in, and confirm that presentation returns while article flags still match the account. The account menu shows the username, a divider, and Sign out

### Tests for User Story 5

- [x] T047 [P] [US5] Vitest `web/src/lib/presentation.test.ts`: `weir.reader.density` is `card` or `compact` and defaults to `card`; an invalid density string falls back to `card`; `weir.reader.expandedFolders` is a JSON array of folder ids and defaults to all expanded; invalid JSON and a non-array value fall back to all expanded; a stored folder id that is not in the account list is dropped; `weir.reader.lastQuery` round-trips; a stored `feed` or `folder` the account no longer has falls back to `view=all`; a thrown storage API falls back to `card` and `view=all`. Expected to pass after T050
- [x] T048 [P] [US5] Vitest `web/src/auth/session.test.ts`. Expected to pass after T012 and T051. Cover: no `refresh_token` means the expiring handler does not call `signinSilent`, and the expired handler calls `removeUser` once; a rejected `signinSilent` calls `removeUser` once and is not called again; a token response with a new `refresh_token` replaces the stored value; a token response that omits `refresh_token` keeps the previous value. When metadata has `end_session_endpoint`, sign-out calls `signoutRedirect` and the resulting request carries `id_token_hint` from the user's `id_token` plus the library's `state`. When `end_session_endpoint` is absent, sign-out calls `removeUser` and does not call `signoutRedirect`
- [x] T049 [P] [US5] Playwright `web/e2e/session.spec.ts` against `bin/api` and the container from T003. The authorize-and-callback case always signs in through that container's `authorization_endpoint`, returns to the reader, and shows the library. It does not skip. Do not add a second login path or an identity SDK. In the same file, cover reload with `UserManager.storeUser`: import `UserManager`, `User`, and `WebStorageStateStore` from `oidc-client-ts` in the Node test, implement `getItem`, `setItem`, and `removeItem` with `page.evaluate` on `window.localStorage`, and store a user whose access token the API accepts. Do not write the `oidc.user:` key from the test. Author the spec before T012 is finished; it passes after T003 and T012

### Implementation for User Story 5

- [x] T050 [P] [US5] Implement `web/src/lib/presentation.ts` for the keys and fallbacks in T047. When the page search is empty, restore `lastQuery`. Do not delete these keys on sign-out
- [x] T051 [P] [US5] Add `web/src/reader/account-menu.tsx`. Show `user.email` when it is a non-null string, otherwise the label `Account`. If loaded metadata has a non-empty `end_session_endpoint`, call `signoutRedirect()` and, when the issuer returns to the reader, `signoutRedirectCallback()`. Do not pass a hand-built `id_token_hint` or `state`; `_signoutStart` sets `id_token_hint` from the current `id_token`, and `createSignoutRequest` adds `state`. Do not call `signoutSilent`. If `end_session_endpoint` is absent, call `removeUser()` only. Leave `weir.reader.*` in place. `web/src/auth/gate.tsx` then shows no articles. Phase 9 (T063) replaces the email label with the username header
- [x] T052 [US5] Apply restored density in `web/src/reader/article-list.tsx` and restored expanded folder ids in `web/src/reader/nav.tsx`. Drop folder ids that are no longer in the account list

**Checkpoint**: Sign-out clears the tokens and the library from the screen. The same browser restores the collapsed folders and the last selection after the same person signs in again. Invalid stored presentation values fall back to All articles. A stored density value does not change the list

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Asset caching and CSP from the real binary, discoverability, and the quickstart pass

- [x] T053 [P] Add a short feature 004 pointer to `README.md`: `web-build`, then `ko-build-api` or `hack/ko-build.sh`, both with `-tags weirweb`. State that a bare `ko build ./cmd/api` embeds the placeholder
- [x] T054 [P] Playwright `web/e2e/assets.spec.ts` against `bin/api` after `web-build`: `GET /assets/<fingerprinted file>` returns that file with `Cache-Control: public, max-age=31536000, immutable`; `GET /healthz` is still `ok`; `GET /v1/articles` without a token is still 401 and not HTML. The served `index.html` is the Vite build, not `internal/api/webui/placeholder/index.html`. Passes after T003 and T010
- [x] T055 [P] Playwright `web/e2e/csp.spec.ts` against `bin/api`. Listen for CSP violations while opening a Mantine menu, drawer, modal, tooltip, and notification. Fail the test if any violation is reported. Confirm `script-src` is `'self'` and that `style-src` is `'self'` plus the response nonce, with no `'unsafe-inline'` and no `'unsafe-eval'`. At 320px, open the Navigation drawer and the account menu (accessible name Account), and expect no horizontal overflow. Phase 9 removes the article menu this sentence used to open. Passes after T010, T015, T026, T038, T044, T046, and T051
- [ ] T056 Walk scenarios A–E in `specs/004-responsive-rss-reader/quickstart.md` on a cluster and fix any gap in the files those scenarios exercise. Do not mark this done from the personal account used while styling the reader

---

## Phase 9: Reading refinements (after the first implementation)

**Purpose**: Record the layout changes made after Phases 3–7 shipped. These tasks are done. They supersede the list header, density, menus, article menu, account label, and header color described above

- [x] T057 Restyle `web/src/theme.ts` and `web/src/reader/shell.css`. Chrome uses `ui-sans-serif, system-ui, "Segoe UI", sans-serif`. The article headline and body use Georgia, Iowan Old Style, Palatino, serif. The header, navigation, and list are ivory `#f6f1e7`. Cards and the reading column are white. Keep the grid widths, `data-layout`, `data-col`, and a focus outline of at least 2px. Do not add search, refresh, favicons, a dark theme, or another library
- [x] T058 In `web/src/reader/nav.tsx`, remove the Open folder control. The folder icon expands or collapses and does not change the selection (`aria-expanded`, accessible name `Expand {name}` or `Collapse {name}`). The folder name selects the folder. A feed name selects the feed. Folders come first, then the Unfiled heading when any feed has no folder
- [x] T059 In `web/src/reader/article-list.tsx`, remove the All / Unread / Starred control, the card/compact switch, the loaded-count line, and the Load older articles button. The header is the source name. Cards are the only density. An `IntersectionObserver` on `.list-sentinel` inside `.list-block` fetches the next page of 30 when the sentinel is within 240px, while another page exists and the next-page fetch is not in flight or in error. `web/src/lib/presentation.ts` may still store `weir.reader.density`; the reader does not read it. Selecting a feed or folder in `web/src/reader/shell.tsx` keeps `filter` at `all`
- [x] T060 In `web/src/reader/nav.tsx`, a folder menu is Add feed, Rename, and Delete. A feed menu is Move and Unsubscribe. Create folder (`FolderPlus`) and Add feed (`Plus`) are icon buttons in `.nav-actions`, pinned under the scrolling tree, including in the drawer. Accessible names stay `Create folder` and `Add feed`
- [x] T061 Card actions in `web/src/reader/article-list.tsx` are an icon row on the last line, with accessible names: a circle is Mark unread, a check is Mark read, then Star or Unstar, Open original, Copy link, and Share when `navigator.share` exists. There is no dots menu on a card. Omit the link actions when `link` is null
- [x] T062 The toolbar in `web/src/reader/article-pane.tsx` keeps the words and adds the same icons. Remove the Article actions menu. `web/e2e/actions.spec.ts` expects zero buttons named Article actions. `web/e2e/csp.spec.ts` opens the control named Account and presses Escape, and does not open an article menu
- [x] T063 `web/src/reader/account-menu.tsx` uses a person icon with accessible name Account. The menu is `position="bottom-end"`. Its header is the OIDC profile's `preferred_username`, then `name`, then `email`, otherwise Account, then a divider, then Sign out. Do not add a username field to `/v1/me`
- [x] T064 Set `.shell-header` background to `#f6f1e7` in `web/src/reader/shell.css`. `.col` stays that ivory. `.col.reader` stays `#fff`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup. Blocks every user story
- **User Stories (Phases 3–7)**: Depend on Foundational. Their tests are written first and pass only after the implementation tasks named on each test
- **Polish (Phase 8)**: T053 can be written any time. T054 passes after T003 and T010. T055 passes after T010, T015, T026, T038, T044, T046, and T051. T056 runs after the stories being shipped
- **Reading refinements (Phase 9)**: Done. They follow Phases 3–7 and replace the list, menu, account, and header details those phases first shipped. T056 still uses the quickstart after this phase

### User Story Dependencies

- **User Story 1 (P1)**: Starts after Foundational. No other story required. T016 passes after T014. T017 passes after T021
- **User Story 2 (P1)**: Starts after User Story 1, because it changes `web/src/reader/shell.tsx`. T023 passes after T025. T024 passes after T026, T027, and T028
- **User Story 3 (P2)**: T029, T030, T032, and T033 start after Foundational and do not wait for the page. T029 and T030 pass after T032 and T033. T031 is the source-management browser test: it needs the article filters from T033, dialogs from T035, query mapping from T036, the tree from T037, menus from T038, and a session from T012. The tree and dialogs also need User Story 1's `web/src/reader/nav.tsx`
- **User Story 4 (P2)**: Starts after User Story 1's list and pane exist. Does not need User Story 2. T039 and T040 pass after T043. T041 passes after T043 and T045. T042 passes after T045
- **User Story 5 (P3)**: T047 passes after T050. T048 passes after T012 and T051. T049 passes after T003 and T012. Expanded-folder restoration in T052 needs the folder tree from T037

### Within Each User Story

- Write the tests first. They stay red until the named implementation tasks are done
- Helpers before the components that import them
- A story is independently checkable at its checkpoint

### Parallel Opportunities

- T003 and T004
- T005 and T006; T009 beside T007 and T008; T011, T012, T013, and T014
- T016 and T017
- T019, T020, and T021 after T018 starts the shell file
- T023 and T024 beside the tail of User Story 1
- T029 then T030 in `test/api/articles_test.go` (same file, not parallel). T031 beside that API work
- T034, T035, and T036
- T039, T040, T041, and T042
- T047, T048, and T049
- T050 and T051
- T053, T054, and T055 once their named prerequisites exist

---

## Parallel Example: User Story 1

```bash
# Tests together, red until the named implementation exists:
Task: "T016 article-query.test.ts (passes after T014)"
Task: "T017 article-pane.test.tsx (passes after T021)"

# Components in different files, after the shell file exists:
Task: "T019 nav.tsx smart views"
Task: "T020 article-list.tsx"
Task: "T021 article-pane.tsx"
```

---

## Parallel Example: User Story 3

```bash
# API tests in one file, in order. Browser coverage is a different file:
Task: "T029 test/api/articles_test.go filter cases (passes after T032 and T033)"
Task: "T030 test/api/articles_test.go order cases (passes after T032)"
Task: "T031 web/e2e/sources.spec.ts (passes after T033, T035, T036, T037, T038, and T012)"
```

---

## Implementation Strategy

### MVP First (User Story 1)

1. Complete Phase 1 and Phase 2
2. Complete Phase 3
3. Stop and check the User Story 1 independent test on a wide viewport

### Incremental Delivery

1. Setup + Foundational → sign-in gate, refresh-token renewal, config endpoint, and the two embed targets
2. User Story 1 → wide reading loop (MVP)
3. User Story 2 → 64px rail, 360px list, and the narrow column
4. User Story 3 → folders, feeds, server-scoped lists, and stable pages
5. User Story 4 → cards, article actions, and external links
6. User Story 5 → reload survival, both sign-out paths, and device presentation
7. Polish → asset cache and CSP from `bin/api`
8. Phase 9 → the reading layout that replaced the first list header, density switch, menus, article menu, account label, and white header
9. Quickstart scenarios A–E (T056, still open)

### Parallel Team Strategy

After Foundational:

- One person: User Story 1, then User Story 2 on `shell.tsx`
- Another: T029, T030, T032, and T033 while the page is in progress
- T031 waits until T033, T035, T036, T037, and T038 exist
- User Story 4 and User Story 5 UI wait until the list, pane, and nav files from User Story 1 and User Story 3 exist

---

## Notes

- [P] tasks touch different files and do not depend on an unfinished task
- Pass `WebStorageStateStore({ store: window.localStorage })` as `userStore`. Leave `automaticSilentRenew` false. The library default `sessionStorage` fails the browser-restart requirement, and automatic renew can fall through to an iframe
- Do not add Today, Read later, unread badges, feed refresh, library search, sort, feed rename, nested folders, a dark theme, or a second component library
- Do not add a database table, a backend session, an unread-count query, or a favicon fetch. The subscription JSON has no icon field
- Do not filter a mixed article page in the browser and present it as a feed or folder
- Playwright runs against `bin/api` built with `-tags weirweb` after `web-build`. The authorize-and-callback case uses the container in `test/oidc/compose.yaml` on every run. `storeUser` may use a token that the API accepts. The test does not write the library storage key itself
