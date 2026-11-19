# Research: Responsive RSS Reader

**Feature**: `004-responsive-rss-reader` | **Date**: 2026-11-19

The repository has a Go API and no reader interface. These decisions pick the
smallest stack that can meet the spec without a second account system or a
hand-built component kit.

## 1. UI technology and component library

**Decision**: A React 19.2 (or later) + TypeScript application built with
Vite on Node 22. `react` and `react-dom` use the same version. `npm ci`
installs from a committed `web/package-lock.json`. Components, menus,
dialogs, tooltips, popovers, inputs, and notifications come from Mantine 9
(`@mantine/core`, `@mantine/hooks`, `@mantine/notifications` on one shared
9.x version). Palette tokens live in `web/src/theme.ts`. `MantineProvider`
sets `forceColorScheme="light"`. No dark theme.

**Rationale**: Nothing in the repo is a UI framework, so one has to be chosen.
Mantine 9.8.1 (15 November 2026) is maintained, accessible, and already
supplies the controls the spec forbids us to invent. Its theme object can
carry the reading palette without a second styling system. React 19 and Vite
are the current stable application stack Mantine peers against.

**Alternatives considered**:

- Headless kits (Radix, React Aria) plus a hand-rolled style layer — more of
  the component work the request told us not to do.
- MUI or Ant Design — maintained, but their defaults fight a reading layout
  and take more theme surface to calm down.
- Vue or Svelte — no existing app to preserve, and Mantine’s ready controls
  are the reason to pick React.
- Copy-in component generators — that is a private component system under
  another name.

## 2. Icons

**Decision**: Phosphor icons (`@phosphor-icons/react`), Regular weight only.

**Rationale**: Mantine’s current icon guide recommends Phosphor when the app
has no existing set. One weight keeps folders, feeds, and actions visually
consistent. `subJSON` in `internal/api/handlers/subscriptions.go` returns
`id`, `url`, `normalizedUrl`, `feedName`, `folderId`, and optional `title`
and `website`. It has no icon or favicon field. `website` is a site address,
not an image, so every feed uses one generic Phosphor icon. A site-icon
request or a favicon host would be a new network call this API does not
serve.

**Alternatives considered**:

- Tabler Icons — also maintained and previously used in Mantine examples.
  Rejected only because Mantine now points new apps at Phosphor.
- Custom SVG icons — forbidden by the spec.

## 3. Server state

**Decision**: TanStack Query (`@tanstack/react-query` v5) for every account
read and write. Article lists use its cursor “load more” query. Read and star
updates write the returned flags into the cached list and roll back if the
request fails.

**Rationale**: The library is maintained (5.108.0, 17 November 2026),
understands cursor pages, and already has the optimistic-update and rollback
pattern the spec requires. It removes a hand-rolled cache.

**Alternatives considered**:

- Redux or another global store — account data is server state, not client
  state. Extra library, no extra capability.
- Bare `fetch` in components — easy to desync the list and the open article.

## 4. Sign-in that survives reload and a browser restart

**Decision**: The page is a public OIDC client using `react-oidc-context` on
`oidc-client-ts`. Authorization Code + PKCE. Scope `openid profile email
offline_access`. No client secret in the bundle. The API stays a bearer
resource server.

Persistent storage is set in code, not left to the library default:

```ts
userStore: new WebStorageStateStore({ store: window.localStorage })
```

`oidc-client-ts` defaults that store to `sessionStorage`. `sessionStorage`
dies when the browser process exits, which fails the restart requirement.
`automaticSilentRenew: false` and `silent_redirect_uri: ''`. After the
redirect, remove `code` and `state` from the URL.

The browser learns `issuer`, `clientId`, and `audience` from unauthenticated
`GET /v1/config`. Values come from `auth.issuer`, `auth.audience`, and
`auth.clientId` when set. An empty `clientId` is reported as the audience.
`discoveryURL` and `rewriteBase` stay server-only.

**Access-token expiry and renewal.** The access token’s lifetime is whatever
the issuer puts in `expires_in` / `exp`. The client does not invent a
lifetime. Renewal is refresh-token only.

`automaticSilentRenew` stays off. In current `oidc-client-ts`, turning it on
starts `SilentRenewService`, which calls `signinSilent()` and, on an iframe
timeout, retries every five seconds. `signinSilent()` itself uses a refresh
token when one is present and `forceIframeAuth` is not set, then falls
through to a hidden iframe. The library has no released switch that removes
that fallback. An empty `silent_redirect_uri` stops the iframe branch from
defaulting to `redirect_uri`: the branch throws instead of navigating.
`frame-src 'none'` stays in the CSP.

The page registers `events.addAccessTokenExpiring` once. The handler loads
the user. When `refresh_token` is absent it returns without calling
`signinSilent`. When `refresh_token` is present it calls `signinSilent()`
once, with no `forceIframeAuth`. That call exchanges `grant_type=refresh_token`
at the token endpoint and `storeUser` writes the result. A second expiring
event while that call is in flight is ignored. There is no timer that calls
it again after a failure.

**Refresh tokens and rotation.** `offline_access` asks the issuer for a
refresh token. Core OIDC does not require the issuer to grant one, and it
does not require refresh-token rotation. This plan does not claim either
behavior for “a generic issuer.”

- If the token response includes `refresh_token`, the client stores that
  value in the `localStorage` user record and uses it for renewal.
- If a later token response includes a new `refresh_token`, the client
  replaces the stored one with that value. That is the only rotation
  behavior: persist what the issuer just sent.
- If the issuer does not send a new `refresh_token`, the previous one stays.
- If the issuer never sends a refresh token, renewal cannot run. The person
  stays signed in until the access token expires, including across a restart
  that happens before expiry. After expiry the page returns to sign-in.
  The in-repo test issuer (`test/api/oidc_issuer_test.go`) is discovery plus
  JWKS plus hand-signed JWTs. It has no authorization endpoint and no token
  endpoint, so it cannot issue or rotate refresh tokens. API tests keep
  minting bearer JWTs. They do not pretend to be a code-flow issuer.

**When renewal fails.** A rejected refresh, a network error, or a missing
refresh token after the access token has expired clears the OIDC user
(`removeUser`, which deletes the `localStorage` record) and shows the
sign-in screen. The library must not retry in a loop. The reader must not
keep painting the library against a token the API will reject. One in-flight
renewal at a time. If two tabs refresh a rotating token and the issuer
invalidates the old one, the tab that loses receives a renewal failure and
returns to sign-in. This plan does not add a cross-tab lock; that would be
new client behavior on top of an issuer feature we cannot assume.

**Sign-out and cleanup.** When the discovery document the client already
loaded contains a non-empty `end_session_endpoint`, sign-out calls
`signoutRedirect()`. That is the library’s redirect sign-out.
`_signoutStart` sets `id_token_hint` from the current user’s `id_token`
when the caller does not pass one, and `createSignoutRequest` adds the
OIDC `state`. `post_logout_redirect_uri` is the reader origin. When the
issuer sends the browser back, the page calls `signoutRedirectCallback()`
so that `state` is checked. Do not call `signoutSilent`. It uses an iframe.

When `end_session_endpoint` is absent, including on the in-repo test issuer,
sign-out is `removeUser()` and nothing else. `signoutRedirect()` would throw
on a missing endpoint, so it is not called. Either path removes the access
token and any refresh token from `localStorage`. Presentation keys
(`weir.reader.*`) stay, so the same person signing in again on this device
gets the same view. The library content is not shown until a new sign-in.

**Security.** `localStorage` is readable by any script on this origin. An
XSS bug can copy the access token and the refresh token. Mitigations that
are in this plan: `script-src 'self'` with no inline scripts and no
third-party script host; DOMPurify on article HTML; no client secret in the
bundle; PKCE on the code exchange. A backend session cookie would avoid
browser-readable tokens and is rejected because it adds a second credential
and a server session store.

**Rationale**: The spec requires the session to survive reload and a browser
restart until sign-out, refresh failure, or access-token expiry with no
refresh token. Explicit `localStorage` is what makes the restart true.
Refresh is used only when the issuer actually grants it.

**Alternatives considered**:

- Library default `sessionStorage` — fails the restart requirement.
- Memory-only tokens — reload asks for sign-in again.
- `automaticSilentRenew: true` — calls `signinSilent()` and retries iframe
  timeouts. Rejected. The expiring-event handler above is the only renew
  path, and it runs only when a refresh token is stored.
- Token-holding BFF — out of scope for this architecture.

## 5. Where the reader runs, and how the binary gets the files

**Decision**: Vite writes the production bundle into a gitignored directory.
The file `go test` embeds lives somewhere Vite never deletes. One origin,
no second Deployment, no CORS.

Exact paths:

- `web/vite.config.ts` sets `build.outDir` to `../internal/api/webui/dist`
  and `build.emptyOutDir` to `true`. Vite’s `assetsDir` stays `assets`.
- `internal/api/webui/dist/` is gitignored in full. Nothing in that
  directory is committed. `make web-build` may empty it on every run.
- `internal/api/webui/placeholder/index.html` is the committed fallback. It
  is not inside `dist`, so `emptyOutDir` cannot remove it.
- `internal/api/webui/static.go` is built without the `weirweb` tag and
  embeds `placeholder/index.html`. `go test` and a plain `go build` use
  this file and do not need Node or a `dist` directory.
- `internal/api/webui/static_release.go` carries `//go:build weirweb` and
  `//go:embed all:dist`. `make web-build` runs `npm ci` and the Vite build,
  then checks that `dist/index.html` references `/assets/` and that
  `dist/assets/` is non-empty. `make api-build`, `make ko-build-api`, and
  `make web-e2e` depend on that check and pass `GOFLAGS=-tags=weirweb`.
- `hack/ko-build.sh` is the image path named in `README.md`. Its API image
  step calls `make ko-build-api`. It does not run a bare `ko build ./cmd/api`,
  which would omit the tag and embed the placeholder.

A second `make web-build` replaces `dist` and leaves `placeholder/` and the
git index alone. Generated files stay untracked.

Routing, in order, in `internal/api/httpserver/server.go`:

1. Existing routes: `/healthz`, `/metrics`, `/accounts`, `/reader`,
   `/api/greader.php`, and `/v1`.
2. Embedded files that exist (`/assets/...`, favicon, and so on).
3. HTML fallback: GET whose `Accept` includes `text/html`, and whose path is
   not one of the prefixes above, receives `index.html`.

A request to `/healthz`, `/v1/articles`, or `/reader/api/0/user-info` is
handled in step 1 and never falls through to the page.

Caching, set only by the static handler:

- `/assets/*` (fingerprinted names): `Cache-Control: public, max-age=31536000, immutable`
- `index.html`, including the SPA fallback: `Cache-Control: no-cache`
- API, health, and metrics responses are unchanged and are not given the
  asset cache header.

**Rationale**: The API image is already the cluster artifact. The default
build tag and the release build tag embed different directories, so a test
binary can compile without Node and a release binary cannot see the
placeholder. `no-cache` on `index.html` is what makes a new image take
effect; immutable caching is safe only for the hashed asset names.

**Alternatives considered**:

- A tracked `dist/index.html` that Vite then deletes — `emptyOutDir` fights
  the commit, and a failed build can leave the placeholder in the image.
  Rejected.
- A second nginx Deployment — another image and a path split, for no
  functional gain.
- Baking the issuer into the JS bundle — the same image could not move
  between deployments.

## 6. Feed and folder article lists

**Decision**: Extend `GET /v1/articles` with optional `subscriptionId` and
`folderId`. They are mutually exclusive. The handler resolves the id only
among the caller’s rows (404 when it is missing or another account’s, 400
when both are set or the id is malformed), then applies the existing
newest-first order, unread/starred filters, limit, and cursor to that set.
The join stays restricted to the caller’s subscriptions, so cross-account
rows cannot appear. No new table and no new article fields. Integration
cases are listed in [data-model.md](./data-model.md).

**Rationale**: The signed-in list cannot be limited to one feed or folder
today. The store already joins the caller’s subscriptions and can take a feed
name, but nothing exposes that, and a folder limit does not exist at all.
Filtering the existing join is the dependency in FR-027. Doing it in the
browser would drop articles that sit on later pages.

**Alternatives considered**:

- Hide non-matching articles in the client — forbidden. Pages would be wrong.
- Call the sync protocol’s stream API with a sync secret — different
  credential, and the spec forbids that.
- A new article resource — a second library.

## 7. Article HTML, CSP, excerpts, and links

**Decision**: The HTML shell from the API sends this policy. The nonce is a
fresh value per HTML response. `<discovery-origins>` are the origins of the
endpoint URLs actually present in the discovery document this process
already loaded (`authorization_endpoint`, `token_endpoint`,
`userinfo_endpoint`, `jwks_uri`, `revocation_endpoint`, and
`end_session_endpoint` when that field exists). No identity product is
named, and no origin is added that the document does not contain.

```text
default-src 'self';
script-src 'self';
style-src 'self' 'nonce-<per-response>';
img-src 'self' data: blob: http: https:;
font-src 'self' data:;
connect-src 'self' <discovery-origins>;
frame-src 'none';
object-src 'none';
base-uri 'self';
form-action 'self';
frame-ancestors 'none'
```

What each directive is for:

- `script-src 'self'` — the Vite bundle only. No inline script, no
  third-party script host.
- `style-src 'self' 'nonce-…'` — Mantine 9’s component CSS is the built
  `@mantine/core/styles.css` and the notifications stylesheet, same origin.
  `MantineCssVariables` also emits a `<style data-mantine-styles>` tag for
  theme CSS variables. `MantineProvider`'s `getStyleNonce` puts the
  per-response nonce on that tag. The API writes the same nonce into a
  `<meta name="csp-nonce">` in the served `index.html`. The page reads that
  meta. It does not use an inline script. Do not add `'unsafe-inline'` or
  `'unsafe-eval'`. Do not set `style-src-attr`: Mantine sets element `style`
  attributes, and those attributes stay allowed when `style-src-attr` is
  unset. If a menu, drawer, modal, tooltip, or notification still reports a
  style-tag violation, it is the `react-remove-scroll` path, which reads
  `get-nonce`. Call `setNonce` from that package with the same nonce. Add
  `get-nonce` as a direct dependency only if the import is not already
  resolvable from Mantine’s tree. Do not loosen the policy to hide the
  violation.
- `connect-src` — `/v1` is `'self'`. Token refresh and userinfo are fetches,
  so their origins must be listed. The other discovery endpoints are
  included for the same reason: the browser may call an origin the document
  actually advertises. Endpoints that are absent are not invented.
- `img-src` — article `<img>` addresses are remote `http` or `https`. Icons
  are inline SVG, not image requests. `data:` and `blob:` cover small
  inlined images.
- `font-src 'self' data:` — no font CDN. The UI uses the built CSS and
  system fonts.
- `frame-src 'none'` — the page does not frame the issuer or article HTML.
  Renewal is the refresh request, not an iframe.
- `object-src 'none'`, `base-uri 'self'`, `frame-ancestors 'none'` — no
  plugins, no `<base>` rewrite, no embedding the reader in another site.
- `form-action 'self'` — the page does not post forms to the issuer.
  Sign-in is a top-level navigation, which CSP form-action does not block.

Article HTML is untrusted even though ingest already sanitized it. Before
`dangerouslySetInnerHTML`, run DOMPurify with:

- `USE_PROFILES: { html: true }`
- `FORBID_TAGS: ['script', 'iframe', 'object', 'embed', 'form', 'base', 'meta', 'link']`
- default URI handling, which drops `javascript:` and `data:` navigations
- an `afterSanitizeAttributes` hook that, for every `<a>` whose `href` is
  `http:` or `https:`, sets `target="_blank"` and
  `rel="noopener noreferrer"`, and removes `target` values `_self`,
  `_parent`, and `_top`

The article body click handler looks at the nearest anchor. When its `href`
is `http:` or `https:` and its `target` is `_blank`, the handler does not
call `preventDefault`. The browser opens a new tab and the reader stays on
the same article. Every other activation in that body — a missing anchor, a
non-http(s) URL, or a target of `_self`, `_parent`, or `_top` — is cancelled
and must not assign `window.location`. Opening the original article is a
separate control and also uses a new tab. Excerpts are plain text from the
sanitized HTML, capped at 160 characters. A thumbnail is the first `http` or
`https` image in that HTML, or nothing. A missing title is “Untitled”.

**Rationale**: `script-src` alone does not cover styles, token requests,
remote images, or fonts. Mantine 9’s CSS bundle fits `style-src 'self'`
without opening inline scripts. DOMPurify plus `noopener noreferrer` is what
stops stored markup from navigating or scripting the reader.

**Alternatives considered**:

- `style-src 'unsafe-inline'` — Mantine’s CSS-variable tag needs a nonce,
  not a blanket inline allowance. Rejected.
- Regex rewriting of tags — breaks on attribute order.
- A sandboxed iframe for the body — a second document and a new layout
  problem. Not part of this architecture.

## 8. Presentation memory and selection

**Decision**: Which folders are expanded live in `localStorage`
(`weir.reader.expandedFolders`). `weir.reader.density` remains in the helper
from the first implementation and is not read by the reader; the list is
always cards. The selected view, feed, folder, filter, and open article live
in the query string so reload and the browser Back button keep them. A feed
or folder selection keeps `filter` at `all`. The last query string is also
copied to `weir.reader.lastQuery` so a visit to `/` restores it. If storage
throws, the visit uses All articles and the card list. If a restored feed or
folder is not the caller’s, fall back to All articles. Sign-out does not
delete these keys: the same person signing back in on this device must see
them again. Another person never receives the first person’s articles,
because the API scopes every list.

**Rationale**: FR-037 requires expanded folders and the last selection on
this device, and it forbids applying a stored density. Storage is not
account data. Invalid JSON and a folder id the account no longer has fall
back to the defaults.

## 9. Layout numbers

**Decision**: The same three modes and the same breakpoints. CSS and one
`matchMedia` hook share the cutoffs. The page does not scroll; each visible
column does. `box-sizing: border-box` and `min-width: 0` on the flexible
column. `overflow-x: hidden` on the shell.

- ≥1280px: navigation `280px`, list `400px`, reader `minmax(0, 1fr)`.
- 768px–1279px: rail `64px`, list `360px`, reader `minmax(0, 1fr)`. At 768px
  the reader is about 344px. The earlier 400px list left about 304px, which
  is tight for a line of body text, so the list is 360px and the reader
  takes the rest. The reader track is `minmax(0, 1fr)`, not a hard minimum,
  so padding cannot force a horizontal scrollbar.
- <768px: one column, `width: 100%`, `min-width: 0`. The article is full
  width. Back pops the article query.

Do not change 1280px or 768px unless a built component is measured and
cannot be read. A change still has to keep three modes.

## 10. Unread counts

**Decision**: The reader shows no unread numbers on smart views, folders, or
feeds.

The original request asked for those counts beside folders and feeds. The
signed-in article API does not return them. The sync protocol can tally
per-feed unread, and that tally is behind a sync credential, not this
session. Paging the article list to add the numbers up is rejected: it is
wrong until the last page and it loads every article body to paint a badge.

A later feature can add one caller-scoped aggregate if it is a single query,
not a new table and not a loop over pages. This feature does not add that
query.

**Rationale**: A badge computed from the loaded page would look authoritative
and be false. Omitting it is a scope decision, not an oversight.

**Alternatives considered**:

- Call the sync unread-count route with a sync secret — different
  credential, forbidden.
- Count the rows already on screen — inaccurate, forbidden.

## 11. What this plan still does not include

No Today view, Read later, mark-all-as-read, feed refresh, library search,
alternate sort, feed rename, nested folders, dark theme, resizable columns,
sync-secret management, or a second article store. No new database migration.
No second component library and no new backend service.

## 12. How the critical flows are tested

**Decision**: Keep the Go API tests and the Vitest unit tests. Add
Playwright as a devDependency only (`@playwright/test`). It is not a runtime
dependency and not a UI kit.

`make web-e2e` builds the page, builds `bin/api` (so the binary contains the
embedded assets), and runs Playwright against that process. Cases:

- Viewports 1280, 1000, and 390 show three columns, rail plus reader, and
  one column, with no horizontal overflow at 320.
- Sign-in redirect and return to the reader, including the `code` exchange,
  against the container started from `test/oidc/compose.yaml` on every
  `make web-e2e` run. That container publishes `authorization_endpoint`,
  `token_endpoint`, `jwks_uri`, and `end_session_endpoint`, accepts a public
  PKCE client, and returns a refresh token for `offline_access`. The case
  does not skip. The image is named only in that compose file. Go and the
  reader still receive an issuer URL, a client id, and an audience. Do not
  extend `startTestOIDC` into an authorization server.
- With a still-valid access token written into the explicit `localStorage`
  user store, a reload still shows the library. That case can use a JWT from
  the existing test issuer, because the API already validates those tokens.
- Choose a folder and a feed and see only that source’s articles.
- Open an article, star it, and force the state PATCH to fail; the row
  returns to the last confirmed flags.
- An article body containing a `script` and a `javascript:` link renders as
  text, and its `https` link opens with `target="_blank"` and
  `rel="noopener noreferrer"`.
- `GET /assets/...` from the running binary returns the fingerprinted file
  with the immutable cache header. `GET /healthz` is still `ok`.

**Rationale**: Layout, login, rollback, and hostile HTML are browser
behavior. Vitest cannot see the embedded binary. Playwright is the smallest
tool that can, and it does not change the application stack.
