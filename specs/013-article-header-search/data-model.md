# Data Model: Article Header Search

**Feature**: `013-article-header-search` | **Date**: 2026-12-10

No new tables or columns. Search reuses existing article rows and the
reader’s navigation selection.

## Entities

### Article (existing)

Stored in `items` (shared feed content) with per-user flags in
`article_states`.

| Field | Source | Role in search |
|-------|--------|----------------|
| `id` | `items.id` | Stable article identity; open article stays keyed by this id |
| `title` | `items.title` | Matched by `q` (case-insensitive substring) |
| `content_html` | `items.content_html` | Matched by `q` as the saved body |
| `feed_id` / subscription | join to caller’s `subscriptions` | Scope and ownership |
| `folder_id` | `subscriptions.folder_id` | Folder scope |
| `read` / `starred` | `article_states` | Unread / Starred library views |
| `published_at` | `items.published_at` | Existing newest-first order and cursor |

### Search Scope (derived, not stored)

The currently selected navigation context from the reader URL.

| Scope kind | Selection signals | Articles included |
|------------|-------------------|-------------------|
| Folder | `folder` set | Items for subscriptions in that folder owned by the caller |
| Feed | `feed` set (`subscriptionId`) | Items for that subscription only |
| All | no feed/folder; view `all` | All items for the caller’s subscriptions |
| Unread | mode `unread` | Caller articles with `read = false` (and feed/folder if set) |
| Starred | mode `starred` | Caller articles with `starred = true` (and feed/folder if set) |

Folder and feed remain mutually exclusive. Unread and starred continue to
combine with AND on the API if both were sent; the reader still sends at
most one via `activeMode`.

### Search Query (client + API request)

| Attribute | Rule |
|-----------|------|
| Raw input | What the user typed in the header field |
| Effective `q` | Trimmed; empty or whitespace-only → omit filter |
| Max length | 200 characters; longer → 400 |
| Wildcards | User `%` and `_` are escaped before `ILIKE` |
| Lifetime | Lives in shell React state for the session view; not persisted; not in the URL |
| Re-apply | Same effective `q` is sent again when scope (selection) changes |

### Article Match (result row)

An article that:

1. Belongs to the caller (subscription join),
2. Passes the current scope filters, and
3. Has `title` or `content_html` containing the effective `q`
   (case-insensitive substring).

Match rows use the same JSON shape as today’s list items. Ordering stays
`published_at DESC NULLS LAST, id DESC`. Cursor pagination applies inside
the matched set.

## Validation rules

- `q` optional; when present after trim, must be 1–200 characters.
- `subscriptionId` / `folderId` / `unread` / `starred` / `limit` /
  `cursor` rules unchanged from the reader list contract.
- Search never returns another user’s articles (existing join remains
  mandatory).
- Clearing `q` restores the unfiltered scoped list (same endpoint without
  the text predicate).

## State transitions

```text
[no q] --type (debounced)--> [q active, list = matches]
[q active] --edit q--> [q active, list refreshed]
[q active] --clear / delete all--> [no q, unfiltered scoped list]
[q active] --change folder/feed/view--> [same q, new scope]
[q active] --Escape (focused)--> [q still active, field blurred]
[open article] --q excludes it--> [article stays open; may be absent from list]
```

## Persistence

| Concern | Store |
|---------|-------|
| Article text | PostgreSQL `items` (unchanged) |
| Selection scope | URL query (unchanged) |
| Typed search string | In-memory React state only |
| Indexes | None required for v1; trigram / FTS deferred if latency fails |

## Out of scope for the model

- Saved searches, search history
- Ranking scores or highlight snippets
- Plain-text body column
- Searching folder names or feed titles
