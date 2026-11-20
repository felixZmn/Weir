# Implementation Plan: Edit Library and OPML

**Branch**: `005-edit-library-opml` | **Date**: 2026-11-19 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/005-edit-library-opml/spec.md`

## Summary

Let a signed-in person rename a folder, edit a feed's display name, address,
site address, and folder, and move the library through an OPML file. Folder
rename and feed moves already exist. This feature extends those account
records, adds a reader Edit dialog for each, and adds two signed-in routes:
one to download the library as OPML 2.0, and a preview-then-confirm import
that adds folders and feeds without rewriting subscriptions the person
already follows. Changing a feed address reuses the existing URL-hash Feed
identity: ensure the new Feed, update only this person's subscription, and
delete the old Feed when nobody follows it. Import and edit do not fetch.

## Technical Context

**Language/Version**: Go 1.27.4 for the API (existing module). The reader
stays TypeScript on the React 19.2 application in `web/`, built with Vite.
No new language and no new UI framework.

**Primary Dependencies**: Existing chi router, pgx store, `internal/urlhash`,
`internal/api/feedbridge`, and controller-runtime client. OPML uses the
standard library `encoding/xml`. The reader keeps Mantine 9, Phosphor
Regular, and TanStack Query. No new Go module and no new npm dependency.

**Storage**: Existing PostgreSQL tables `folders` and `subscriptions`
(`title` and `website` already exist from migration `000004`). No new table,
no new column, and no migration. Feed identity stays on the Feed CR, named
by `urlhash`. The import preview is not stored.

**Testing**: `go test ./...` for the OPML parser and for API cases on the
existing ephemeral Postgres harness and fake Feed client. Vitest for the
reader label cases the exporter must match. Playwright covers Edit, export,
and import on the built page (`make web-e2e`).

**Target Platform**: Kubernetes only. The same API Deployment serves the
routes and the reader. The API gains no internet egress. The browser does
not fetch feed addresses during edit or import.

**Project Type**: Addition to the existing HTTP API and the reader page.

**Performance Goals**: Export of 500 feeds is one query and one XML write,
inside the spec's 10 seconds. Import of 100 feeds is one transaction plus
one EnsureFeed per new address, inside the spec's 2 minutes after confirm.
A 1,000-feed file within the size cap is accepted. No per-feed request fan-out.

**Constraints**: Constitution v1.0.0. Names are exact after trim, so "News"
and "news" are different folders. Limits are 200 Unicode code points for a
folder name and a display name, 1,048,576 bytes for an uploaded OPML file,
and 2,000 outlines that carry a feed address. Import adds. It does not
replace the library and does not overwrite a subscription the person already
follows. Nested OPML categories become one folder named with ` / `. The
reader does not fetch. The folder menu says Edit, which replaces Rename.
Move still sends only a folder.

**Scale/Scope**: One person's library per request. Dialogs on the existing
reader. No sync-protocol OPML command, no nested folders in the reader, and
no transfer of articles or read and star state.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Routes ship in the existing API Deployment and chart. No new runtime |
| II. Cloud-native multi-user | PASS | Every read and write is scoped to the caller. Another person's id is 404. Import and export never select another user's rows |
| III. CRDs control / PG data | PASS | Titles, site addresses, and folder names stay in Postgres. A URL change only ensures or deletes a Feed CR. No article bodies on CRs. No new table |
| IV. No secrets in git | PASS | OPML is account data exchanged at request time. No new secret and no sample library committed as credentials |
| V. Reconciliation over orchestration | PASS | Edit and import call EnsureFeed or DeleteFeed. They do not fetch and do not add a job per feed |
| VI. Identity by URL hash | PASS | Address changes go through `urlhash.Normalize` and `urlhash.Name`. A second subscription to the same normalized URL is rejected. The last follower's departure deletes that Feed |
| VII. Process isolation by risk | PASS | No new Deployment and no API egress. Parsing the file does not contact the hosts named in it |
| VIII. Untrusted input is hostile | PASS | Size cap, feed-outline cap, depth cap, and `encoding/xml` with external entities disabled. Names are shown as text. Detail is in [research.md](./research.md) |
| IX. Standard OIDC | PASS | Existing bearer middleware only. No new identity path |
| X. Least privilege | PASS | API RBAC is already allowed to create and delete Feed CRs. No new rule |
| XI. GitOps-able | PASS | No chart change and no migration. The running chart starts serving the routes when the API image rolls |
| XII. Observability | PASS | New routes use the existing HTTP metrics wrapper. No custom database metrics and no new telemetry backend |
| XIII. Test the contract | PASS | Parser fixtures and API cases run in `go test` against ephemeral Postgres and the fake Feed client. The page flows run in Playwright |
| Tech mandates | PASS | Go API, existing Postgres operator, existing reader build. No new service |
| Simplicity gates | PASS | No broker, search engine, GraphQL, feature flags, or bundled IdP. Preview state is the confirm request, not a store |

**Post-design re-check**: PASS. The design keeps one package, `internal/opml`,
and two routes under the existing authenticated group. Folder rename and
folder-only feed moves stay. The Feed ensure happens before the subscription
row changes, and a failed save deletes a Feed this change had just created
when nobody follows it. No gate is waived.

## Project Structure

### Documentation (this feature)

```text
specs/005-edit-library-opml/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── openapi-library.yaml
│   ├── opml.md
│   └── ui.md
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
internal/opml/                 # parse, plan, and OPML 2.0 render
internal/api/handlers/
├── folders.go                 # 200-code-point name rule on rename
├── subscriptions.go           # patch title, url, website, and folder together
└── opml.go                    # preview, import, export
internal/store/
├── folders.go                 # unique-violation message
└── subscriptions.go           # one transactional update
internal/api/httpserver/server.go
web/src/reader/
├── nav.tsx                    # Edit on folder and feed menus
├── folder-feed-dialogs.tsx    # Edit folder, Edit feed
├── account-menu.tsx           # Import OPML, Export OPML
└── opml-dialogs.tsx           # file choice, summary, confirm
web/src/api/client.ts
web/src/lib/feed-label.ts      # unchanged algorithm; tests added
test/api/                      # folder, subscription, and OPML cases
web/e2e/                       # edit, export, and import on the built page
```

**Structure Decision**: Account changes stay in the existing folder and
subscription handlers and in the store those handlers already use. OPML
parsing and rendering live in `internal/opml` so the XML rules are tested
without HTTP. The reader adds dialogs to the page that already lists folders
and feeds. `tasks.md` is not created here.

## Complexity Tracking

None. No constitution gate is waived.

## Implementation notes

These boundaries are fixed by [research.md](./research.md). Contracts are in
[contracts/](./contracts/).

- Folder Edit is `PATCH /v1/folders/{id}` with `{ "name" }`. Trim the name.
  Reject an empty name and a name longer than 200 Unicode code points, except
  that saving the stored name succeeds even when that stored name is already
  longer than 200. A unique violation is `400` with `name already used`.
  Another person's folder is `404`. The menu label is Edit. There is no
  second Rename item.
- Feed Move stays a patch that sends only `folderId`. Omitted `title`, `url`,
  and `website` stay as they are. The Edit dialog sends all four. Empty
  `title` or `website` clears that column. `folderId: null` unfiles the feed.
  One database transaction applies every field that was sent, or none of them.
- A new feed address is normalized with `urlhash.Normalize`. The same
  normalized URL as this subscription keeps `feed_name` and the articles.
  Another subscription of this person for that normalized URL is `409`
  `already followed`, and this row is unchanged. A different normalized URL
  updates `url`, `normalized_url`, and `feed_name` on this row only.
- Before that update commits, call `EnsureFeed` for the new address. If the
  update then fails, delete the Feed only when this attempt created it and
  both the subscription count and the Subscription CR count for that
  normalized URL are zero. After a successful update, delete the old Feed
  only when both counts are zero. Other people's rows are not written.
- Articles leave this person's lists because the article query joins
  `subscriptions.feed_name`. Do not delete `article_states` or `items` in
  the handler. The existing Feed finalizer still owns item cleanup when the
  old Feed is deleted.
- Export is `GET /v1/opml`. Import preview is `POST /v1/opml/preview` with
  the raw file. Confirm is `POST /v1/opml/import` with the JSON plan from
  the preview. The plan is not stored. There is no OPML route on the
  sync API. Confirm calls `EnsureFeed` for every new address before the
  subscription transaction. If that call or the transaction fails, no
  folder and no subscription from the confirm remain, and a Feed this
  attempt created is deleted when nobody follows it. A non-http(s)
  `htmlUrl` is omitted and the feed is still imported. Export order is
  Unicode code point order.
- The export label is the reader label in `web/src/lib/feed-label.ts`, not
  the sync client's host-only title. Untitled feeds that share a host use
  `host/first-path-segment` when the reader would. Both sides get the same
  table of cases.
- The uploaded file stops at 1,048,576 bytes. More than 2,000 outlines with
  a feed address is a rejection of the whole file. Outline depth past 32
  is skipped and counted. `encoding/xml` is used with no custom entity
  loader. Nothing in the file is fetched.
- Dialogs are the existing Mantine `Modal`. Errors from `error` in the JSON
  body stay in the dialog. Success toasts do not say that a feed was fetched.
  A changed `feedName` closes the open article and leaves the same
  subscription selected.
