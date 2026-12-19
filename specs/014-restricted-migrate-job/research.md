# Research: Restricted Pod Security for Chart Workloads

**Feature**: `014-restricted-migrate-job` | **Date**: 2026-12-19

## 1. What restricted Pod Security actually checks

**Decision**: Treat Kubernetes restricted Pod Security as the admission bar for every chart-run workload. For `weir-migrate`, also require the explicit fields from the spec.

**Rationale**: Restricted admission requires, on Linux pods:

- Baseline controls (no privileged, no host namespaces, no hostPath, and the other baseline limits)
- Volume types limited to configMap, csi, downwardAPI, emptyDir, ephemeral, persistentVolumeClaim, projected, and secret
- `allowPrivilegeEscalation: false` on every container
- `runAsNonRoot: true` at pod or container level, and `runAsUser` never `0`
- `seccompProfile.type` of `RuntimeDefault` or `Localhost` at pod level, or on every container
- `capabilities.drop` including `ALL`; only `NET_BIND_SERVICE` may be added back

`readOnlyRootFilesystem` is not a restricted requirement. Container-level `runAsNonRoot` may be omitted when the pod-level field is `true`.

**Alternatives considered**:

- Copy the migrate Job field list onto every workload. Rejected by clarification: other workloads only need to pass restricted checks.
- Enforce only namespace admission and skip render-time checks. Rejected: the spec requires a rendered migrate pod to pass restricted checks, and chart tests already use `helm template`.

## 2. Helper image `postgres:18-alpine`

**Decision**: Change the default migrate helper from `postgres:16-alpine` to the published `postgres:18-alpine`. Leave `database.postgresVersion` at `16`. Update `charts/weir/values.yaml`, `charts/weir/digest_test.go`, and `charts/weir/README.md` so they name the new helper.

**Rationale**: Clarification requires the switch because `postgres:18-alpine` is published. Docker Hub currently lists that tag as active, with a multi-arch index last pushed 2026-12-17. The chart database stays Postgres 16. Official `psql` documentation says the client works best with servers of the same or an older major version, which is this pairing: `psql` 18 against a Postgres 16 server. The migrate Job only runs `SELECT 1` and the existing `IF NOT EXISTS` SQL files; it does not use version-sensitive `psql` backslash commands. The Postgres 18 `PGDATA` path change does not apply, because this Job is a client, not a database server.

**Alternatives considered**:

- Keep `postgres:16-alpine`. Rejected by clarification after the 18 tag was confirmed published.
- Also bump `database.postgresVersion` to 18. Rejected: the spec forbids changing the chart database version as part of this helper switch.
- Pin the helper by digest. Rejected: the current chart uses a tag, and this feature does not change that packaging rule.

## 3. Why `weir-migrate` fails today, and what must change

**Decision**: Add a pod and container security context to `charts/weir/templates/migration-job.yaml`, and switch the default helper image to `postgres:18-alpine`. Keep the command, wait loop, SQL files, Secret, volume, and hook annotations unchanged.

Rendered Job pod security context:

- `runAsNonRoot: true`
- `runAsUser: 70`
- `runAsGroup: 70`
- `seccompProfile.type: RuntimeDefault`

Migrate container security context:

- `allowPrivilegeEscalation: false`
- `runAsNonRoot: true`
- `runAsUser: 70`
- `capabilities.drop: ["ALL"]`

Do not set `readOnlyRootFilesystem` on the migrate container.

**Rationale**: The current Job sets no security context, so restricted admission rejects it for missing `runAsNonRoot`, missing seccomp, missing `allowPrivilegeEscalation: false`, and missing capability drop. The official Alpine Postgres image, including `postgres:18-alpine`, creates user `postgres` as UID/GID 70. The Dockerfile does not set `USER`, so the image starts as root. The Job also overrides the image entrypoint with `sh -c`, so the image's usual root-to-postgres step-down never runs. Admission only checks that `runAsNonRoot` is declared. The kubelet then refuses to start a container whose image would run as root. Setting `runAsUser: 70` is the non-root user that image can use. UID 70 can read a ConfigMap volume and execute `psql` and `sh`. The migrate command is non-interactive, so it does not need a writable home directory for history.

**Alternatives considered**:

- Set only `runAsNonRoot` and rely on the image user. Rejected: the image user is root, so the Job would be admitted and then fail at start.
- Use UID 999. That is the Debian postgres image user, not Alpine.
- Switch the helper image to a non-root rebuild or a distroless ko image. Rejected: the spec keeps the published Postgres helper, and replacing it with distroless ko is out of scope.
- Set `readOnlyRootFilesystem: true` to match the API and operator. Rejected: restricted does not require it, and the spec says not to add it unless a restricted check fails.

## 4. API, operator, and `weir-retire-subscription`

**Decision**: Verify the rendered API Deployment, operator Deployment, and `weir-retire-subscription` Job against restricted checks. Do not change those templates unless a check fails.

**Rationale**: Those three workloads already set pod `runAsNonRoot: true` and `seccompProfile.type: RuntimeDefault`, and container `allowPrivilegeEscalation: false` plus `capabilities.drop: ["ALL"]`. They also set `readOnlyRootFilesystem: true`, which restricted does not require. Their images are ko distroless images that already run as non-root. Clarification FR-012 forbids changing a workload that already passes.

**Alternatives considered**:

- Add container-level `runAsNonRoot` to match the migrate Job. Rejected: restricted accepts pod-level `runAsNonRoot`, and the spec does not require the migrate field list on these workloads.
- Leave them unverified because the original request assumed they already comply. Rejected by clarification: every chart-run workload must be verified.

## 5. Postgres pods created by PGO

**Decision**: Verify Postgres instance pods on a live cluster after install. Leave `charts/weir/templates/postgrescluster.yaml` unchanged unless those pods fail restricted checks. If they fail, set only the `PostgresCluster` fields needed for PGO to emit compliant instance pods.

**Rationale**: The chart renders a `PostgresCluster` custom resource, not the database pods. PGO creates those pods. Crunchy Postgres for Kubernetes 5.6 and later sets `seccompProfile` to `RuntimeDefault` on its pods and already applies a restricted-oriented security context, including non-root containers. The cluster prerequisite is a current PGO install. `helm template` cannot prove Postgres pod compliance, so the live restricted-namespace install is the check. PGO also creates supporting pods such as pgBackRest in the same namespace when backups are configured; the current chart does not enable backups, so the in-scope Postgres pods are the instance pods created from the chart database object.

**Alternatives considered**:

- Pre-emptively add security context to `PostgresCluster`. Rejected: FR-012 says change Postgres only if it fails restricted checks.
- Treat PGO operator pods in another namespace as in scope. Rejected: the spec limits scope to Postgres pods created from the chart database object in the release namespace.

## 6. How to test restricted compliance

**Decision**: Add Go chart tests beside the existing `charts/weir` Helm tests. Render with `helm template`, extract each chart-rendered pod spec, and evaluate the restricted controls. Keep hook, image, and disable-flag assertions, with the helper image now `postgres:18-alpine`. Prove install, upgrade, migrate completion, second-upgrade idempotency, unrestricted install, and Postgres admission on a live cluster. A live restricted namespace is labeled `pod-security.kubernetes.io/enforce: restricted`. Chart render checks do not complete the feature. If no live cluster is available, those outcomes stay open.

**Rationale**: `go test ./charts/weir/` already shells out to Helm and inspects rendered documents. A field-level restricted evaluator in that package needs no new module and matches constitution XIII for the chart contract. Live admission is still required because kubelet user checks and PGO-created pods are outside `helm template`. FR-016 forbids treating a skipped live check as success. Do not add `k8s.io/pod-security-admission` unless the field-level checker cannot express a required control. Current CI has Helm and Go tests, not a PGO cluster, so the live proof is a required local or lab check, not a skipped CI step.

**Alternatives considered**:

- Rely only on a live cluster. Rejected: pull-request CI currently has Helm and Go tests, and the spec still requires rendered migrate fields.
- Treat chart render tests as enough when no cluster is available. Rejected by clarification: live restricted install and upgrade must succeed.
- Use Kyverno or a policy CLI. Rejected: new tool, and the simplicity gates forbid extra machinery without need.
- Decode with a full Pod Security admission library. Deferred: acceptable later if the local checker drifts, but not required to start.

## 7. Chart version and release notes

**Decision**: Do not edit `charts/weir/Chart.yaml`. The next shipping release after this chart change receives the next `X.Y.Z` from the existing pipeline. Put the required sentence in the shipping commit subject so the GitHub Release notes list it: all chart workloads, including `weir-migrate`, now meet restricted Pod Security. Also document that sentence in `charts/weir/README.md`. Confirming the published version and notes is a post-release check, not an implement gate.

**Rationale**: Feature 012 stamps chart version at publish time and leaves the in-tree chart at `0.0.0-dev`. Hand-bumping `Chart.yaml` would fight that pipeline. Clarification requires the published `X.Y.Z` to be newer than `0.3.0`. Release notes are generated from counted commit subjects. `charts/weir/templates/migration-job.yaml` and `charts/weir/values.yaml` are shipping paths, so the change publishes. Markdown-only edits do not publish, so the README is operator documentation, not the version bump itself.

**Alternatives considered**:

- Bump `Chart.yaml` to `0.3.1` or similar. Rejected: published versions no longer come from that file.
- Change `publish.sh` to inject a fixed security note. Rejected: larger than needed; the commit subject already appears in `## Changes`.

## 8. Migration hooks, Secret path, and constitution

**Decision**: Keep `post-install,post-upgrade`, weight `5`, and delete policy `before-hook-creation,hook-succeeded`. Keep reading the existing PGO Secret. Keep the published Postgres helper image. Record these as existing chart deviations from constitution XI, IV, and X. This feature does not expand them.

**Rationale**: The spec requires the current hooks because the PGO Secret does not exist until the database is provisioned. The spec also keeps the PGO Secret path and the Postgres helper. Constitution XI asks for pre-install / pre-upgrade Jobs. Constitution IV asks for External Secrets Operator only. Constitution X asks for distroless ko images. Those three rules already conflict with the current chart. This feature hardens security on that existing path. Changing hooks, Secret provisioning, or the helper image family is out of scope. A later `/speckit-constitution` amendment is the way to rewrite those MUST rules if they should allow the current chart.

**Alternatives considered**:

- Switch to pre-install / pre-upgrade to match the constitution. Rejected: the Secret is not present yet, and the spec forbids changing the current hooks.
- Move database credentials to External Secrets Operator in this feature. Rejected: out of scope; the Job already waits for the PGO Secret.
- Replace the helper with a distroless ko image. Rejected: out of scope; the spec requires `postgres:18-alpine`.

## 9. Disabled components and hook failure

**Decision**: Keep `migration.enabled`, `api.enabled`, and `database.enabled` as they are. Tests render each disabled case and confirm the omitted workload is absent while remaining chart-rendered pods still pass restricted checks. Keep the current Helm hook failure behavior: if migrate fails for a database or SQL reason, Helm still treats the hook as failed.

**Rationale**: FR-010 and FR-013 require the existing disable flags to keep working. FR-017 requires the current hook-failure behavior to stay.

**Alternatives considered**: none. The flags and hook annotations already exist.
