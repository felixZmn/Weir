# Data Model: Identity and Multi-User API

**Feature**: `002-multi-user-api` | **Date**: 2026-11-18

Control plane = shared Feed CRs (feature 001). Data plane = PostgreSQL for
users, per-user subscriptions, folders, article states, and shared items.

## Entities

### User (PostgreSQL)

Provisioned from OIDC `sub` on first successful authentication.

| Column | Type | Rules |
|--------|------|-------|
| `id` | UUID | Surrogate PK |
| `oidc_sub` | text | Required; UNIQUE; JWT `sub` |
| `email` | text | Nullable; from standard claim when present |
| `created_at` | timestamptz | Set on insert |
| `updated_at` | timestamptz | Bumped on touch |

**Lifecycle**: Insert on first valid token with `sub`; subsequent requests load
by `oidc_sub` (no duplicates).

**Authorization key**: All per-user queries filter by `users.id` derived from
token `sub`.

### Subscription (PostgreSQL) — human source of truth

Per-user interest in a feed URL. Drives Feed ensure/GC together with any
remaining Subscription CRs (001 kubectl path).

| Column | Type | Rules |
|--------|------|-------|
| `id` | UUID | Surrogate PK |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `url` | text | Caller-supplied absolute http(s) URL |
| `normalized_url` | text | Same normalization as 001 `urlhash` |
| `feed_name` | text | Deterministic Feed object name |
| `folder_id` | UUID | Nullable FK → `folders.id`; ON DELETE SET NULL |
| `created_at` | timestamptz | Set on insert |

**Constraints**: `UNIQUE (user_id, normalized_url)`; index on
`(normalized_url)` for subscriber counts / GC; index on `(user_id)`.

**Validation**: Absolute `http`/`https` URL; reject invalid → 4xx, no Feed
ensure.

**Lifecycle**:
1. Create → upsert/idempotent return existing for same user+URL; ensure Feed CR.
2. Assign folder → set/clear `folder_id` (must own folder).
3. Delete → remove row; if no PG rows and no Subscription CRs for
   `normalized_url`, delete Feed CR.

### Folder (PostgreSQL)

Flat per-user grouping of subscriptions.

| Column | Type | Rules |
|--------|------|-------|
| `id` | UUID | Surrogate PK |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `name` | text | Required; non-empty; trimmed |
| `created_at` | timestamptz | |
| `updated_at` | timestamptz | |

**Constraints**: Recommended `UNIQUE (user_id, name)`; index on `(user_id)`.

**Lifecycle**: Create/rename/list/delete. Delete folder → subscriptions
`folder_id` set NULL (unfiled). No nesting.

### Item (PostgreSQL) — shared (from 001)

Unchanged schema (`items`). Visible to a user only if they have a subscription
whose `feed_name` / feed identity matches `items.feed_id`.

### ArticleState (PostgreSQL)

Per-user read/star flags for a shared item.

| Column | Type | Rules |
|--------|------|-------|
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `item_id` | bigint | FK → `items.id` ON DELETE CASCADE |
| `read` | boolean | NOT NULL DEFAULT false |
| `starred` | boolean | NOT NULL DEFAULT false |
| `updated_at` | timestamptz | |

**Constraints**: `PRIMARY KEY (user_id, item_id)`.

**Lifecycle**: Upsert on mark read/unread/star/unstar. Absence of row ≡
unread and unstarred. Mutating never changes `items` body columns.

### Feed (CRD) — shared control plane

Same as feature 001. Not a store of per-user subscription rows or read state.

**Subscriber condition (002)**: Feed may be GC’d when
`count(PG subscriptions for normalized_url) + count(Subscription CRs for
normalized_url) == 0`.

## Relationships (overview)

```text
User ──┬── Subscription* ──ensures──► Feed ──stores──► Item*
       ├── Folder*
       └── ArticleState* ─────────────► Item
```

## Isolation rules

- Every list/get/mutate for Subscription, Folder, ArticleState is scoped by
  `user_id` of the authenticated principal.
- Foreign id → HTTP 404 (never 403).
- Article list joins `items` to caller’s subscriptions only; left-join
  `article_states` for flags (default false/false).

## Article list query semantics

| Mode | Behavior |
|------|----------|
| Default | All items for subscribed feeds; `published_at DESC NULLS LAST`, `id DESC` |
| `unread=true` | Exclude items with `article_states.read = true` |
| `starred=true` | Only items with `article_states.starred = true` |
| Pagination | `limit` (default 50, max 100) + opaque `cursor` |

## State transitions (subscription ↔ Feed)

```text
subscribe (user, url)
  → insert subscription (idempotent)
  → ensure Feed(urlhash)

unsubscribe (user, subscription_id)
  → delete subscription if owned else 404
  → if no PG+CR subscribers for normalized_url
       → delete Feed → finalizer deletes items
```
