# Contract: `weir-migrate` Job

Rendered by `helm template` when `migration.enabled` is true. Omitted when that flag is false.

## Identity and hooks

| Item | Value |
|------|-------|
| Kind | `Job` |
| Name | `{fullname}-migrate` (`weir-migrate` with default names) |
| `helm.sh/hook` | `post-install,post-upgrade` |
| `helm.sh/hook-weight` | `"5"` |
| `helm.sh/hook-delete-policy` | `before-hook-creation,hook-succeeded` |
| Image | `{migration.image.repository}:{migration.image.tag}` (`postgres:18-alpine` by default) |

## Runtime behavior that must stay

1. Wait until `DATABASE_URL` is set and `psql "$DATABASE_URL" -c 'SELECT 1'` succeeds.
2. Apply the existing SQL files, in order, with `psql -v ON_ERROR_STOP=1 -f`.
3. Read `DATABASE_URL` from Secret `{dbSecretName}` key `uri`.
4. Mount ConfigMap `{fullname}-migrations` read-only at `/migrations`.
5. Keep the current `backoffLimit` and `restartPolicy: OnFailure`.
6. If the Job fails for a database or SQL reason, Helm still treats the hook as failed. Proof is the rendered Job: delete policy `before-hook-creation,hook-succeeded`, and no annotation that continues the release after a failed hook. A live induced migrate failure is not required.

SQL files remain the chart `migrations/*.up.sql` set. A second upgrade must succeed when those objects already exist. The chart database version stays `16`; `psql` from `postgres:18-alpine` applies those files against that server.

## Required security context

Pod:

```yaml
securityContext:
  runAsNonRoot: true
  runAsUser: 70
  runAsGroup: 70
  seccompProfile:
    type: RuntimeDefault
```

Container `migrate`:

```yaml
securityContext:
  allowPrivilegeEscalation: false
  runAsNonRoot: true
  runAsUser: 70
  capabilities:
    drop: ["ALL"]
```

`runAsUser` MUST NOT be `0`. `readOnlyRootFilesystem` is not required.

## Restricted checks the rendered pod must pass

The migrate pod template MUST satisfy the Kubernetes restricted Pod Security profile, including baseline controls and the restricted volume-type list. The only volume is the migrations ConfigMap.
