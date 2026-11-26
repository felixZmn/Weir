# Data Model: Show Feed Icons

**Feature**: `007-show-feed-icons` | **Date**: 2026-11-26

Rules for the picture stored per feed address. Collection order is
[contracts/collection.md](./contracts/collection.md). HTTP is
[contracts/openapi-icon.yaml](./contracts/openapi-icon.yaml).

No Feed CRD change. No change to `items`, `subscriptions`, `article_states`,
or OPML columns. `iconHash` is derived at read time.

## feed_icons (PostgreSQL, new)

One row per feed. `feed_id` is the same value `items.feed_id` already uses:
`{namespace}/{feed name}`. The feed name is `urlhash.Name` of the normalized
feed address.

| Column | Type | Rules |
|--------|------|-------|
| `feed_id` | `TEXT PRIMARY KEY` | Set by the operator. Not a user id. |
| `content` | `BYTEA` NULL | The stored picture. NULL when no usable picture has been stored. Absent or longer than 1,000,000 bytes is never written. |
| `media_type` | `TEXT` NULL | `image/png`, `image/jpeg`, `image/gif`, `image/webp`, `image/x-icon`, or `image/svg+xml`. NULL exactly when `content` is NULL. |
| `source_kind` | `TEXT` NULL | `feed-icon`, `feed-logo`, `site-favicon`, or `host-favicon`. NULL exactly when `content` is NULL. |
| `source_url` | `TEXT` NULL | Absolute URL that produced `content`, or NULL when the picture was embedded in the document or when `content` is NULL. |
| `content_sha256` | `TEXT` NULL | Lowercase hex SHA-256 of `content`. NULL exactly when `content` is NULL. This is the `iconHash` value. |
| `website_url` | `TEXT` NULL | Website named by the last full document, after resolution. NULL when that document named none. |
| `candidates` | `JSONB NOT NULL` | Ordered candidate list from the last full document. Default `[]`. |
| `updated_at` | `TIMESTAMPTZ NOT NULL` | Set on every write. |

Checks:

- `content`, `media_type`, `source_kind`, and `content_sha256` are all NULL
  or all set.
- `octet_length(content)` is NULL or at most 1,000,000.
- `source_kind`, when set, is one of the four values above.
- `media_type`, when set, is one of the six values above.

`candidates` is a JSON array. Each element is one of:

| Shape | Meaning |
|-------|---------|
| `{"kind":"<source_kind>","url":"https://..."}` | Fetch this absolute http(s) URL. |
| `{"kind":"feed-icon","embedded":true}` or `{"kind":"feed-logo","embedded":true}` | The picture was inside the document. It is not fetched again on a not-modified check. |

Kinds in the array use the same four names as `source_kind`. Favicon
candidates are URLs only.

### Writes

| Event | Row |
|-------|-----|
| Full document parsed, a candidate is usable | Insert or replace `content` and its type, kind, URL, and hash when the hash differs. Replace `website_url` and `candidates`. |
| Full document parsed, no candidate is usable, a picture is already stored | Keep `content` and its type, kind, URL, and hash. Replace `website_url` and `candidates`. |
| Full document parsed, no candidate is usable, nothing is stored | Upsert NULL content fields, the new `website_url`, and the new `candidates`. |
| Not-modified check | Replay URL candidates as in [collection.md](./contracts/collection.md). Do not clear a stored picture when replay fails. |
| Article check failed or the document could not be parsed | Do not write this row. |
| Feed finalizer | `DELETE` the row for that `feed_id`, in addition to the existing item delete. |

A hash that is unchanged does not rewrite `content`. `updated_at` still
moves when `candidates` or `website_url` change.

## Subscription JSON (derived)

`GET`, `POST`, and `PATCH` of `/v1/subscriptions`, and `GET` of one
subscription, add:

| Field | Rule |
|-------|------|
| `iconHash` | `content_sha256` for `feed_id = {api namespace}/{feedName}`, when `content` is not NULL. Omitted otherwise. |

The join key uses the API's configured namespace plus `subscriptions.feed_name`.
That is the same pair the operator writes. No new column on `subscriptions`.

## Article JSON (derived)

`GET /v1/articles` and `GET /v1/articles/{id}` add:

| Field | Rule |
|-------|------|
| `iconHash` | The same hash as the article's `feedId`, omitted when that feed has no stored picture. |

`feedId` stays `{namespace}/{feed name}`. Clients that ignore `iconHash`
still parse the article.

## Removed with the feed

The feed finalizer deletes `items` and `feed_icons` for that `feed_id`.
Unsubscribing the last follower deletes the Feed, which runs the finalizer.
A later subscribe creates a new row on the next successful check. Other
followers of a feed that still exists keep the row.
