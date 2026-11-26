# Implementation Plan: Show Feed Icons

**Branch**: `007-show-feed-icons` | **Date**: 2026-11-26 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/007-show-feed-icons/spec.md`

## Summary

Replace the generic feed mark with the publisher's icon in the library row,
on the article card, and on the open article. The operator collects that
picture during the ordinary feed check and stores the bytes in Postgres.
The API serves those bytes only to a signed-in follower. The reader never
contacts the news site to paint an icon. A missing or unusable picture
leaves the generic mark in place and does not fail the article check.

## Technical Context

**Language/Version**: Go 1.27.4 for the operator and API. The reader stays
React 19, Vite, and Mantine.

**Primary Dependencies**: Existing `internal/fetch` client (SSRF, size,
timeout, five-hop redirect cap), `encoding/xml` and `encoding/json` for the
icon fields gofeed collapses into one image, `golang.org/x/image` for ICO
and WebP headers, `golang.org/x/net/html` for favicon link tags (already in
the module graph through bluemonday), and the existing pgx store. No new
service.

**Storage**: New Postgres table `feed_icons`, one row per feed id (the same
`namespace/name` key as `items`). Bytes, media type, source kind, source
URL, content hash, website URL, and the candidate list from the last
document. No Feed CRD change. No column on `subscriptions` or `items`.

**Testing**: Parser and image-rule fixtures in `internal/icon`. httptest for
collection, including a failed icon URL that still stores articles.
Ephemeral Postgres for the row and for feed deletion. API tests for
follower, non-follower, missing icon, and ETag. Vitest for the reader
fallback. envtest is not required beyond the existing controller suite.

**Target Platform**: Kubernetes only. The operator Deployment fetches. The
API Deployment gains a read of the new table and no internet egress.

**Project Type**: Operator collection plus one authenticated read on the
existing API, and a reader display change. No new Deployment, CRD, or
sync-protocol field.

**Performance Goals**: Icon work adds at most 5 seconds after articles are
stored, inside the check that already holds the per-host gate. A library
load does not contact publishers. Stored pictures are at most 1,000,000
bytes and 1024 pixels on the longer side.

**Constraints**: Constitution v1.0.0. Article checks keep today's result
when the icon cannot be retrieved. The generic Phosphor mark stays for
folders, All, Unread, Starred, and feeds with no stored picture. Sync
clients and OPML are unchanged. The icon response is bearer-authenticated,
so the reader cannot use a plain image URL.

**Scale/Scope**: One picture per feed address, shared by every follower.
A library of tens or hundreds of feeds loads hashes with the subscription
list and fetches bytes only for feeds that have a hash.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Operator and API Deployments only. No new runtime |
| II. Cloud-native multi-user | PASS | One picture per feed address. The read is limited to the caller's subscriptions |
| III. CRDs control / PG data | PASS | The picture and its candidate list are feed content. They go in Postgres. The Feed CRD is unchanged |
| IV. No secrets in git | PASS | No new secret |
| V. Reconciliation over orchestration | PASS | Collection runs inside the Feed reconciler after the article upsert. No API fetch loop and no CronJob |
| VI. Identity by URL hash | PASS | The row key is the existing feed id. The finalizer deletes it with the feed |
| VII. Process isolation by risk | PASS | Only the operator contacts the publisher. The API serves stored bytes and keeps no egress |
| VIII. Untrusted input is hostile | PASS | Sniffed types, 1,000,000-byte cap, 1024-pixel cap, SVG denylist, and the existing SSRF and redirect checks. A bad icon is skipped |
| IX. Standard OIDC | PASS | The icon read uses the existing bearer middleware |
| X. Least privilege | PASS | No new RBAC. Both workloads already use the database |
| XI. GitOps-able | PASS | Migration `000005` ships in the chart's existing pre-upgrade Job |
| XII. Observability | PASS | Icon results are a separate counter. They do not change fetch outcome or Ready |
| XIII. Test the contract | PASS | Document fixtures, httptest collection, ephemeral Postgres, and API isolation tests |
| Tech mandates | PASS | Go, controller-runtime, PGO, Helm. No new product |
| Simplicity gates | PASS | No broker, search, GraphQL, or feature flags. Two small library packages for image headers and HTML links |

**Post-design re-check**: PASS. The design adds one table, a collector
called from the existing reconciler, one GET, and a hash on subscription
and article JSON. It does not add a CRD field, an API egress path, a
per-user icon, or a sync-protocol change. No gate is waived.

## Project Structure

### Documentation (this feature)

```text
specs/007-show-feed-icons/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── collection.md
│   ├── openapi-icon.yaml
│   └── ui.md
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
internal/icon/                      # candidates, validation, favicon choice, collect
internal/fetch/client.go            # re-check SSRF on each redirect hop
internal/controller/feed_controller.go
internal/store/icons.go             # upsert, get, hashes, delete
internal/metrics/metrics.go         # icon result counter
internal/api/handlers/icons.go
internal/api/handlers/subscriptions.go
internal/api/handlers/articles.go
internal/api/httpserver/server.go
db/migrations/000005_create_feed_icons.up.sql
db/migrations/000005_create_feed_icons.down.sql
charts/weir/migrations/000005_create_feed_icons.up.sql
charts/weir/migrations/000005_create_feed_icons.down.sql
charts/weir/templates/migrations-configmap.yaml
charts/weir/templates/migration-job.yaml
web/src/reader/feed-icon.tsx
web/src/reader/nav.tsx
web/src/reader/article-list.tsx
web/src/reader/article-pane.tsx
web/src/api/client.ts
```

**Structure Decision**: Stay in the existing operator, API, and reader.
Collection is a package the reconciler calls so the document rules can be
tested without a cluster. Bytes stay beside articles. The reader draws a
stored picture or the current generic mark.

## Complexity Tracking

No constitution violations.
