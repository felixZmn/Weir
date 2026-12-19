# Implementation Plan: Restricted Pod Security for Chart Workloads

**Branch**: `014-restricted-migrate-job` | **Date**: 2026-12-19 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/014-restricted-migrate-job/spec.md`

## Summary

Make every workload the Weir chart runs in the release namespace admissible under Kubernetes restricted Pod Security, so an operator can enforce that profile on the `weir` namespace. Harden `weir-migrate` with the explicit security fields from the spec, run it as UID 70, and switch the default helper to the published `postgres:18-alpine` image. Verify the API, operator, `weir-retire-subscription`, and PGO-created Postgres pods against restricted checks, and change those workloads only if a check fails. Keep the current migrate wait loop, SQL files, post-install / post-upgrade hooks, PGO Secret lookup, and chart database version `16`. Chart tests evaluate rendered pod specs. The helper switches to `postgres:18-alpine` before any required live restricted install. A live restricted namespace must prove install, upgrade, second-upgrade idempotency, and Postgres admission; skipping those live checks does not complete the feature. FR-017 is proven by rendered hook annotations. Implement completion prepares the README and shipping commit subject; published version and notes are confirmed after release. The next shipping release notes state that all chart workloads, including `weir-migrate`, now meet restricted Pod Security.

## Technical Context

**Language/Version**: Helm chart templates. Go 1.27.4 for the existing `charts/weir` tests. No operator or API code change unless a live restricted check fails on those images, which current distroless images should not.

**Primary Dependencies**: Helm 3.16, Kubernetes restricted Pod Security admission, Crunchy PGO for Postgres instance pods, official `postgres:18-alpine` as the migrate helper. No new Go module.

**Storage**: No schema change. Existing idempotent SQL files stay. Database credentials stay in the PGO Secret. Chart database version stays `16`.

**Testing**: `go test ./charts/weir/` with `helm template` for migrate fields, helper image, hook annotations, disable flags, and restricted checks on chart-rendered pods. Required live cluster validation for restricted install, restricted upgrade, second upgrade, Postgres admission, and an unrestricted namespace. Existing `helm lint` and `make test` stay.

**Target Platform**: Kubernetes only. One Helm chart. Restricted enforcement is a namespace label the operator may set.

**Project Type**: Chart hardening for the existing operator, API, Jobs, and PGO database object. No reader change and no new HTTP route.

**Performance Goals**: No new steady-state workload. The migrate Job keeps its current wait loop and backoff. Restricted admission adds no runtime cost after the pod is admitted.

**Constraints**: Constitution v1.0.0, with the existing chart deviations recorded below. Default helper image is `postgres:18-alpine`. Keep post-install / post-upgrade hooks. Do not bump in-tree `Chart.yaml`. Do not change `database.postgresVersion`. Do not change API, operator, `weir-retire-subscription`, or `PostgresCluster` unless a restricted check fails. Do not require `readOnlyRootFilesystem` on migrate. No secrets in git. Live cluster proof is required.

**Scale/Scope**: Migrate Job security context, helper-image default, chart tests, chart README, and release-note wording. Four other workload kinds are verified. One required live restricted install and upgrade path.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Chart and cluster validation only. No new runtime |
| II. Cloud-native multi-user | PASS | No user-data or identity path change |
| III. CRDs control / PG data | PASS | No CRD or table change. Schema stays in Postgres |
| IV. No secrets in git | JUSTIFIED | No secret is added to git. The Job still reads the existing PGO Secret. ESO-only provisioning is an existing chart deviation; this feature does not change that path. See Complexity Tracking |
| V. Reconciliation over orchestration | PASS | Fetching stays in the Feed reconciler. The migrate Job remains a one-shot hook |
| VI. Identity by URL hash | PASS | Untouched |
| VII. Process isolation by risk | PASS | Operator and API stay separate. Migrate talks only to Postgres |
| VIII. Untrusted input is hostile | PASS | No new parser. Migrate runs SQL already shipped in the chart |
| IX. Standard OIDC | PASS | Sign-in unchanged |
| X. Least privilege | JUSTIFIED | Migrate becomes non-root UID 70, drops all capabilities, and cannot escalate privileges. API and operator stay distroless ko non-root. The migrate helper stays a published Postgres image, which is an existing deviation from distroless ko. See Complexity Tracking |
| XI. GitOps-able | JUSTIFIED | Chart remains installable with zero manual steps. Hook timing stays post-install / post-upgrade because the PGO Secret does not exist earlier. That is an existing chart deviation from pre-install / pre-upgrade Jobs; this feature does not change it. See Complexity Tracking |
| XII. Observability | PASS | No metric change. Job logs stay the migrate record |
| XIII. Test the contract | PASS | Chart render tests cover the Job and restricted pod specs. Required live cluster checks cover admission and PGO pods |
| Tech mandates | JUSTIFIED | Helm and PGO stay. The helper image stays a published Postgres client image, not a ko-built Weir image |
| Simplicity gates | PASS | No broker, search, GraphQL, or new policy engine |

**Post-design re-check**: JUSTIFIED. The design hardens one Job, switches the helper to `postgres:18-alpine`, verifies the other chart-run workloads, and leaves hook timing, SQL, PGO ownership, and the PGO Secret path unchanged. Existing constitution deviations are recorded in Complexity Tracking and [research.md](./research.md). This feature does not expand them.

## Project Structure

### Documentation (this feature)

```text
specs/014-restricted-migrate-job/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── migrate-job.md
│   └── restricted-workloads.md
├── checklists/requirements.md
└── tasks.md              # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
charts/weir/values.yaml                           # default migration.image.tag becomes 18-alpine
charts/weir/templates/migration-job.yaml          # add restricted security context and UID 70
charts/weir/templates/deployment.yaml             # unchanged unless a restricted check fails
charts/weir/templates/deployment-api.yaml         # unchanged unless a restricted check fails
charts/weir/templates/retire-subscription-crd-job.yaml  # unchanged unless a restricted check fails
charts/weir/templates/postgrescluster.yaml        # unchanged unless live Postgres pods fail
charts/weir/digest_test.go                        # expect postgres:18-alpine
charts/weir/restricted_test.go                    # helm template restricted and migrate-field checks
charts/weir/migrate_behavior_test.go              # hook, wait loop, SQL, Secret, helper image
charts/weir/README.md                             # operator note that chart workloads meet restricted
```

**Structure Decision**: Keep the existing chart layout. The expected production changes are the migrate Job security context and the default helper image. API, operator, `weir-retire-subscription`, and `PostgresCluster` change only if a restricted check fails. Verification lives in `charts/weir` beside the current Helm tests. Live PGO pods are checked in the quickstart, because the chart does not render those pods.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| XI: migrate Job stays `post-install,post-upgrade` | The PGO Secret does not exist until Postgres is provisioned. The spec keeps the current hooks | Moving to pre-install / pre-upgrade would run before the Secret exists and is forbidden by FR-004 |
| X / tech mandate: migrate helper is `postgres:18-alpine`, not distroless ko | The Job needs `psql` and `sh` from the published Postgres helper. The spec requires that image | Replacing the helper with a ko image is out of scope and would drop the required `psql` client |
| IV / secrets mandate: Job reads the PGO Secret | That is the existing credential the chart already waits for | Moving credentials to External Secrets Operator is out of scope for this security-hardening feature |

## Design

1. **Harden migrate.** Edit `migration-job.yaml` as specified in [contracts/migrate-job.md](./contracts/migrate-job.md). UID 70 is required because `postgres:18-alpine` starts as root and the Job replaces the image entrypoint. Set `charts/weir/values.yaml` `migration.image.tag` to `18-alpine`. Leave `database.postgresVersion` at `16`.
2. **Verify the other rendered workloads.** Chart tests evaluate API, operator, and `weir-retire-subscription` pod specs against [contracts/restricted-workloads.md](./contracts/restricted-workloads.md). Change those templates only if a test fails.
3. **Verify Postgres live.** After install in a restricted namespace, confirm PGO instance pods are admitted. Edit `postgrescluster.yaml` only if they are not.
4. **Keep migration behavior.** Do not change SQL, Secret lookup, wait loop, or hook annotations. A second live upgrade must still succeed. Prove FR-017 by rendering the Job and confirming delete policy `before-hook-creation,hook-succeeded` with no continue-on-failure annotation. A live induced migrate failure is not required.
5. **Prove live admission.** Switch the default helper to `postgres:18-alpine` before the required live restricted install. Restricted install, restricted upgrade, second-upgrade idempotency, and unrestricted install must succeed on a live cluster with that helper. Render tests do not replace those checks.
6. **Release identity.** Do not edit `Chart.yaml`. The shipping commit subject and chart README carry the required restricted-compliance sentence so the published release notes include it. Update `digest_test.go` and the README so they name `postgres:18-alpine`. Confirming the published version and notes happens after publish and is not an implement gate.
