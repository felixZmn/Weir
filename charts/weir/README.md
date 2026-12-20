# Weir Helm chart

Installs CRDs, operator Deployment, API Deployment/Service, RBAC,
NetworkPolicies (operator + API), PGO `PostgresCluster`, and a post-install
migration Job.

Published versions are installed from `oci://ghcr.io/felixzmn/weir/charts/weir`
at a chart version `X.Y.Z`. Each published chart sets its `appVersion` to `X.Y.Z`,
and an empty `image.tag` or `api.image.tag` means the `appVersion`, so a
published chart pulls `ghcr.io/felixzmn/weir/operator:X.Y.Z` and
`ghcr.io/felixzmn/weir/api:X.Y.Z` without any image value. `image.tag`,
`api.image.tag`, and the `digest` fields are overrides; a digest wins over a
tag. The API image no longer follows `image.tag`: set `api.image.tag` for it.
A checkout of this directory carries the placeholder `appVersion` `0.0.0-dev`,
so it renders `…:0.0.0-dev` until you set a tag. The default migrate helper is
`postgres:18-alpine`. All chart workloads, including `weir-migrate`, now meet
restricted Pod Security, so a namespace may set
`pod-security.kubernetes.io/enforce: restricted`. See the repository README for
the release rules and the cosign identity.

## API auth

Required values:

- `auth.issuer` — OIDC issuer URL (must match token `iss`; used for audience/JWKS validation semantics)
- `auth.audience` — expected access token `aud`
- `auth.issuerCIDR` / `auth.issuerCIDRs` — when `networkPolicy.enabled`, allow egress to
  the issuer path only (do **not** use open-world `0.0.0.0/0`)
- `auth.issuerEgress` — when `networkPolicy.enabled`, allow API egress to a gateway
  that fronts the public issuer. Include the ports that remain after DNAT.

### Public issuer through a gateway

Keep `auth.issuer` as the public issuer URL and leave `discoveryURL` and
`rewriteBase` empty. The API then loads discovery and JWKS over HTTPS from that
issuer. If NetworkPolicy is enabled, allow the gateway pods and the ports that
kube-proxy uses after DNAT:

```yaml
auth:
  issuer: https://idp.example.com/application/o/weir/
  audience: <client-id>
  issuerEgress:
    - namespace: gateway
      podSelector:
        app.kubernetes.io/name: gateway
      ports: [80, 443, 10080, 10443]
```

### In-cluster IdP (when the public path is unavailable)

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

The API image defaults to `ghcr.io/felixzmn/weir/api` at the chart `appVersion`.
An empty `api.image.repository` falls back to `image.repository`.
The API ServiceAccount may create, get, list, watch, and delete Feeds. A
follow in the library keeps a Feed, and the last follow for an address
deletes it. Upgrades run a Job that deletes the retired Subscription
custom resource definition after the operator is ready. Feed ensure and
delete failures are returned to the client as `5xx`.

## Google Reader sync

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
- Images the cluster can pull. Published images are private, so the cluster needs
  a pull secret (the chart uses `regcred` by default)

## Install

Install a published version from the registry. Do not set `image.tag` or
`api.image.tag` for that chart:

```bash
helm upgrade --install weir oci://ghcr.io/felixzmn/weir/charts/weir \
  --version <version> \
  --namespace weir --create-namespace \
  --set auth.issuer=https://idp.example.com/application/o/weir/ \
  --set auth.audience=<client-id>
```

A checkout of this directory has the placeholder version `0.0.0-dev`, so set
`image.tag` and `api.image.tag` to select a locally built image:

```bash
helm upgrade --install weir ./charts/weir \
  --namespace weir --create-namespace \
  --set image.tag=<tag> \
  --set api.image.tag=<tag> \
  --set auth.issuer=https://idp.example.com/application/o/weir/ \
  --set auth.audience=<client-id>
```

Never put database passwords or DSNs into git-tracked values files.
