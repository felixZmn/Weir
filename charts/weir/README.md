# Weir Helm chart (features 001 + 002)

Installs CRDs, operator Deployment, API Deployment/Service, RBAC,
NetworkPolicies (operator + API), PGO `PostgresCluster`, and a post-install
migration Job.

## API auth (feature 002)

Required values:

- `auth.issuer` — OIDC issuer URL (discovery + JWKS)
- `auth.audience` — expected access token `aud`
- `auth.issuerCIDR` — when `networkPolicy.enabled`, HTTPS egress to the issuer
  only (do **not** use open-world `0.0.0.0/0`)

API image defaults to `image.repository`/`image.tag` unless `api.image.*` is set.
The API ServiceAccount may create/get/list/watch/delete Feeds and list
Subscriptions (for GC co-counting with the 001 CR path).

## Database credentials

Crunchy PGO creates Secret `{{database.name}}-pguser-{{database.user}}` (default
`weir-pguser-weir`) with a `uri` key. The operator and migrate Job read
`DATABASE_URL` from that Secret. No External Secrets Operator required for the
in-cluster database.

## Prerequisites

- Kubernetes cluster with PGO installed
- Storage class (default values use `longhorn` — override `database.storageClassName`)
- Operator image published (e.g. via `ko`) and pullable by the cluster

## Install

```bash
helm upgrade --install weir ./charts/weir \
  --namespace weir-test --create-namespace \
  --set image.repository=... \
  --set image.tag=...
```

Never put database passwords or DSNs into git-tracked values files.
