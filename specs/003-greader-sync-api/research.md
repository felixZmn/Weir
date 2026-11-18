# Research: Google Reader Compatible Sync API

**Feature**: `003-greader-sync-api` | **Date**: 2026-11-18

Clarifications already fixed lifecycle and acceptance clients. This document
locks implementation choices for the protocol façade.

## 1. Sync credentials vs constitution “no passwords”

**Decision**: Store only a salted hash (argon2id) of a high-entropy random
secret minted after OIDC auth. Plaintext returned once. ClientLogin password
field = that secret; never the user’s IdP password. No local account table.

**Rationale**: Spec FR-002/003; constitution IX forbids password storage and
local accounts, not post-OIDC API tokens.

**Alternatives considered**:
- Store plaintext secrets — unnecessary breach amplification.
- Accept OIDC access token as ClientLogin password — tokens expire (~minutes);
  clients expect long-lived “API password”; conflicts with clarify (dedicated
  sync credentials, no auto-expiry until revoke).
- Local username/password accounts — forbidden by constitution.

## 2. ClientLogin username = OIDC email

**Decision**: Compare ClientLogin `Email` to stored OIDC email with
`strings.EqualFold` (v1). Lookup user via `GetByEmail` then verify sync
credential belongs to that user. Missing email on user → fail. NFC beyond
`EqualFold` is not required in v1.

**Rationale**: Clarify Q on username; FR-002a.

**Alternatives considered**:
- Username ignored — rejected in clarify.
- Opaque user id as username — worse UX for phone clients expecting email.

## 3. Auth session (GoogleLogin auth=)

**Decision**: On ClientLogin success, generate an opaque random Auth string;
persist only `auth_token_hash` + `auth_token_prefix` on `greader_sessions`
(FK to `sync_credentials` and `users`), `expires_at = now + 604800s`. Return
plaintext Auth once in the ClientLogin body as **exactly** `SID=` + `Auth=`
lines in `id/hex` form (FreshRSS/FeedMe). Do **not** emit `LSID` or
`expires_in` in the default text body (session TTL is still 604800s).
Subsequent requests require `Authorization: GoogleLogin auth=<Auth>` (also
accept `auth=<email>/<Auth>`; identity from Auth prefix+hash verify). Reject
if session expired, missing, or parent credential revoked.

**Rationale**: Original ClientLogin / Reader Auth lifetime (clarify); FeedMe’s
Ktor parser failed when extra lines/`LSID` were present; NNW still parses
`Auth=`; revoke-cascades require DB linkage; hash-at-rest matches sync
credential handling.

**Alternatives considered**:
- Store plaintext Auth in DB — simpler lookup; rejected for breach blast radius.
- Stateless signed JWT as Auth — harder to revoke immediately with parent
  credential without denylist; DB sessions match FR-005.
- Permanent Auth until revoke only — diverges from original 2-week TTL.

## 4. Edit tokens (`T`)

**Decision**: `GET /reader/api/0/token` returns a cryptographically random
token padded/truncated to **57 characters** (FreshRSS/NNW expectation). Persist
with `expires_at` default **30 minutes**. Mutations require matching valid
non-expired `T` for the same user/session. Invalid/missing → reject without
applying changes. Optional response header `X-Reader-Google-Bad-Token: true`
on bad token (common client hint).

**Rationale**: Clarify requires real tokens; NNW and Reeder call `/token`
before edits; 57-char length is a known client assumption.

**Alternatives considered**:
- Stub `/token` without enforcing `T` — rejected in clarify.
- Same string as Auth — weaker CSRF-style separation from original model.

## 5. URL mount and path surface

**Decision**: Dual-mount the same handlers at API root **and** under
`/api/greader.php` (FR-001d). Paths:

| Path | Role |
|------|------|
| `POST/GET /accounts/ClientLogin` | Auth exchange |
| `GET /reader/api/0/token` | Edit token |
| `GET /reader/api/0/user-info` | Minimal user info |
| `GET /reader/api/0/subscription/list` | Subscriptions |
| `GET\|POST /reader/api/0/subscription/edit` | subscribe / unsubscribe / **edit** (title + label) |
| `POST /reader/api/0/subscription/quickadd` | Subscribe by URL |
| `GET /reader/api/0/unread-count` | Unread counts |
| `GET /reader/api/0/stream/contents` and `…/contents/*` | Stream fetch (`?s=` and path) |
| `GET /reader/api/0/stream/items/ids` | Item id lists |
| `GET\|POST /reader/api/0/stream/items/contents` | Item bodies by id |
| `POST /reader/api/0/edit-tag` | Read/star mutations |
| `GET /reader/api/0/tag/list` | Folders as labels |

Native OIDC routes remain under `/v1/*`.

**Rationale**: NNW uses root; FreshRSS-oriented clients (FeedMe) use
`/api/greader.php`. BazQux/FeedMe also use bare `stream/contents?s=`.

**Alternatives considered**:
- Root only — breaks FreshRSS-mode clients.
- PHP prefix only — breaks NNW default config.

## 6. Stream and item identifiers

**Decision**:
- Feed stream id: `feed/<numeric>` = stable positive int64 from SHA-256 of
  normalized URL. Accept `feed/<url>` (and collapsed `https:/`) on input;
  always emit numeric in list / unread / origin / stream response `id`.
- Reading list / starred / read tags: classic `user/-/state/com.google/…`.
- Item id in contents: `tag:google.com,2005:reader/item/<16-hex>` (big-endian
  `items.id`).
- `itemRefs[].id`: **decimal** string of `items.id` (FreshRSS/FeedMe).
- Item `origin.streamId`: canonical feed id for that article’s subscription
  (never reading-list when a subscription maps).
- Per-feed streams: `ListArticlesOpts.FeedName` in SQL so `n`/`c` paginate
  within that feed only.

**Rationale**: Spec FR-001b/c; URL-form response ids left FeedMe feeds empty;
post-limit filter broke multi-feed pagination.

**Alternatives considered**:
- Always `feed/<url>` — matches original Google Reader; rejected after client
  binding failures (FreshRSS/Miniflux/FeedMe expect numeric).
- Opaque random item tags — unstable unless persisted.

## 7. Subscription title / website

**Decision**: Optional `subscriptions.title` and `subscriptions.website`
(migration `000004`). List/origin use them for `title` / `htmlUrl` with
hostname / feed-URL fallbacks. Set via subscribe `t=` or `ac=edit`; folder via
`a=`/`r=` labels (`EnsureFolderByName`).

**Rationale**: Spec FR-008 / US2–US5; hostname-only titles were weak UX.

**Alternatives considered**:
- No stored title — always hostname; rejected in backfill.
- OPML as only bulk title source — out of scope.

## 8. Single source of truth

**Decision**: Greader handlers call the same `store` methods as `/v1`
subscriptions and article_states (or thin wrappers). No parallel
`greader_article_states` table. Subscribe/unsubscribe invokes existing Feed
bridge ensure/GC.

**Rationale**: Spec FR-008/009; SC-003.

**Alternatives considered**:
- Shadow greader-only tables — guarantees divergence; rejected by spec.

## 9. Acceptance testing strategy

**Decision**:
1. **CI**: HTTP wire fixtures under `testdata/greader/{netnewswire,reeder}/`
   (T061–T063); assert shapes for auth, list, unread, stream, edit-tag,
   unsubscribe against current contract via `TestGreaderFixtures*`.
2. **Integration**: Go tests drive ClientLogin → token → mutations → assert
   native `/v1` reads agree (and reverse); per-feed pagination; missing `T`.
3. **Lab (quickstart)**: Optional live NetNewsWire + Reeder against cluster
   Ingress; record pass/fail for SC-002 when available.

**Rationale**: FR-011 allows live or documented wire behavior; CI must not
depend on proprietary GUI automation.

**Alternatives considered**:
- Live clients only in CI — brittle/non-headless.
- Skip named clients — rejected by clarify.
