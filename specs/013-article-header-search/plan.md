# Implementation Plan: Article Header Search

**Branch**: `013-article-header-search` | **Date**: 2026-12-10 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/013-article-header-search/spec.md`

## Summary

Add a centered search field to the reader page header that live-filters
articles inside the current folder, feed, or All/Unread/Starred view.
Search runs on the server through an optional `q` on the existing
`GET /v1/articles` list (case-insensitive substring on title and
`content_html`), so matches are not limited to already scrolled pages.
Placeholder text names the current scope; `/` focuses the field without
inserting a character; Escape blurs without clearing. The open article
stays put if the filter excludes it. No search engine, no new table, no
new Deployment.

## Technical Context

**Language/Version**: Go 1.27 (API / store). TypeScript + React 19 in the
existing Vite reader (`web/`).

**Primary Dependencies**: Existing chi + pgx API; TanStack Query v5;
Mantine 9 already present (native `<input>` styled in `shell.css` is
enough—no new package). No search engine client.

**Storage**: Existing PostgreSQL `items` / `subscriptions` /
`article_states`. Optional `q` is request-only. No migration for v1.

**Testing**: Ephemeral-Postgres API tests for `q` + scope filters
(ownership, empty match, wildcard escape, length limit, cursor). Vitest
for placeholder, query key, `/`, Escape. Playwright via existing
`make web-e2e` path for header layout and scoped live search.

**Target Platform**: Kubernetes only; reader remains static files in the
API image.

**Project Type**: Reader UI + small API list-filter extension on the
existing multi-user HTTP API.

**Performance Goals**: After the user pauses typing, matching results for
a typical folder (≥20 articles) appear within 2 seconds (SC-001). Page
size stays 30 on the client. Debounce ~250ms before issuing `q`.

**Constraints**: Constitution v1.0.0. Clarifications: full scope search;
keep open article; live filter; `/` focus-only; Escape blur-only. Caller
isolation via existing subscription join. Cap `q` at 200 characters.
Escape `%`/`_` for `ILIKE`. Match `title` and `content_html` only. Clear
query by deleting all field characters (no × control). Do not put `q` in
the URL. Do not clear `?article=` when the query changes.

**Scale/Scope**: One header control and one list query parameter. Does
not change fetch/reconcile, OPML, GReader sync, or auth.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Ships in the existing API Deployment / image |
| II. Cloud-native multi-user | PASS | List stays caller-scoped; `q` cannot cross users |
| III. CRDs control / PG data | PASS | Articles remain in Postgres; no CR body storage |
| IV. No secrets in git | PASS | No new secrets |
| V. Reconciliation over orchestration | PASS | No fetch-loop change |
| VI. Identity by URL hash | PASS | Feed identity untouched |
| VII. Process isolation by risk | PASS | No new egress; API still serves authenticated reads |
| VIII. Untrusted input is hostile | PASS | Bound and escape `q`; existing HTML sanitize-at-ingest unchanged |
| IX. Standard OIDC | PASS | Auth unchanged |
| X. Least privilege | PASS | RBAC unchanged |
| XI. GitOps-able | PASS | No chart/CRD change required |
| XII. Observability | PASS | Existing API request metrics cover the route; no custom DB metrics |
| XIII. Test the contract | PASS | Postgres integration for `q`; Playwright for the reader flow |
| Tech mandates | PASS | Go API, PGO, ko, Helm unchanged |
| Simplicity gates | PASS | Postgres `ILIKE` only; no external search engine, broker, GraphQL, or feature flags |

**Post-design re-check**: PASS. Design adds one optional query parameter,
store predicate, header field, and tests. No new service, table, chart
value, or search product. No gate waived. If `ILIKE` later fails latency
on large libraries, the justified next step is Postgres FTS/trigram—not
an external engine—per the simplicity gate.

## Project Structure

### Documentation (this feature)

```text
specs/013-article-header-search/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── openapi-articles-search.yaml
│   └── ui.md
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
internal/api/handlers/articles.go    # parse optional q
internal/store/articles.go           # ListArticlesOpts.Query + ILIKE predicate
test/api/articles_test.go            # q + scope / ownership cases

web/src/reader/shell.tsx             # mount centered search; wire query state
web/src/reader/shell.css             # centered field + muted placeholder
web/src/reader/article-search.tsx    # field, debounce, /, Escape (new or inline)
web/src/lib/article-query.ts         # pass q; include in query key
web/src/api/client.ts                # ArticleQuery.q
web/src/reader/*.test.tsx            # Vitest
web/e2e/*.spec.ts                    # Playwright header search flows
```

**Structure Decision**: Extend the existing Go API list path and the
existing React reader shell. No new package or deployable.

## Complexity Tracking

> No constitution violations requiring justification.
