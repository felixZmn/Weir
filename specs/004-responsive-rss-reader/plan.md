# Implementation Plan: Responsive RSS Reader

**Branch**: `004-responsive-rss-reader` | **Date**: 2026-11-19 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/004-responsive-rss-reader/spec.md`

## Summary

Add a reading page to the existing API: three layouts, folder and feed
navigation, a card list, and a reader that uses the account's real
articles. The page is a React application using Mantine, served from
the API image at the same origin. Sign-in is Authorization Code + PKCE
against the deployment's existing issuer, with the session kept across
reload and browser restart. The only account-data change is allowing
`GET /v1/articles` to be limited to one feed or one folder. No new tables,
no unread badges, and no controls for actions the account cannot do.

## Technical Context

**Language/Version**: Go 1.27.4 (API, existing module). TypeScript on
React 19.2 or later, with the same `react-dom` version, built with Vite.
Node 22. Frontend installs use `npm ci` and a committed `web/package-lock.json`.

**Primary Dependencies**: Mantine 9 (`@mantine/core`, `@mantine/hooks`,
`@mantine/notifications`, one shared 9.x version); Phosphor icons
(`@phosphor-icons/react`, Regular weight only); TanStack Query v5;
`react-oidc-context` + `oidc-client-ts`; React Router; DOMPurify. API stays
on chi, `coreos/go-oidc`, and pgx. No new Go framework and no second UI kit.

**Storage**: Existing PostgreSQL tables only (`users`, `folders`,
`subscriptions`, `items`, `article_states`). Presentation keys live in the
browser (`localStorage` plus the page query). No migration.

**Testing**: API integration tests on ephemeral Postgres for every
`subscriptionId` / `folderId` case in [data-model.md](./data-model.md),
using the existing JWT test issuer. Vitest + Testing Library for breakpoints,
excerpts, link retargeting, and the empty-reader prompt. Playwright
(`@playwright/test`, devDependency only) drives the page served by the built
Go API binary for the critical flows in [quickstart.md](./quickstart.md).
`make web-e2e` starts the container in `test/oidc/compose.yaml` and runs the
browser code flow against it every time. That container is a generic OIDC
issuer. The in-repo JWT helper stays for bearer checks and is not an
authorization server.

**Target Platform**: Kubernetes only. The reader is static files inside the
existing API Deployment. The browser talks to the identity provider and to
article image hosts. The API gains no internet egress.

**Project Type**: Web reading page on the existing HTTP API and Helm chart.

**Performance Goals**: First article page (30 items) is the unit of work.
Older articles load when the list scrolls near its end. Read/star failures
roll back to the last confirmed flags. No unread-count query on the
signed-in session.
No latency SLO beyond the spec's task times (switch and mark in under two
minutes; add, file, open, unsubscribe in under three minutes once articles
exist).

**Constraints**: Constitution v1.0.0. Clarifications: do not mark anything
read until an article is opened; body links open in a new tab; session
survives reload and browser restart until sign-out, refresh failure, or
access-token expiry with no refresh token. Light theme only. Wide columns are 280px navigation and 400px list.
Medium columns are a 64px rail and a 360px list, with the reader in what
remains (about 344px at 768px). Breakpoints stay 1280px and 768px. Public
OIDC client, no secret in the bundle. OIDC user storage is explicit
`localStorage`, not the library default. CSP is the full set in
[research.md](./research.md). No unread-count query. Expanded folders and
the last selection are restored on this device. The list is always cards;
a stored density value is not applied. The header and the navigation and
list columns are ivory `#f6f1e7`. The reading region is the only white
column. Chrome is sans-serif. The article headline and body are serif.

**Scale/Scope**: One page, three layouts, the existing per-user library.
Not a sync-client admin, not a feed fetcher, not a design system.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Page ships inside the API image and the existing chart. No compose or local-only runtime |
| II. Cloud-native multi-user | PASS | Every list stays caller-scoped. The browser stores presentation keys and the OIDC user record. No server session |
| III. CRDs control / PG data | PASS | No new columns. Articles and flags stay in Postgres. No article bodies on CRs |
| IV. No secrets in git | PASS | Public client id and issuer are chart values already. No client secret in the bundle or the repo |
| V. Reconciliation over orchestration | PASS | The page never fetches feeds. Updates stay on the Feed reconciler |
| VI. Identity by URL hash | PASS | Subscribe still goes through the existing create path |
| VII. Process isolation by risk | PASS | No new Deployment and no new API egress. Sync and health routes stay on their handlers |
| VIII. Untrusted input hostile | PASS | DOMPurify and the full CSP are in research.md. Article links cannot navigate the reader |
| IX. Standard OIDC | PASS | Generic discovery client in the browser. Go code stays a bearer resource server and names no IdP product |
| X. Least privilege | PASS | API RBAC unchanged. Read-only root filesystem still holds an embedded filesystem |
| XI. GitOps-able | PASS | Same chart. `auth.clientId` is wired through when it differs from audience. Image build is web build, then `ko` |
| XII. Observability | PASS | Existing API metrics cover the new query parameters. No custom database metrics. The page does not add a telemetry backend |
| XIII. Test the contract | PASS | Article-limit cases run against ephemeral Postgres. The browser code flow runs against the containerized generic issuer in `test/oidc/compose.yaml`, not a skippable external variable and not an identity-vendor SDK |
| Tech mandates | PASS | Go API, PGO, ko, Helm. The page is a build artifact, not a second language for the operator |
| Simplicity gates | PASS | No broker, search engine, GraphQL, feature flags, or bundled IdP |

**Post-design re-check**: PASS. The review keeps the same architecture. It
records explicit `localStorage` OIDC settings, a full CSP, the Vite-to-embed
path, a 360px medium list, the article-filter contract, and the decision not
to ship unread counts. No new service, table, component library, or IdP
product path. No gate is waived.

## Project Structure

### Documentation (this feature)

```text
specs/004-responsive-rss-reader/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── openapi-reader.yaml
│   └── ui.md
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
web/                         # Vite + React reader (new)
├── index.html
├── package.json
└── src/
    ├── main.tsx             # Mantine theme, query client, OIDC provider
    ├── auth/                # config fetch, PKCE session, sign-out
    ├── api/                 # typed calls for the existing /v1 routes
    ├── reader/              # shell, navigation, list, article, dialogs
    └── lib/                 # excerpts, display names, breakpoints, query state
internal/api/
├── handlers/articles.go     # subscriptionId and folderId limits
├── httpserver/server.go     # public /v1/config; HTML fallback after API routes
└── webui/                   # placeholder/ for go test; dist/ is Vite output, gitignored
cmd/api/main.go              # pass client id into config
charts/weir/
├── templates/deployment-api.yaml   # AUTH_CLIENT_ID when set
└── values.yaml                     # auth.clientId already exists
test/api/articles_test.go    # extend, do not replace
```

**Structure Decision**: The page lives in `web/` because the repo has no
frontend tree. It is not a second service. Account changes stay in the
existing article handler and store list query. Chart changes are limited to
passing `auth.clientId` into the API process. `tasks.md` is not created here.

## Complexity Tracking

None. No constitution gate is waived.

## Implementation notes

These are the boundaries implementers should not renegotiate. Detail is in
[research.md](./research.md).

- Theme tokens live in `web/src/theme.ts`: ivory `#f6f1e7`, white cards,
  charcoal text, terracotta primary, a sans-serif stack for chrome, 1px
  borders, 8px corners, and one soft shadow on cards and overlays only.
  `MantineProvider` sets `forceColorScheme="light"`. The theme object does
  not carry that flag. The header, navigation, and article list use that
  ivory. The reading column is white. The article headline and body use
  Georgia (with Iowan Old Style and Palatino). The body is at most 66ch,
  1.125rem, line height 1.6. The headline is 1.75rem, line height 1.25.
- Menus, dialogs, tooltips, inputs, and notifications are Mantine
  components. Icons are Phosphor Regular. Do not add a second component kit.
- Article scope is a server limit. The client must not filter a mixed page
  and present it as a feed or folder. `subscriptionId` and `folderId` are
  mutually exclusive, always the caller's rows, and keep the existing order
  and cursor. Invalid combinations return 400. Another person's id returns
  404. The integration cases are listed in [data-model.md](./data-model.md).
- Default page size for the reader is 30. The list header is the source
  name only. There is no loaded-count sentence and no "Load older articles"
  button. A sentinel at the end of the list fetches the next page when it
  comes within 240px of the list scroller, and only while another page
  exists and the previous fetch is not in flight or in error. Behavior is
  in [contracts/ui.md](./contracts/ui.md). There is no unread badge. The
  original request wanted counts beside feeds and folders. This plan omits
  them on purpose. A later feature can add one aggregate read if it is a
  single scoped query, not a walk of every article page.
- Navigation: the folder icon expands or collapses and does not change the
  selection. The folder name selects the folder. A feed name selects the
  feed. Folder menus are Add feed, Rename, and Delete. Feed menus are Move
  and Unsubscribe. Create folder and Add feed are icon buttons pinned under
  the scrolling tree, with those accessible names. The list is always cards.
  Card actions are icons on the last line. The reader toolbar keeps the
  words and the same icons. A circle marks unread and a check marks read.
  There is no article overflow menu. Unread and Starred are smart views
  only; a selected feed or folder is not filtered by read or star state.
- The account control is a person icon named Account. The menu aligns to
  the button's end and shows the sign-in profile's preferred username, then
  the profile name, then the profile email, otherwise "Account", then a
  divider, then Sign out. That name comes from the OIDC profile, not from
  a new `/v1/me` field.
- Wide layout: navigation 280px, list 400px, reader `minmax(0, 1fr)`.
  Medium layout: rail 64px, list 360px, reader `minmax(0, 1fr)` (about 344px
  at 768px). Narrow: one column at 100% with `min-width: 0`. The reader
  uses `minmax(0, 1fr)` so a minimum never forces horizontal scroll. Keep
  1280px and 768px unless a built component is actually unreadable.
- OIDC: construct `WebStorageStateStore({ store: window.localStorage })` and
  pass it as `userStore`. Set `automaticSilentRenew: false` and
  `silent_redirect_uri: ''`. Renew only from `addAccessTokenExpiring` when
  a refresh token is already stored, by one `signinSilent()` call. That
  call uses the refresh token and must not fall through to an iframe.
  Failure or expiry with no refresh token calls `removeUser()` once.
  Sign-out calls `signoutRedirect()` when discovery has
  `end_session_endpoint`, and `removeUser()` when it does not. Detail is in
  [research.md](./research.md). The in-repo test issuer cannot perform a
  code flow.
- CSP on HTML: `default-src 'self'; script-src 'self'; style-src 'self'
  'nonce-<per-response>'; img-src 'self' data: blob: http: https:; font-src
  'self' data:; connect-src 'self' <origins from the discovery document the
  API already loaded>; frame-src 'none'; object-src 'none'; base-uri 'self';
  form-action 'self'; frame-ancestors 'none'`. Do not set `style-src-attr`.
  Do not add `'unsafe-inline'` or `'unsafe-eval'` to `script-src` or
  `style-src`. The nonce is also written into the served `index.html` for
  `MantineProvider`'s `getStyleNonce`, because Mantine 9 injects CSS
  variables in a `<style>` tag.
- Article HTML goes through DOMPurify, then every `http`/`https` anchor is
  `target="_blank"` and `rel="noopener noreferrer"`. A click on that anchor
  is left to the browser so the new tab opens. Every other activation in
  the article body is cancelled and must not set `window.location`.
- Vite `build.outDir` is `../internal/api/webui/dist` with `emptyOutDir:
  true`. That directory is gitignored. The committed fallback is
  `internal/api/webui/placeholder/index.html`, outside the Vite output.
  `go test` embeds the placeholder with the default build tags. `make
  web-build`, `make ko-build-api`, and `hack/ko-build.sh` embed `dist` with
  `-tags weirweb` after `npm ci` and the Vite build. Hashed `/assets/` are
  cached `public, max-age=31536000, immutable`; `index.html` is `no-cache`.
  The HTML fallback does not run for `/v1`, `/healthz`, `/metrics`,
  `/accounts`, `/reader`, or `/api/greader.php`.
