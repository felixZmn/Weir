# Weir Helm chart (features 001 + 002 + 003)

Installs CRDs, operator Deployment, API Deployment/Service, RBAC,
NetworkPolicies (operator + API), PGO `PostgresCluster`, and a post-install
migration Job.

Published versions are installed from `oci://ghcr.io/felixzmn/weir/charts/weir`
at a chart version. Those packages pin `image.digest` and `api.image.digest`,
so the install does not set image tags. A checkout of this directory still
renders `repository:tag` while `digest` is empty. The migration image stays
the chart's `postgres:16-alpine` helper. See the repository README for the
release marks and the cosign identity.

## API auth (feature 002)

Required values:

- `auth.issuer` — OIDC issuer URL (must match token `iss`; used for audience/JWKS validation semantics)
- `auth.audience` — expected access token `aud`
- `auth.issuerCIDR` / `auth.issuerCIDRs` — when `networkPolicy.enabled`, allow egress to
  the issuer path only (do **not** use open-world `0.0.0.0/0`)

### In-cluster IdP (recommended when the public VIP hairpins)

Pods calling the cluster’s own public Ingress IP for an external IdP often
fail (`connection refused` / hairpin NAT). Prefer discovering and fetching JWKS
over the in-cluster Service while keeping `auth.issuer` as the public issuer
string so token `iss` still matches:

```yaml
auth:
  issuer: https://idp.example.com/application/o/weir/
  audience: <client-id>
  discoveryURL: http://idp.idp.svc.cluster.local/application/o/weir/
  rewriteBase: http://idp.idp.svc.cluster.local
  issuerCIDRs:
    - <idp-Service-ClusterIP>/32   # API NetworkPolicy egress to IdP HTTP
```

- `discoveryURL` — where the API loads OIDC discovery (HTTP to the Service is fine)
- `rewriteBase` — rewrites later HTTPS JWKS fetches aimed at the public issuer host
  onto this HTTP Service base

API image defaults to `image.repository`/`image.tag` unless `api.image.*` is set.
The API ServiceAccount may create, get, list, watch, and delete Feeds. A
follow in the library keeps a Feed, and the last follow for an address
deletes it. Upgrades run a Job that deletes the retired Subscription
custom resource definition after the operator is ready. Feed ensure and
delete failures are returned to the client as `5xx`.

## Google Reader sync (feature 003)

Point NetNewsWire/Reeder at the API Service/Ingress base URL. Users must have an
OIDC email claim. After OIDC login, mint a sync credential:

`POST /v1/sync-credentials` (Bearer access token) — plaintext secret returned
**once** (delegated API token, not a local account password). ClientLogin:
`Email` = OIDC email, `Passwd` = sync secret. Revoke via
`DELETE /v1/sync-credentials/{id}` (invalidates derived Auth sessions).

Migration `000003` adds sync credential / greader session tables.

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
