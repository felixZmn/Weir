# Quickstart Validation: Identity and Multi-User API

**Feature**: `002-multi-user-api` | **Date**: 2026-11-18

End-to-end checks that prove OIDC auth, data-plane subscriptions, isolation,
and Feed ensure/GC via the API. Field semantics:
[data-model.md](./data-model.md). HTTP contract:
[contracts/openapi.yaml](./contracts/openapi.yaml). Implementation steps live
in `tasks.md` (after `/speckit-tasks`).

## Prerequisites

- Kubernetes cluster with feature 001 chart installable (operator + PGO)
- Generic OIDC issuer reachable from API pods. Chart values: `auth.issuer`,
  `auth.audience`. If pods cannot reach the public issuer VIP (hairpin), set
  `auth.discoveryURL` + `auth.rewriteBase` to the in-cluster IdP Service (see
  `charts/weir/README.md`)
- `helm`, `kubectl`, `ko`, registry access
- Ability to obtain access tokens for two distinct subjects (`sub` A and B)
  with matching audience (e.g. public client + PKCE via `hack/pkce-login.py`)

## Setup

1. Build/publish operator and API images with `ko`.
2. Install/upgrade the chart with API enabled and NetworkPolicy on:

   ```bash
   helm upgrade --install weir ./charts/weir \
     --namespace weir --create-namespace \
     -f values-for-your-cluster.yaml
   ```

   Values must set `auth.issuer` / `auth.audience` and must not embed raw
   secrets in git-tracked files.

3. Wait for operator, API, PostgresCluster, and migration Job readiness.
4. Confirm API NetworkPolicy has **no** general internet egress and **does**
   allow the issuer host (plus DNS/Postgres/Kubernetes API as designed).

## Scenario A — Login provisions empty workspace (P1)

Obtain a valid access token for subject A. Call:

```bash
curl -sS -H "Authorization: Bearer $TOKEN_A" \
  https://<api-host>/v1/me
```

**Expect**: 200; user bound to A’s `sub`; subscription/folder counts 0.
Repeat with same token → same user id (no duplicate). Missing/expired token →
**401**. Token with wrong `aud` → **401**.

## Scenario B — Subscribe shares one Feed (P1)

```bash
curl -sS -X POST -H "Authorization: Bearer $TOKEN_A" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://hnrss.org/frontpage"}' \
  https://<api-host>/v1/subscriptions
```

**Expect**: 201/200 with subscription id; exactly one Feed for that URL
(`kubectl -n weir get feeds`). Repeat with `TOKEN_B` same URL → still one
Feed; two data-plane subscriptions. Concurrent A+B on a fresh URL → still
exactly one Feed.

## Scenario C — Private read/star + isolation (P1)

With A and B both subscribed and items present:

1. A lists `/v1/articles` (no filters) → sees articles newest-first with A’s
   flags.
2. A `PATCH /v1/articles/{id}/state` `{"read":true,"starred":true}`.
3. B lists articles → same bodies, B still unread/unstarred.
4. A requests B’s subscription id → **404** (not 403).

## Scenario D — Folders (P2)

A creates a folder, patches a subscription with `folderId`, lists folders.
B using A’s folder id → **404**. Delete folder → subscription `folderId`
null (unfiled).

## Scenario E — Unsubscribe and Feed GC (P2)

Two subscribers to U; A deletes subscription → Feed remains. B deletes →
Feed removed after cleanup; items for that feed gone; fetching stops.
Delete of non-owned id → **404**, no side effects.

## Scenario F — Automated integration suite

Run the API integration suite (ephemeral Postgres + generic OIDC container)
from the repo test target documented in `tasks.md`.

**Expect**: Auth 401 matrix, isolation negatives, idempotent subscribe,
default article list + filters, and zero IdP-product test doubles in app code.

## Notes

- Interactive IdP login is client-side; this quickstart assumes tokens already
  issued for test subjects.
- Operator still owns fetching; API must not require general internet egress
  to pass Scenario A–E.
