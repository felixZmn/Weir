# Data Model: Google Reader Compatible Sync API

**Feature**: `003-greader-sync-api` | **Date**: 2026-11-18

Extends feature 002 data plane. Control plane Feeds unchanged. No per-user
state on CRDs.

## Existing entities (unchanged semantics)

- **User** — OIDC `sub`; `email` required for ClientLogin success
- **Subscription**, **Folder**, **Item**, **ArticleState**, **Feed** — as in
  `specs/002-multi-user-api/data-model.md`, plus optional Subscription columns
  below

Greader reads/writes these only; it does not duplicate them.

### Subscription display fields (extends 002)

| Column | Type | Rules |
|--------|------|-------|
| `title` | text | Nullable; greader list/origin title when set |
| `website` | text | Nullable; greader `htmlUrl` when set; else feed URL |

Migration: `000004_subscription_title_website` (+ down) in `db/migrations` and
`charts/weir/migrations`.

## New entities

### SyncCredential (PostgreSQL) — table `sync_credentials`

Delegated secret for greader ClientLogin password field.

| Column | Type | Rules |
|--------|------|-------|
| `id` | UUID | Surrogate PK; returned in list/mint metadata |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `label` | text | Nullable; optional human label |
| `secret_hash` | bytea | Argon2id hash of plaintext secret; never store plaintext |
| `prefix` | text | Short public prefix of secret for support UX (optional) |
| `created_at` | timestamptz | |
| `revoked_at` | timestamptz | Nullable; set on revoke |

**Constraints**: Index on `(user_id)`; index on active credentials for lookup
by user during ClientLogin (verify hash among user’s non-revoked rows).

**Lifecycle**:
1. Mint (OIDC) → generate secret, store hash, return `{id,label,secret,created_at}` once.
2. List → metadata only (`id`, `label`, `created_at`, `revoked_at`); no secret.
3. Revoke → set `revoked_at`; cascade-invalidate sessions (and edit tokens) for
   this credential.
4. No automatic expiry.

**Validation**: Label trimmed; empty label → NULL. Multiple active rows per
user allowed.

### GreaderSession (PostgreSQL) — table `greader_sessions`

Auth material after ClientLogin (`Authorization: GoogleLogin auth=…`).

| Column | Type | Rules |
|--------|------|-------|
| `id` | UUID | Surrogate PK |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `credential_id` | UUID | FK → `sync_credentials.id` ON DELETE CASCADE |
| `auth_token_hash` | bytea | **Required**: argon2id (or same helper as sync secrets) hash of the Auth string; plaintext Auth never stored |
| `auth_token_prefix` | text | **Required**: short public prefix of Auth for candidate lookup before hash verify |
| `created_at` | timestamptz | |
| `expires_at` | timestamptz | `created_at + 604800 seconds` |
| `revoked_at` | timestamptz | Nullable; set when parent credential revoked |

**Storage decision**: Hash-at-rest + prefix lookup only (no plaintext Auth column).

**Lifecycle**: Create on ClientLogin; reject when `now >= expires_at` or
`revoked_at` set or parent credential revoked; parent revoke sets
`revoked_at` on all child sessions immediately.

### EditToken (PostgreSQL) — table `greader_edit_tokens`

Short-lived mutation token (`T` parameter).

| Column | Type | Rules |
|--------|------|-------|
| `id` | UUID | Surrogate PK |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `session_id` | UUID | FK → `greader_sessions.id` ON DELETE CASCADE |
| `token_hash` | bytea | Hash of 57-char token |
| `created_at` | timestamptz | |
| `expires_at` | timestamptz | Default now + 30 minutes |

**Lifecycle**: Issued by `GET /reader/api/0/token` for a valid Auth session;
consumed/validated on mutations (may allow reuse until expiry — original
Reader reused tokens within window). Delete or ignore after expiry. Session
or credential revoke invalidates outstanding edit tokens for that session.

## Identifier mapping (protocol ↔ data plane)

| Greader concept | Mapping |
|-----------------|---------|
| ClientLogin Email | `users.email` (case-insensitive match) |
| ClientLogin Passwd | SyncCredential plaintext (hash verify) |
| `Auth` | GreaderSession |
| `T` | EditToken |
| Subscription stream `feed/<numeric>` | Stable hash of normalized `subscriptions.url`; `feed/<url>` accepted on input |
| Item `tag:google.com,2005:reader/item/<hex>` | `items.id` (stream `itemRefs` also expose decimal id for FreshRSS/FeedMe) |
| Item `origin.streamId` | Same canonical `feed/<numeric>` as subscription list for that feed |
| Read/star | `article_states.read` / `article_states.starred` |
| Labels/folders | `folders` (+ subscription `folder_id`); greader `a`/`r` on edit |
| List `title` / `htmlUrl` | `subscriptions.title` / `website` with hostname / URL fallbacks |

## State transitions (auth)

```text
[OIDC user] --mint--> SyncCredential(active)
SyncCredential(active) --ClientLogin(email+secret)--> GreaderSession(active, +2w)
GreaderSession --GET /token--> EditToken(+30m)
SyncCredential --revoke--> SyncCredential(revoked) + sessions revoked + edit tokens dead
GreaderSession --TTL--> expired (401 → re-ClientLogin)
```

## Migration

1. `000003_create_sync_credentials_greader_auth.up.sql` (+ down) — sync
   credentials, sessions, edit tokens.
2. `000004_subscription_title_website.up.sql` (+ down) — `title` / `website`
   on `subscriptions`.

Both mirrored under `charts/weir/migrations` and applied by the migrate Job.
