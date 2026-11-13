# Weir Helm chart (minimal, feature 001)

Installs CRDs, operator Deployment, RBAC, NetworkPolicy, PGO `PostgresCluster`,
and a post-install migration Job.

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
