# Contract: Restricted chart-run workloads

## In-scope workloads

When the matching chart flags are enabled, these pods in the release namespace MUST pass Kubernetes restricted Pod Security checks:

| Workload | Source | Render-time check | Live check |
|----------|--------|-------------------|------------|
| API | `templates/deployment-api.yaml` | Yes | Yes, pods Ready |
| Operator | `templates/deployment.yaml` | Yes | Yes, pods Ready |
| `weir-migrate` | `templates/migration-job.yaml` | Yes, plus [migrate-job.md](./migrate-job.md) | Yes, Job completes |
| `weir-retire-subscription` | `templates/retire-subscription-crd-job.yaml` | Yes | Yes, Job admitted |
| Postgres instances | PGO from `templates/postgrescluster.yaml` | No: chart renders only the custom resource | Yes, instance pods admitted |

Out of scope: PGO control-plane pods in another namespace; optional PGO backup pods, because the current chart does not configure backups.

## Compliance bars

- Every in-scope pod: Kubernetes restricted Pod Security.
- `weir-migrate` only: the explicit fields in [migrate-job.md](./migrate-job.md).
- API, operator, `weir-retire-subscription`, and Postgres: do not require the migrate field list. Change them only when a restricted check fails.

## Restricted controls evaluated on a pod spec

A pod fails if any of these is true:

- `hostNetwork`, `hostPID`, or `hostIPC` is true
- any container is privileged
- any volume is not one of: configMap, csi, downwardAPI, emptyDir, ephemeral, persistentVolumeClaim, projected, secret
- any container lacks `allowPrivilegeEscalation: false`
- neither the pod nor that container sets `runAsNonRoot: true`
- pod or container `runAsUser` is `0`
- seccomp is unset at both pod level and that container, or is `Unconfined`
- any container does not drop `ALL` capabilities, or adds a capability other than `NET_BIND_SERVICE`

`readOnlyRootFilesystem` is not evaluated as a restricted requirement.

## Namespace admission

On a live cluster, in a namespace labeled `pod-security.kubernetes.io/enforce: restricted`:

1. Fresh install admits every enabled in-scope workload.
2. The migrate Job completes when migration is enabled.
3. Postgres becomes available when the database is enabled.
4. API and operator pods become Ready.
5. A later upgrade repeats admission and migrate completion.
6. A second upgrade still completes when schema objects already exist.

A live namespace without that label MUST still install and upgrade successfully.

Chart render checks support these outcomes. They do not replace the live checks. If no live cluster is available, the live outcomes stay open.

## Release note

The published release that first ships this change MUST include this statement in its notes:

> all chart workloads, including `weir-migrate`, now meet restricted Pod Security
