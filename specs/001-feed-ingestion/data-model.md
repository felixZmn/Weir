# Data Model: Feed Ingestion Engine

**Feature**: `001-feed-ingestion` | **Date**: 2026-11-13

Control plane = Kubernetes CRDs. Data plane = PostgreSQL tables. Article
bodies never appear on CR status.

## Entities

### Subscription (CRD)

Declares that an opaque owner wants a feed URL. Drives Feed lifecycle.

| Field | Type | Rules |
|-------|------|-------|
| `metadata.name` | string | DNS-1123; caller-chosen |
| `metadata.namespace` | string | Namespaced resource |
| `spec.url` | string | Required; absolute http(s) URL |
| `spec.owner` | string | Required; opaque string (not a user directory yet) |
| `status.feedRef` | object | `{name, namespace}` of ensured Feed |
| `status.conditions` | []Condition | Optional; e.g. FeedEnsured |

**Uniqueness (application-level)**: Recommended unique on `(namespace, owner, normalizedURL)` for operator hygiene; not required for fetch correctness (duplicates still converge to one Feed).

**Relationships**: Many Subscriptions → one Feed (via normalized URL / `status.feedRef`).

**Lifecycle**:
1. Create/update → ensure Feed for normalized URL exists; set `status.feedRef`.
2. Delete → if last Subscription referencing that Feed, delete Feed (Feed finalizer cleans SQL).

### Feed (CRD)

One object per normalized feed URL. Owns fetch schedule and summary status.

| Field | Type | Rules |
|-------|------|-------|
| `metadata.name` | string | Deterministic from URL hash (`urlhash` package); not caller-arbitrary for ensure path |
| `metadata.namespace` | string | Same namespace as Subscriptions for 001 (cluster-scoped Feeds deferred) |
| `spec.url` | string | Canonical URL used for fetch (from first ensurer; updates policy: immutable after create recommended) |
| `spec.intervalSeconds` | int | Optional; default 900 (15m); min ≥ 60 |
| `status.normalizedURL` | string | Normalized form used for identity |
| `status.conditions` | []Condition | At least `Ready` |
| `status.lastFetchTime` | metav1.Time | Last completed fetch attempt (success or fail) |
| `status.lastSuccessTime` | metav1.Time | Last successful fetch (including 304) |
| `status.itemCount` | int64 | **Cumulative** stored rows for this feed |
| `status.errorCount` | int64 | Incremented on fetch/parse/SSRF/limit failures (not on 304) |
| `status.etag` | string | Conditional GET validator |
| `status.lastModified` | string | Conditional GET validator (HTTP date string) |
| `status.observedGeneration` | int64 | Standard |

**Ready condition**:
- `True`: last successful outcome (2xx with parse OK, or 304)
- `False`: failure classes — `FetchFailed`, `ParseFailed`, `BlockedTarget`, `SizeLimit`, `Timeout`, etc. with human message

**Lifecycle**:
1. Created by Subscription reconciler (or applied manually with matching hash name).
2. Reconcile: if no Subscriptions reference this Feed → delete self / allow GC.
3. Else: respect backoff/interval; SSRF check; fetch; on success upsert items & update counts/validators; on failure set Ready False, bump errorCount, RequeueAfter backoff.
4. Deletion: finalizer deletes `items` for `feed_id`, then removes finalizer.

**URL immutability**: Changing `spec.url` to a different normalized identity MUST be rejected (validation webhook or reconcile error). Same-normalization no-ops.

### Item (PostgreSQL)

Durable feed entry. Never stored on the CRD.

| Column | Type | Rules |
|--------|------|-------|
| `id` | UUID / bigserial | Surrogate PK |
| `feed_id` | text | Feed object UID or `namespace/name`; stable FK to control-plane Feed |
| `item_key` | text | Identity within feed (guid → link → hash(title+published)) |
| `title` | text | Nullable |
| `link` | text | Nullable |
| `published_at` | timestamptz | Nullable |
| `content_html` | text | Sanitized at ingest |
| `raw_guid` | text | Nullable; original guid/id |
| `first_seen_at` | timestamptz | Set on insert |
| `last_seen_at` | timestamptz | Updated on upsert when present in parse |
| `updated_at` | timestamptz | Row update time |

**Constraints**: `UNIQUE (feed_id, item_key)`; index on `(feed_id)` for GC delete.

**Retention**: No per-item prune when missing from later parses (FR-019). Delete all rows for `feed_id` when Feed is finalized.

## Relationships (overview)

```text
Subscription ──ensures──► Feed ──stores──► Item[]
     owner+url                 url-hash name      (feed_id, item_key)
```

## State transitions (Feed Ready)

```text
                  fetch OK / 304
         ┌─────────────────────────┐
         ▼                         │
      Ready=True ◄──────────── reconcile success
         │
         │ fetch/parse/SSRF/limit fail
         ▼
      Ready=False ──backoff──► retry ──success──► Ready=True
```

## Validation rules (summary)

- `spec.url` must parse as absolute `http` or `https`.
- Feed name must match hash of normalized URL when created by controller.
- `intervalSeconds` ≥ 60 when set.
- Item HTML must pass sanitizer before INSERT/UPDATE.
- SSRF: resolved IPs must be public unless allow-listed.
