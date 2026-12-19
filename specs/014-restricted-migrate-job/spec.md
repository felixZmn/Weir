# Feature Specification: Restricted Pod Security for Chart Workloads

**Feature Branch**: `014-restricted-migrate-job`

**Created**: 2026-12-19

**Status**: Draft

**Input**: User description: "Make the Weir migrate Job comply with restricted Pod Security. As the operator of the Weir Helm chart, I want the weir-migrate Job to run with a restricted Pod Security context, so the weir namespace can enforce restricted without rejecting the post-install and post-upgrade migration hook. Chart weir 0.3.0 runs database migrations from templates/migration-job.yaml. The Job uses postgres:16-alpine, runs on post-install and post-upgrade, and sets no pod or container securityContext. The API, operator, Postgres, and weir-retire-subscription workloads already meet the restricted profile. weir-migrate is the remaining gap. With pod-security.kubernetes.io/enforce: restricted, Kubernetes rejects that Job, and the Helm upgrade fails."

## Clarifications

### Session 2026-12-19

- Q: Which Weir workloads must this feature verify, and fix if needed, so they all meet restricted Pod Security? → A: All workloads the chart runs in the namespace: API, operator, `weir-migrate`, `weir-retire-subscription`, and Postgres pods created from the chart database object. Fix any that fail restricted checks.
- Q: For the API, operator, `weir-retire-subscription`, and Postgres pods, is it enough that each one is admitted under restricted Pod Security, or must each one also declare the same explicit security fields required for the migrate Job? → A: Pass restricted Pod Security checks. Keep the original explicit fields for `weir-migrate`. Change another workload only if it fails those checks.
- Q: Should this feature keep the migrate Job on the current post-install and post-upgrade hooks, or move it to pre-install and pre-upgrade to match the constitution? → A: Keep the current post-install and post-upgrade hooks. This feature only hardens security.
- Q: Should `weir-migrate` keep using the current `postgres:16-alpine` helper image, as long as it runs as a non-root user that image can use? → A: Switch the migrate helper to `postgres:18-alpine`, which is published. Keep the chart database version unchanged unless a later decision says otherwise.
- Q: When this change is published, what must happen to the chart version? → A: Keep `Chart.yaml` as the development placeholder. The published `X.Y.Z` from the existing release pipeline is the version that must be newer than `0.3.0`, and that published version’s notes must describe the restricted-security change.
- Q: Must a live install and upgrade in a namespace that enforces restricted Pod Security succeed before this feature is complete? → A: Live restricted install and upgrade must succeed. If no cluster is available, those checks stay open; skipping them does not count as done.

## User Scenarios & Testing *(mandatory)*

A cluster operator installs and upgrades Weir with the Helm chart. The chart runs the API, the operator, a `weir-migrate` Job, a `weir-retire-subscription` Job, and Postgres pods created from the chart database object. The operator wants the `weir` namespace to enforce the Kubernetes restricted Pod Security profile. Today `weir-migrate` declares no pod or container security context, so that policy rejects the Job and Helm install or upgrade fails. The original request treated the other workloads as already compliant; this feature still verifies every one of those workloads and fixes any that fail restricted checks.

This feature makes every chart-run workload comply with restricted Pod Security. The migrate Job keeps its current purpose and lifecycle and MUST declare the original explicit security fields. The API, operator, `weir-retire-subscription` Job, and Postgres pods MUST pass restricted Pod Security checks; they are changed only when they fail those checks. An operator can label the `weir` namespace to enforce `restricted` and still complete a fresh install and a later upgrade. Chart render checks alone do not complete this feature: a live restricted install and a live restricted upgrade MUST succeed.

### User Story 1 - Install and upgrade in a restricted namespace (Priority: P1)

An operator wants the `weir` namespace itself to enforce `restricted`. Every workload the chart runs in that namespace must be admitted: API, operator, `weir-migrate`, `weir-retire-subscription`, and Postgres pods created from the chart database object. After this change, a fresh install and a later upgrade both succeed, every one of those workloads is admitted, the migrate Job completes, Postgres becomes available, and the API and operator pods become Ready.

**Why this priority**: This is the operator's reason for the change. Restricted enforcement rejects any non-compliant pod, so one remaining gap still blocks install or upgrade.

**Independent Test**: On a live cluster, label a namespace `pod-security.kubernetes.io/enforce: restricted`, install the updated chart with default helper `postgres:18-alpine`, confirm every chart-run workload is admitted, the migrate Job completes, Postgres is available, and API and operator pods become Ready, then upgrade the same release and confirm the same outcomes. Chart render checks may support this story; they do not replace the live install and upgrade.

**Acceptance Scenarios**:

1. **Given** a namespace labeled `pod-security.kubernetes.io/enforce: restricted` and no existing Weir release, **When** the operator installs the updated chart, **Then** Kubernetes admits the API, operator, `weir-migrate` Job, `weir-retire-subscription` Job, and Postgres pods created from the chart database object; the migrate Job completes; Postgres becomes available; and the API and operator pods become Ready.
2. **Given** that same restricted namespace already has a successful install of the updated chart, **When** the operator upgrades the release, **Then** Kubernetes again admits those same workloads, the migrate Job completes, and the API and operator pods become Ready.
3. **Given** the updated chart is installed in that restricted namespace, **When** each chart-run workload pod is checked against the Kubernetes restricted Pod Security rules, **Then** every such pod passes those checks.

---

### User Story 2 - Keep the current migration behavior (Priority: P1)

The operator still needs the same schema work the chart already performs. The Job waits until the database credential Secret from the Postgres operator exists, applies the existing SQL files with `psql` from `postgres:18-alpine`, and keeps the current Helm hook timing and cleanup. Schema SQL stays idempotent, so a second upgrade does not fail because the objects already exist. Hardening the Job and switching the helper image must not change what the database looks like after a successful run.

**Why this priority**: A Job that is admitted but no longer migrates, or that fails on a second upgrade, would break install and upgrade even in an unrestricted namespace.

**Independent Test**: On a live cluster, install the updated chart, confirm the migrate Job waited for the database Secret, applied the existing SQL files with `postgres:18-alpine`, and finished. Upgrade once more and confirm the Job completes again without failing on objects that already exist.

**Acceptance Scenarios**:

1. **Given** a new install of the updated chart, **When** the migrate Job runs, **Then** it waits for the Postgres operator Secret, applies the existing SQL files with `psql` from `postgres:18-alpine`, and completes.
2. **Given** a successful install, **When** the operator upgrades the release, **Then** the migrate Job runs again with the same hook events `post-install,post-upgrade`, hook weight `5`, and delete policy `before-hook-creation,hook-succeeded`.
3. **Given** a schema that already contains the objects those SQL files create, **When** the operator upgrades again, **Then** the migrate Job completes and does not fail because those objects already exist.
4. **Given** a rendered `weir-migrate` Job, **When** its Helm hook annotations are inspected, **Then** the Job keeps delete policy `before-hook-creation,hook-succeeded` and has no annotation that continues the release after a failed hook, so a migrate failure still fails Helm as it does today.

---

### User Story 3 - See the change in the published chart (Priority: P2)

An operator who follows chart versions needs to know that a given release is the one that makes every chart-run workload safe under restricted Pod Security. The published chart version for this change is newer than `0.3.0`, and the release notes for that published version say that all chart workloads, including `weir-migrate`, now meet restricted Pod Security. The in-repo chart metadata stays a development placeholder; the release pipeline stamps the published version.

**Why this priority**: Operators decide whether they can enforce `restricted` from the published version and its notes. The runtime fix is useless to them if the release does not identify it.

**Independent Test**: Before publish, confirm the in-repo chart metadata stays a development placeholder and the shipping commit subject plus chart README carry the restricted-compliance sentence. After this change is published, inspect the published chart version and its release notes, and confirm the version is newer than `0.3.0` and the notes state that all chart workloads, including `weir-migrate`, now meet restricted Pod Security.

**Acceptance Scenarios**:

1. **Given** chart `weir` `0.3.0` is the release that still lacks a migrate Job security context, **When** this change is published by the existing release pipeline, **Then** the published chart version is newer than `0.3.0`.
2. **Given** that published chart version, **When** the operator reads its release notes, **Then** the notes say that all chart workloads, including `weir-migrate`, now meet restricted Pod Security.

---

### Edge Cases

- The namespace does not enforce `restricted`. Install and upgrade still succeed: the migrate Job completes, Postgres becomes available, and API and operator pods become Ready.
- Migration is disabled in chart values. The migrate Job is not created, and install or upgrade does not wait on it. The other chart-run workloads still meet restricted Pod Security.
- The Postgres operator Secret is not ready yet. The Job keeps waiting, as it does today, and does not apply SQL until the database accepts a connection.
- A second upgrade runs after the schema already exists. Idempotent SQL lets the Job complete; the upgrade does not fail because objects already exist.
- The migrate Job must not run as UID 0. It uses a non-root user the `postgres:18-alpine` helper image can run as, even if the image would otherwise allow a root process.
- The Job fails for a reason other than Pod Security admission (database never becomes ready, SQL error). Helm still treats the hook as failed, as it does today. Proof is the rendered Job: delete policy `before-hook-creation,hook-succeeded`, and no annotation that continues the release after a failed hook. A live induced migrate failure is not required.
- A workload other than `weir-migrate` fails restricted Pod Security checks. This feature fixes that workload so the restricted namespace can admit it.
- A workload other than `weir-migrate` already passes restricted Pod Security checks. This feature still verifies it and does not change it, even if it does not declare the same explicit security fields as the migrate Job.
- Database is disabled in chart values. Postgres pods are not created, and the remaining chart-run workloads still meet restricted Pod Security.
- The API is disabled in chart values. API pods are not created, and the remaining chart-run workloads still meet restricted Pod Security.
- No live cluster is available. Chart render checks may still run, but restricted install, restricted upgrade, second-upgrade idempotency, and unrestricted install stay open. Skipping those live checks does not complete this feature.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A rendered `weir-migrate` Job MUST set a pod security context with `runAsNonRoot: true` and `seccompProfile.type: RuntimeDefault`.
- **FR-002**: The migrate container MUST set `allowPrivilegeEscalation: false`, `runAsNonRoot: true`, and `capabilities.drop: ["ALL"]`.
- **FR-003**: The migrate container MUST run as a non-root user that `postgres:18-alpine` can use. The Job MUST NOT run as UID 0.
- **FR-004**: The migrate Job MUST still wait for the Postgres operator Secret, apply the existing SQL files with `psql`, and keep the current hook annotations: events `post-install,post-upgrade`, weight `5`, and delete policy `before-hook-creation,hook-succeeded`. This feature MUST NOT move the Job to pre-install or pre-upgrade.
- **FR-005**: The chart-run workloads in scope are the API, the operator, the `weir-migrate` Job, the `weir-retire-subscription` Job, and Postgres pods created from the chart database object.
- **FR-006**: On a live cluster, a namespace labeled `pod-security.kubernetes.io/enforce: restricted`, and a fresh install of the updated chart, Kubernetes MUST admit every chart-run workload, the migrate Job MUST complete, Postgres MUST become available, and the API and operator pods MUST become Ready. That live install MUST use the default helper image `postgres:18-alpine`.
- **FR-007**: On that same live restricted namespace, a later upgrade of that release MUST admit every chart-run workload, the migrate Job MUST complete, and the API and operator pods MUST become Ready. That live upgrade MUST use the default helper image `postgres:18-alpine`.
- **FR-008**: Existing migration behavior MUST stay the same: the SQL remains idempotent, and a second upgrade MUST NOT fail because the schema objects already exist. That second-upgrade outcome MUST be proven on a live cluster.
- **FR-009**: The in-repo chart metadata MUST stay a development placeholder. Before publish, the shipping commit subject and chart README MUST include that all chart workloads, including `weir-migrate`, now meet restricted Pod Security. After publish, the published chart version that ships this change MUST be newer than `0.3.0`, and that published version’s release notes MUST include the same sentence. Implement completion MUST NOT wait for the published release; FR-009’s published-version and notes outcomes stay open until that release exists.
- **FR-010**: When migration is disabled, the chart MUST continue to omit the migrate Job.
- **FR-011**: This feature MUST verify the API, operator, Postgres, and `weir-retire-subscription` workloads against restricted Pod Security.
- **FR-012**: The API, operator, `weir-retire-subscription` Job, and Postgres pods MUST pass Kubernetes restricted Pod Security checks. They MUST NOT be required to declare the same explicit security fields as `weir-migrate`. A workload in that set that already passes those checks MUST keep its current runtime behavior. A workload in that set MUST be changed only when it fails those checks.
- **FR-013**: When the API or the database is disabled, the chart MUST continue to omit those workloads, and every remaining chart-run workload MUST still meet restricted Pod Security.
- **FR-014**: `weir-migrate` MUST pass restricted Pod Security checks. The explicit migrate fields remain those required by FR-001 through FR-003.
- **FR-015**: The default migrate helper image MUST be `postgres:18-alpine`. This feature MUST NOT change the chart database Postgres version as part of that helper-image switch.
- **FR-016**: Chart render checks MUST NOT be treated as proof that FR-006, FR-007, FR-008, or SC-006 are met. If no live cluster is available, those outcomes MUST stay open. Skipping a live check MUST NOT count as completing this feature.
- **FR-017**: If the migrate Job fails for a reason other than Pod Security admission, Helm MUST still treat the hook as failed, as it does today. The rendered Job MUST keep delete policy `before-hook-creation,hook-succeeded` and MUST NOT add an annotation that continues the release after a failed hook. That rendered-annotation check is the required proof; a live induced migrate failure is not required.

### Key Entities

- **Chart-run workload**: A pod the chart creates or causes to run in the release namespace: API, operator, `weir-migrate` Job, `weir-retire-subscription` Job, and Postgres pods created from the chart database object.
- **Migrate Job (`weir-migrate`)**: The Helm hook Job that waits for the database Secret and applies the chart's SQL files after install and after upgrade.
- **Restricted namespace policy**: The namespace label `pod-security.kubernetes.io/enforce: restricted`, which rejects pods that do not meet the restricted Pod Security profile.
- **Postgres operator Secret**: The credential Secret the Job waits for before it can connect and apply SQL.
- **Chart release**: The published chart version `X.Y.Z` from the existing release pipeline, and its release notes, which tell the operator that all chart workloads, including `weir-migrate`, now meet restricted Pod Security.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a live cluster, in a namespace that enforces restricted Pod Security, 100% of fresh installs of the updated chart with default helper `postgres:18-alpine` admit every chart-run workload, complete the migrate Job, make Postgres available, and bring the API and operator pods to Ready.
- **SC-002**: On that same live restricted namespace, 100% of later upgrades of the updated chart with default helper `postgres:18-alpine` admit every chart-run workload, complete the migrate Job, and bring the API and operator pods to Ready.
- **SC-003**: After install of the updated chart, every chart-run workload pod passes every Kubernetes restricted Pod Security check, with zero admission rejections caused by those workloads' security settings.
- **SC-004**: After a successful install, a second live upgrade completes without a migration failure caused by schema objects that already exist.
- **SC-005**: After publish, an operator can confirm from the published chart version's release notes, in one reading, that all chart workloads, including `weir-migrate`, now meet restricted Pod Security. That published version is newer than `0.3.0`. Before publish, implement completion requires only the in-repo placeholder, README sentence, and shipping commit subject.
- **SC-006**: On a live cluster, install and upgrade of the updated chart in a namespace that does not enforce `restricted` still complete, with the migrate Job finishing, Postgres available, and API and operator pods becoming Ready.

## Assumptions

- The operator's goal is to enforce the Kubernetes `restricted` Pod Security profile on the `weir` namespace. Baseline or privileged profiles are out of scope.
- Chart `weir` `0.3.0` is the current published baseline named in the request. In-repo chart metadata stays a development placeholder. The existing release pipeline stamps the published `X.Y.Z` that ships this change; that published version is the one that must be newer than `0.3.0` and documented.
- The default migrate helper image is `postgres:18-alpine`, which is published. The non-root user is one that image can run as. The chart database Postgres version stays at its current value.
- The existing SQL files, wait-for-Secret loop, `psql` application of those files, and Helm hook annotations stay as they are today except for the security context needed to meet `restricted` and the helper-image switch to `postgres:18-alpine`.
- This feature keeps the current `post-install,post-upgrade` hooks. Moving migrations to pre-install or pre-upgrade is out of scope. The database Secret is not available until Postgres is provisioned, which is why the Job stays post-install. That existing hook timing is a known chart deviation from the constitution rule that schema migrations run as pre-install or pre-upgrade Jobs; this feature does not change that timing.
- `weir-migrate` continues to use the published Postgres helper image. Replacing that helper with a distroless image built with ko is out of scope. The API and operator keep their current distroless images unless a restricted check fails.
- The migrate Job continues to read the existing Postgres operator Secret. Changing that credential path to External Secrets Operator is out of scope for this feature.
- `readOnlyRootFilesystem` is not required for this change unless it is needed for a chart-run pod to pass restricted Pod Security checks. Restricted Pod Security does not require a read-only root filesystem.
- The original request assumed the API, operator, Postgres, and `weir-retire-subscription` already met restricted Pod Security. This feature still verifies those workloads and fixes any that fail. Those workloads are not required to copy the migrate Job's explicit security-field list unless a missing field causes a restricted-check failure.
- Passing restricted Pod Security checks is the compliance bar for every chart-run workload. The original explicit field list remains mandatory for `weir-migrate`.
- Disabling migration, the API, or the database remains supported and continues to skip the omitted workloads.
- The cluster already has the Postgres operator available, as the chart requires today, so the chart can create the database object, Postgres pods can start, and the migrate Job can wait for the database Secret.
- Live cluster proof is required for restricted install, restricted upgrade, second-upgrade idempotency, and unrestricted install. Those live checks use the default helper `postgres:18-alpine`. Chart render checks support those outcomes; they do not replace them.
- FR-017 is proven by the rendered migrate Job annotations. A live induced migrate failure is not required.
- Release notes for the published version that ships this change are the operator-facing notes published with that chart version. Confirming those notes and the published version happens after publish and is not an implement gate.
- Workloads that the cluster Postgres operator may run outside the Weir release namespace are out of scope. Postgres pods created from the chart database object in the release namespace are in scope.
