# Quickstart: Google Reader Compatible Sync API

**Feature**: `003-greader-sync-api`  
**Contracts**: [openapi-sync-credentials.yaml](./contracts/openapi-sync-credentials.yaml),
[greader-protocol.md](./contracts/greader-protocol.md)  
**Data model**: [data-model.md](./data-model.md)

Validate after implement that NetNewsWire/Reeder-shaped flows work and that
greader ↔ native state converges.

## Prerequisites

- Feature 002 API deployed (OIDC, data-plane subscriptions, article states)
- Chart migrations include `000003` (sync credential / greader sessions) and
  `000004` (subscription `title` / `website`)
- Ability to obtain an OIDC access token for a user **with email claim**
- API base URL reachable from the test client (cluster Ingress or port-forward)
- Optional lab: NetNewsWire and/or Reeder installs for live SC-002

## Setup

1. Deploy/upgrade chart with existing `auth.*` values (in-cluster discovery
   pattern if public VIP hairpins — see `charts/weir/README.md`).
2. Confirm migrate Job applied `000003` and `000004`.
3. Obtain OIDC access token for subject A (with email).

## Scenario A — Mint sync credential (native API)

```bash
curl -sS -X POST "$API/v1/sync-credentials" \
  -H "Authorization: Bearer $OIDC_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"label":"phone"}'
```

**Expect**: `201` with `id`, `label`, `secret`, `created_at`. Save `secret`
once. `GET /v1/sync-credentials` returns metadata **without** `secret`.

## Scenario B — ClientLogin

```bash
curl -sS -X POST "$API/accounts/ClientLogin" \
  -d "Email=$USER_EMAIL" \
  -d "Passwd=$SYNC_SECRET" \
  -d "service=reader"
```

**Expect**: `text/plain` with `SID=…` and `Auth=…` (`id/hex` form; no `LSID` /
`expires_in` required). Wrong email, wrong secret, or revoked credential →
failure / no Auth. Auth session still expires after 2 weeks server-side.

Export `AUTH` from the response for later calls:
`Authorization: GoogleLogin auth=$AUTH`

## Scenario C — Subscription list + unread (seed via native API)

1. `POST /v1/subscriptions` with a feed URL as user A (OIDC).
2. Ensure articles exist (operator fetch) or insert test items in integration DB.
3. Greader: `GET /reader/api/0/subscription/list` and
   `GET /reader/api/0/unread-count` with Auth header.

**Expect**: Same subscription set and unread totals as native list/filters.

## Scenario D — Edit token + mark read/star + native convergence

```bash
T=$(curl -sS -H "Authorization: GoogleLogin auth=$AUTH" "$API/reader/api/0/token")
# POST /reader/api/0/edit-tag with T, item ids, add read/starred tags
```

**Expect**: Mutation without `T` rejected. With valid `T`, native
`GET /v1/articles` (or article state endpoints) shows the same flags for A.
User B unaffected.

## Scenario E — Stream fetch + continuation

Fetch reading-list or a per-feed stream (`feed/<numeric>` from subscription
list, or `feed/<url>` on input) with `n` small enough to force a continuation;
follow `c` / continuation token once.

**Expect**: Items only from A’s subscriptions; each item `origin.streamId`
matches the subscription’s canonical feed id; second page advances without
breaking the client sync loop (per fixtures). Per-feed pages must not skip
that feed’s older items behind other feeds.
## Scenario F — Subscribe / unsubscribe via greader

1. Obtain fresh `T`.
2. `subscription/edit` or `quickadd` a new URL → native subscription exists;
   one Feed for that URL.
3. Unsubscribe via greader → subscription gone; last subscriber → Feed GC as
   in feature 002.

## Scenario G — Revoke credential

1. `DELETE /v1/sync-credentials/{id}` with OIDC.
2. Reuse old `AUTH` → `401`.
3. ClientLogin with revoked secret → fail.
4. Sibling credential (second mint) still ClientLogin-able.

## Scenario H — Wire fixtures (CI)

SC-002 for CI is satisfied by documented wire fixtures + shape tests (not live
GUI automation):

```bash
go test ./test/api/ -run 'GreaderFixtures' -count=1
```

Fixtures live under `testdata/greader/netnewswire/` and
`testdata/greader/reeder/` covering auth (ClientLogin `SID`+`Auth` only),
`/token` (57-char `T`), subscription list (`feed/<numeric>`), unread-count,
stream contents/ids (origin + decimal `itemRefs`), edit-tag (required `T`),
and unsubscribe — matching
[greader-protocol.md](./contracts/greader-protocol.md).

## Scenario I — Live clients (lab, optional)

**Skip criteria for CI / merge**: Scenario I is optional when Scenario H is
green. Live NetNewsWire + Reeder against cluster Ingress is a release-
confidence lab, not a required CI gate (FR-011 allows fixtures).

**Lab procedure** (when available):
1. Mint sync credential (Scenario A); note email + secret.
2. In NetNewsWire and Reeder, add account pointing at `$API` (or
   `$API/api/greader.php` if the client expects the FreshRSS-style mount).
3. Confirm SC-002 checklist manually: login, list, unread, stream fetch,
   mark-read, mark-starred, unsubscribe.
4. Record pass/fail and any gaps as follow-ups; do not reopen H if only lab
   client quirks remain outside the documented contract.

## Pass criteria

- A–G green in automated or scripted lab runs
- H green in CI (`GreaderFixtures`) — **closes SC-002 for CI**
- I optional for release confidence (skip if H green)
- No password store; secrets never reappear on list
- SC-001: scenarios A–C completable in under 5 minutes in a standard lab
  environment (manual timing check; not a CI assertion)
