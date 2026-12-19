# Data Model: Restricted Pod Security for Chart Workloads

**Feature**: `014-restricted-migrate-job` | **Date**: 2026-12-19

No Postgres schema change. No CRD change. The entities below are cluster and chart objects this feature reads or hardens.

## Chart-run workload

A pod the chart creates or causes to run in the release namespace.

| Workload | How it appears | Compliance bar | Change rule |
|----------|----------------|----------------|-------------|
| API Deployment | Chart-rendered pod template | Restricted Pod Security checks | Change only if a check fails |
| Operator Deployment | Chart-rendered pod template | Restricted Pod Security checks | Change only if a check fails |
| `weir-migrate` Job | Chart-rendered Job pod template | Restricted checks **and** the explicit migrate fields | Always set the explicit fields; default image becomes `postgres:18-alpine` |
| `weir-retire-subscription` Job | Chart-rendered Job pod template | Restricted Pod Security checks | Change only if a check fails |
| Postgres instance pods | Created by PGO from the chart `PostgresCluster` | Restricted Pod Security checks | Change the database object only if live pods fail |

Omitted when the matching chart flag is false: migrate (`migration.enabled`), API (`api.enabled`), Postgres (`database.enabled`).

### Relationships

- The migrate Job reads the Postgres operator Secret named by the chart (`{database.name}-pguser-{database.user}` unless overridden).
- Postgres instance pods belong to the chart `PostgresCluster` named by `database.name`. The chart database version stays `16`.
- The API and operator become Ready only after the database and, when enabled, the migrate Job succeed.

## Migrate Job (`weir-migrate`)

Helm hook Job. Name is `{fullname}-migrate`.

| Field | Required value |
|-------|----------------|
| Hook events | `post-install,post-upgrade` |
| Hook weight | `5` |
| Delete policy | `before-hook-creation,hook-succeeded` |
| Image | `migration.image` (`postgres:18-alpine` by default) |
| Pod `runAsNonRoot` | `true` |
| Pod `seccompProfile.type` | `RuntimeDefault` |
| Pod / container `runAsUser` | `70` (Alpine `postgres` user; never `0`) |
| Container `allowPrivilegeEscalation` | `false` |
| Container `runAsNonRoot` | `true` |
| Container `capabilities.drop` | `["ALL"]` |
| Volume | ConfigMap of the existing SQL files, mounted read-only at `/migrations` |

### State

| Event | Result |
|-------|--------|
| Install or upgrade with migration enabled | Job is created and admitted |
| Database Secret missing or database not ready | Job waits, then retries until the existing limit |
| Database accepts connections | Job applies the existing SQL files with `psql` from `postgres:18-alpine` |
| Schema objects already exist | Job still succeeds; SQL stays idempotent |
| Restricted namespace and Job lacks the required context | Admission rejects the Job; Helm install or upgrade fails |
| Job fails for a database or SQL reason | Helm still treats the hook as failed; proven by rendered delete policy `before-hook-creation,hook-succeeded` and no continue-on-failure annotation |
| Migration disabled | Job is not rendered |

## Restricted namespace policy

Namespace label `pod-security.kubernetes.io/enforce: restricted`. Admission rejects any pod that fails the restricted profile. This feature does not create or require that label; it makes the chart installable when an operator sets it.

## Postgres operator Secret

Existing Secret created by PGO. Key `uri` becomes `DATABASE_URL` for the migrate Job, operator, and API. This feature does not change Secret shape or lookup.

## Chart release

Published chart version `X.Y.Z` and GitHub Release `vX.Y.Z`. The in-tree `Chart.yaml` stays `0.0.0-dev`. The release that first ships this change is newer than the `0.3.0` baseline named in the spec. Its notes include that all chart workloads, including `weir-migrate`, now meet restricted Pod Security.

## Validation rules

- A rendered migrate pod with `runAsUser: 0`, missing restricted fields, a helper image other than the default `postgres:18-alpine`, or a hostPath volume fails.
- A chart-rendered API, operator, or `weir-retire-subscription` pod that fails any restricted control fails, even if migrate is compliant.
- A live Postgres instance pod that fails restricted admission fails the feature, even if every chart-rendered pod passes.
- Disabling a component removes that workload from the required set; it does not relax the remaining workloads.
- Chart render checks do not satisfy live restricted install, live restricted upgrade, live second-upgrade idempotency, or live unrestricted install. Those outcomes stay open until a live cluster proves them. The live restricted install and upgrade use default helper `postgres:18-alpine`.
- FR-017 is proven by rendered migrate Job annotations. A live induced migrate failure is not required.
