# Quickstart Validation: Responsive RSS Reader

**Feature**: `004-responsive-rss-reader` | **Date**: 2026-11-19

Checks that prove the reader page, the sign-in lifetime, and feed/folder
article lists. Behavior: [contracts/ui.md](./contracts/ui.md). List and
config HTTP: [contracts/openapi-reader.yaml](./contracts/openapi-reader.yaml).
Fields: [data-model.md](./data-model.md). Implementation steps belong in
`tasks.md` after `/speckit-tasks`.

## Prerequisites

- A cluster install of the existing chart (operator, API, Postgres).
- A generic OIDC issuer that advertises `authorization_endpoint` and
  `token_endpoint`. Register a **public** client (no secret) for
  Authorization Code + PKCE. Redirect URI is the reader origin
  (`https://<reader-host>/`). Requested scopes are `openid`, `profile`,
  `email`, and `offline_access`. A refresh token is used only when the
  token response includes one. Do not require the issuer to rotate it.
  The in-repo test issuer is discovery and JWKS only. It can mint API
  JWTs. It cannot run this browser login.
- Chart values `auth.issuer`, `auth.audience`, and, when it differs,
  `auth.clientId`. Do not put a client secret in git or in the page bundle.
- Two subjects, A and B, for the isolation check.
- Node 22. The page build uses `npm ci` against `web/package-lock.json`.
  Go toolchain already used by the API. `ko` and `helm` for the image.

## Setup

1. `go test` compiles without Node. It embeds
   `internal/api/webui/placeholder/index.html` and does not require
   `internal/api/webui/dist`. The image path is different: `make web-build`
   runs `npm ci`, writes Vite output into gitignored `dist/`, and refuses
   to continue unless `dist/index.html` references `/assets/`.
   `make ko-build-api` and `hack/ko-build.sh` depend on that step and
   compile with `-tags weirweb`, which embeds `dist` instead of the
   placeholder. A second `web-build` leaves the git status clean.

   ```bash
   make web-build
   make ko-build-api
   ```

2. Upgrade the chart. Existing auth values stay. Set `auth.clientId` only
   when the public client id is not the API audience.

3. Wait until the API is ready. Confirm:

   ```bash
   curl -sS https://<reader-host>/v1/config
   ```

   **Expect**: 200 with `issuer`, `clientId`, and `audience`. No secret
   fields. `/healthz` is still 200. A sync-client request to
   `/reader/api/0/user-info` without a sync session is still rejected, not
   replaced by the page HTML.

4. Open `https://<reader-host>/` in a browser at 1280px width or more.

## Scenario A — Empty library and sign-in lifetime (P1)

Sign in as a new subject.

**Expect**: no sample articles; an empty state that invites adding a feed;
navigation, list, and a reading region that prompts to choose an article; no
article marked read.

Reload the page. Close the browser and open it again.

**Expect**: still signed in, same empty or populated library, without another
password prompt, while the access token is valid. If the issuer returned a
refresh token, the same holds after that access token expires and renewal
succeeds. If renewal fails, or the access token is expired and no refresh
token was issued, the page shows sign-in and the OIDC user record is gone
from `localStorage`.

Sign out.

**Expect**: sign-in screen, no library content, and no access or refresh
token left in `localStorage`. The next request to `/v1/articles` without a
token is 401.

## Scenario B — Read, star, and do not invent totals (P1)

As subject A, subscribe to a feed that already has saved articles (or wait
until the operator has stored some). Open All articles.

**Expect**: newest first; each card shows source, title, relative time, and
an excerpt or thumbnail only when the body has that material; unread styling
on unread articles; no unread badges in the navigation. The list header is
the source name only.

Open an article.

**Expect**: the saved body; a link inside the body opens a new tab and the
reader stays; the article becomes read for A. Subject B, subscribed to the
same feed, still sees it unread (`GET /v1/articles?unread=true` as B).

Star it, reload, and confirm it is still starred. Mark it unread and confirm
the Unread view shows it again.

With more articles than one page, scroll the list. **Expect** older articles
to append, with no loaded-count sentence and no Load older articles button.
The first screen is not the full set.

## Scenario C — Widths (P1)

At ≥1280px, confirm three independently scrolling columns and no page scroll.

At 1000px, confirm a 64px rail, a 360px list, and a reader in the remaining
width, with no horizontal scroll. Smart views sit on the rail. The tree is
in a drawer. Open and close the drawer.

**Expect**: the same feed and article remain selected.

At 390px, confirm one column, no horizontal scroll, the list first, the
article full width, and Back at the same list position and filter.

Repeat the horizontal-scroll check at 320px.

## Scenario D — Folders, feeds, and scoped lists (P2)

Create a folder. Add a feed URL into it. Add a second feed with no folder.

**Expect**: the first feed is inside the folder; the second is under Unfiled;
an address that is already followed selects the existing feed and says so;
a bad address is explained and creates nothing; a duplicate folder name is
rejected.

Select the feed.

**Expect**: `GET /v1/articles?subscriptionId=<that id>` is what the page
uses, and every row belongs to that feed. Select the folder and expect only
its feeds' articles. A `subscriptionId` or `folderId` owned by B, requested
as A, is 404.

Move the feed to Unfiled. Delete the folder after confirming.

**Expect**: the folder is gone and the feed remains unfiled. Unsubscribe
after confirming.

**Expect**: the feed and its articles disappear for this person only. B is
unchanged. The folder icon expands and collapses without changing the
selection. The folder name opens that folder. A feed menu offers Move and
Unsubscribe, not Add feed. A folder menu offers Add feed, Rename, and
Delete. Create folder and Add feed stay pinned at the bottom of the
navigation column. No menu offers refresh, mark-all-as-read, or rename.

## Scenario E — Device memory (P3)

Collapse a folder and select Starred. Sign out. Sign back in on the same
browser.

**Expect**: the list is still cards, the folder stays collapsed, and Starred
is restored. Article flags still match the account (check with
`GET /v1/articles`). The account menu shows the signed-in username, a
divider, and Sign out. The header is the same ivory as the folder and
article columns. The reading region is white.

## Automated checks

`go test ./test/api/ -run Articles` keeps the existing unread and starred
cases and adds the cases in
[data-model.md](./data-model.md#article-list-limits-new-query-behavior-same-rows):

1. The caller’s `subscriptionId` returns only that feed, newest first.
2. The caller’s `folderId` returns only that folder’s feeds, newest first.
3. Both ids → 400.
4. A malformed uuid → 400.
5. Another person’s `subscriptionId` → 404 and none of their articles.
6. Another person’s `folderId` → 404 and none of their articles.
7. An owned source with no articles → 200 and an empty `items` array.
8. `subscriptionId` with `unread=true` excludes read articles and stays newest first.
9. A cursor on a `subscriptionId` query returns only older rows of that feed, in the same order.
10. Omitting both ids still returns the caller’s whole library.

The same `go test` also locks the existing order: two articles with the same
`published_at` page by `id DESC` with no overlap; an article with a null
`published_at` sorts after dated articles; walking `nextCursor` until it is
null returns each article once.

`make web-test` (Vitest) covers the breakpoint hook, the 160-character
excerpt, the first http(s) thumbnail, “Untitled”, DOMPurify link rewriting
(`target="_blank"`, `rel="noopener noreferrer"`), the empty-selection
prompt (nothing marked read), refresh-token renewal and both sign-out
paths, invalid presentation values, and article-cache rollback.

`make web-e2e` runs `web-build`, builds `bin/api` with `-tags weirweb`,
and runs Playwright against that process:

- Viewports 1280, 1000, and 390 show three columns, the 64px rail with a
  360px list, and one column. 320px has no horizontal overflow.
- A still-valid access token stored with `UserManager.storeUser` survives
  reload and still loads the library from this API. The test does not write
  the library's storage key itself.
- Choosing a folder and a feed shows only that source. The same run creates
  a folder, adds a feed into it, moves that feed, moves it to unfiled,
  deletes the folder and keeps the feed, and unsubscribes. A duplicate
  subscribe selects the existing feed. An invalid URL and a duplicate folder
  name show the API error and create nothing. Another account's folder or
  feed is not actionable.
- Opening an article, starring it, and a failed state PATCH rolls the row
  back to the last confirmed flags. Two mutations on one article do not let
  the older response overwrite the newer one.
- A body containing `script` and a `javascript:` link does not run. Clicking
  its `https` link opens a new tab and leaves the reader on the same article.
- Opening a menu, the drawer, a modal, a tooltip, and a notification reports
  no CSP violation.
- `GET /assets/<fingerprinted file>` from this binary returns the file with
  `Cache-Control: public, max-age=31536000, immutable`. `GET /healthz` is
  still `ok`, and `GET /v1/articles` without a token is still 401, not HTML.

`make web-e2e` starts `test/oidc/compose.yaml` and runs the
authorize-and-callback case against that container every time. The container
publishes `authorization_endpoint`, `token_endpoint`, and
`end_session_endpoint`. The case does not skip. The reader and the API still
take only an issuer URL, a client id, and an audience.

`curl` of `/v1/config`, `/healthz`, and an unauthenticated sync path, as in
Setup step 3, still applies to a cluster install.

Scenarios A–E remain the manual acceptance pass on a cluster. The Playwright
run is the automated pass for the same critical flows against the Go binary.
