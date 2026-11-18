# Google Reader Protocol Contract (feature 003)

**Audience**: NetNewsWire and Reeder (acceptance clients). Other clients are
best-effort.

**Base URL**: API Service / Ingress URL. Clients append the paths below at the
root **or** under `/api/greader.php` (same handlers).

**Auth model**:
1. User obtains OIDC identity (feature 002) and mints a sync credential
   (`POST /v1/sync-credentials`) — see [openapi-sync-credentials.yaml](./openapi-sync-credentials.yaml).
2. ClientLogin: `Email` = user OIDC email; `Passwd` = sync credential secret.
3. Subsequent calls: `Authorization: GoogleLogin auth=<Auth>` (also accept
   `auth=<email>/<Auth>`).
4. Mutations: obtain edit token, send as `T`.

## Endpoints (required)

### `POST|GET /accounts/ClientLogin`

Form or query: `Email`, `Passwd` (optional `service=reader`, `client`, `output`).

**Success** (`text/plain`):

```text
SID=<id>/<token>
Auth=<id>/<token>

FreshRSS/FeedMe-compatible text body: **only** these two lines (no `LSID`,
no `expires_in`). `<id>` is an alphanumeric login prefix; `<token>` is hex.
Middleware also accepts bare tokens and `email/token` forms.
```

If `output=json`, return an equivalent JSON object clients accept.

**Failure**: non-2xx; no Auth issued (wrong email, bad/revoked secret, missing email on user).

### `GET /reader/api/0/token`

Header: GoogleLogin Auth. Response: `text/plain` body = 57-character edit token.

### `GET /reader/api/0/user-info`

Return JSON user info sufficient for NNW/Reeder (userId, userName/email). Exact
fields follow fixture expectations under `testdata/greader/`.

### `GET /reader/api/0/subscription/list`

JSON subscription list from data-plane subscriptions. Each entry MUST expose a
stable feed stream id usable in edit/stream calls (`feed/<numeric>`). Input may
still use `feed/<url>`; responses use the numeric form. Optional stored `title`
and `website` map to list `title` / `htmlUrl` (hostname / feed URL fallbacks).

### `GET|POST /reader/api/0/subscription/edit`

Params: `ac=subscribe|unsubscribe|edit`, `s=feed/<url>` or `feed/<numeric>`,
optional title `t` and label `a`/`r` (`user/-/label/Name`). Requires valid `T`.
Subscribe ensures Feed; unsubscribe deletes data-plane subscription and may GC
Feed (feature 002 rules). `edit` renames and/or moves folder membership.

### `POST /reader/api/0/subscription/quickadd`

Subscribe by URL when clients use quickadd. Requires valid `T`. Same store /
Feed ensure as native create.

### `GET /reader/api/0/unread-count`

JSON unread counts matching native unread semantics for the Auth user.

### `GET /reader/api/0/stream/contents/{streamId}`

Stream contents for reading-list, starred, or `feed/<numeric>` (URL form also
accepted). Support `n`, `c` (continuation), and exclude-read flags as required
by fixtures. Items only from user’s subscriptions; per-feed streams filter in
the query (continuation stays valid).

### `GET /reader/api/0/stream/items/ids`

Item id listing for streams. `itemRefs[].id` is the **decimal** string of
`items.id` (FreshRSS/FeedMe). Per-feed `s=feed/…` paginates within that feed.

### `GET|POST /reader/api/0/stream/items/contents`

Fetch item bodies by id list.

### `POST /reader/api/0/edit-tag`

Add/remove `user/-/state/com.google/read` and `user/-/state/com.google/starred`
on items. Requires valid `T`. Updates `article_states` only.

### `GET /reader/api/0/tag/list`

Return labels/folders as needed for NNW/Reeder subscription organization.

## Identifiers

| Kind | Format |
|------|--------|
| Feed stream | `feed/<numeric>` (stable hash of normalized URL; `feed/<url>` accepted on input) |
| Reading list | `user/-/state/com.google/reading-list` |
| Starred stream / tag | `user/-/state/com.google/starred` |
| Read tag | `user/-/state/com.google/read` |
| Item (contents) | `tag:google.com,2005:reader/item/<16 lowercase hex>` (encodes `items.id`) |
| Item (itemRefs) | Decimal string of `items.id` |
| Item origin | `origin.streamId` = canonical feed stream id for that subscription |

## Error behavior

- Missing/invalid Auth → `401`
- Expired Auth (TTL or revoke) → `401`
- Missing/invalid `T` on mutation → reject; prefer Reader-compatible error and
  optional `X-Reader-Google-Bad-Token: true`
- Cross-user / unknown item mutations → **success no-op** (no state change; no
  403 that confirms foreign existence)

## Out of scope (unless a fixture proves required)

OPML import/export, mark-all-as-read variants beyond fixture need, preference
APIs, search, comments, and any Google account/IdP integration.
