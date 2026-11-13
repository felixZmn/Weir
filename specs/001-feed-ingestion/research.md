# Research: Feed Ingestion Engine

**Feature**: `001-feed-ingestion` | **Date**: 2026-11-13

All Technical Context items are constitution-mandated or clarified in the
spec. This document records concrete library/design choices for implementation.

## 1. Feed parsing library

**Decision**: Use `github.com/mmcdole/gofeed` as the primary parser for RSS 2.0,
Atom, and JSON Feed.

**Rationale**: Mature, widely used, already detects format and maps to a common
item model. Satisfies FR-005 with corpus tests for dialect edge cases.

**Alternatives considered**:
- Hand-rolled XML/JSON parsers — higher maintenance, weaker dialect coverage.
- `github.com/gorilla/feeds` — oriented to generation, not ingestion.

## 2. HTML sanitization

**Decision**: Sanitize item HTML/content with `github.com/microcosm-cc/bluemonday`
using a conservative UGC-style policy (no scripts, no event handlers; allow
basic formatting and safe links).

**Rationale**: Constitution VIII and FR-009 require ingest-time sanitization
before durable storage; bluemonday is the de-facto Go choice.

**Alternatives considered**:
- Strip all HTML to plaintext — safer but destroys legitimate formatting.
- Sanitize at read time only — leaves hostile content in DB longer.

## 3. URL normalization and Feed naming

**Decision**: Normalize per spec FR-003 (lowercase scheme/host, strip default
ports, strip one trailing slash, preserve query, drop fragment). Hash with
SHA-256; Kubernetes object name =
`f` + first 62 hex chars of digest (DNS-1123 length ≤63), or
`feed-` + 58 hex if preferred for readability—implement as
`feed-<32-byte-hex truncated to fit>` consistently documented in
`internal/urlhash`. Store `spec.url` as the operator-supplied URL and
`status.normalizedURL` for debugging.

**Rationale**: Clarification session chose moderate normalization; K8s names
must be DNS-1123 labels ≤63 characters.

**Alternatives considered**:
- Base32/base36 encoding of full hash — longer names, awkward.
- Use URL as name — invalid for many characters and length.

## 4. Item identity

**Decision**: Within a feed_id: prefer guid/id string; else link; else
SHA-256 of `title + "\0" + published RFC3339` (empty published → empty string).
Persist as `item_key` UNIQUE `(feed_id, item_key)`. Upsert on conflict.

**Rationale**: Clarification A; stable across refetches (FR-008).

**Alternatives considered**: Link-first — worse for feeds that reuse links;
composite always-hash — unnecessary churn when guid is stable.

## 5. Controller split and lifecycle

**Decision**:
- **SubscriptionReconciler**: ensure Feed exists for normalized URL; set
  owner/reference fields; on delete, if last Subscription for that Feed,
  delete the Feed (or rely on Feed finalizer watching Subscription count).
- **FeedReconciler**: fetch/parse/store; update conditions; RequeueAfter
  interval or backoff; finalizer deletes SQL items then removes finalizer.

**Rationale**: Constitution V–VI; separation keeps fetch logic on Feed only so
duplicate Subscriptions cannot double-fetch.

**Alternatives considered**: CronJob-per-feed — forbidden; single mega-
controller — harder to reason about ownership vs fetch.

## 6. Conditional GET validators

**Decision**: Persist `etag` and `lastModified` on **Feed status** (small,
slowly changing). Send `If-None-Match` / `If-Modified-Since` on subsequent
fetches; HTTP 304 → success path, no parse, no item writes, Ready stays True.

**Rationale**: FR-012; validators are control-plane sized—safe for CRD status
unlike article bodies.

**Alternatives considered**: Store validators only in Postgres — works but
obscures kubectl debugging; Redis — violates simplicity (no extra store).

## 7. SSRF protection

**Decision**: Custom dial / pre-connect check: resolve all A/AAAA; reject if
any address is private (RFC1918), loopback, link-local, or cloud metadata
(`169.254.169.254`, etc.). Chart/operator config `fetch.ssrfAllowCIDRs` /
host allow-list for lab overrides (FR-018). Re-check after redirects (max 5).

**Rationale**: Clarification B; constitution VIII.

**Alternatives considered**: Allow-all — rejected; annotation-only allow —
harder for GitOps; block-forever — breaks lab feeds.

## 8. Politeness, timeouts, size caps

**Decision**: Defaults (overridable via operator config / Feed interval):
- Fetch timeout: 30s
- Max response body: 5 MiB
- Per-host rate: token bucket ~1 req / 10s (shared across Feeds for that host)
- Default interval: 15m; failure backoff: start 1m, factor 2, cap 1h

**Rationale**: Spec assumptions + FR-010/011; concrete numbers needed for
tests and chart values.

**Alternatives considered**: Unlimited body — DoS risk; per-Feed only limits —
misses multi-Feed same-host stampede.

## 9. Database access and migrations

**Decision**: `pgx` pool in the operator; SQL schema in `db/migrations`;
Helm pre-install/pre-upgrade Job runs migrate using the same image or a
migrate image, credentials from ExternalSecret-synced Secret. PGO
`PostgresCluster` owned by the chart; app never manages Postgres pods.

**Rationale**: Constitution III, XI, tech mandates.

**Alternatives considered**: Operator auto-migrate on boot — races and
privilege concerns; embedded SQLite — violates PG mandate / multi-instance.

## 10. Secrets

**Decision**: For the in-cluster database, consume the Secret that PGO
auto-creates (`{cluster}-pguser-{user}`, key `uri`) via `secretKeyRef`. No
External Secrets Operator for DB credentials. ESO remains appropriate later for
*external* secrets (OIDC client secret, cloud credentials, etc.). Never commit
secrets to git or chart values.

**Rationale**: PGO already materializes credentials in-cluster; ESO would only
mirror what the database operator already provides. Constitution IV forbids
secrets in git — not “every Secret must come from ESO.”

**Alternatives considered**: ExternalSecret wrapping PGO Secret — unnecessary
indirection; plain Secret in values — forbidden.

## 11. Observability

**Decision**: Structured zap/logr logs; Prometheus metrics
`weir_feed_fetch_duration_seconds`, `weir_feed_fetch_outcomes_total{result=...}`,
`weir_feed_errors_total`; OTel traces around fetch+parse+store. Print columns
for Ready, itemCount, errorCount, lastFetch. DB health via PGO’s Postgres
exporter only.

**Rationale**: Constitution XII.

**Alternatives considered**: Custom DB metrics — forbidden; UI-only health —
out of scope and weaker for cluster ops.

## 12. Testing strategy

**Decision**: envtest for Subscription→Feed ensure, finalizer GC, condition
updates, RequeueAfter assertions (inspectable result); corpus directory with
real RSS/Atom/JSON Feed fixtures; httptest server for 304/timeout/oversize/SSRF;
testcontainers or env Postgres for store upsert/dedup/delete-by-feed.

**Rationale**: Constitution XIII; FR-016/017.

**Alternatives considered**: Fake client-only controller tests — miss API
semantics; vendor IdP mocks — N/A in 001.

## 13. Image build and packaging

**Decision**: `ko` builds distroless non-root operator image; cosign sign in
CI; Helm chart `charts/weir` bundles CRDs, Deployment, ServiceAccount, RBAC,
NetworkPolicy (egress DNS+HTTPS for operator), PostgresCluster, ExternalSecret,
migrate Job.

**Rationale**: Constitution X–XI.

**Alternatives considered**: Dockerfile+docker build — allowed later but ko is
mandated; separate CRD chart — complicates GitOps for minimal 001.
