---

description: "Task list for restricted Pod Security on chart workloads"
---

# Tasks: Restricted Pod Security for Chart Workloads

**Input**: Design documents from `/specs/014-restricted-migrate-job/`

**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. plan.md Testing, spec Independent Tests, the original `helm template` acceptance check, and constitution XIII require chart render tests. Live cluster checks cover admission, PGO pods, second upgrade, and unrestricted install. Author each story's render tests before its implementation. A render test is expected to fail until the implementation tasks named in its description exist.

**Organization**: Tasks are grouped by user story. US1 hardens restricted admission, switches the helper to `postgres:18-alpine`, and then runs the required live restricted install. US2 keeps migrate behavior and can start after US1's Job and image changes. US3 documents the release and can proceed after the chart change exists. Do not bump `charts/weir/Chart.yaml`. Do not change `database.postgresVersion`.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on an unfinished task)
- **[Story]**: US1–US3 match spec.md
- Setup, Foundational, and Polish tasks have no story label
- Every task names the exact file path

## Path Conventions

- Chart templates: `charts/weir/templates/`
- Chart values: `charts/weir/values.yaml`
- Chart tests: `charts/weir/*_test.go`, package `chart_test`
- Chart docs: `charts/weir/README.md`
- In-tree chart version stays `charts/weir/Chart.yaml` `0.0.0-dev`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Confirm the starting chart and keep this feature inside the existing Helm chart. No new module, no SQL, no reader change.

- [X] T001 Run `go test ./charts/weir/ -count=1` and `helm lint charts/weir` against `charts/weir/` from the repository root and record that both pass before any edit
- [X] T002 Confirm `charts/weir/templates/migration-job.yaml` still renders `weir-migrate` with no pod or container `securityContext`, image `postgres:16-alpine` from `charts/weir/values.yaml` `migration.image.tag: "16-alpine"`, hooks `post-install,post-upgrade`, weight `"5"`, delete policy `before-hook-creation,hook-succeeded`, and `charts/weir/values.yaml` `database.postgresVersion: 16`. Leave `go.mod`, `go.sum`, `charts/weir/migrations/`, `charts/weir/Chart.yaml`, `cmd/`, `internal/`, and `web/` unchanged unless a later restricted check fails on those workloads

**Checkpoint**: Baseline chart tests pass. The migrate Job is the known restricted-admission gap

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Shared render and restricted-check helpers that every story's chart tests use.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 Add Helm render and pod-spec helpers in `charts/weir/restricted_test.go` (package `chart_test`). Reuse the existing `helm template weir charts/weir --namespace weir --set auth.issuer=... --set auth.audience=...` invocation from `charts/weir/digest_test.go` and skip when `helm` is not on `PATH`. Extract Deployment and Job pod templates for the API, operator, `weir-migrate`, and `weir-retire-subscription`. Add a restricted evaluator that fails a pod if `hostNetwork`, `hostPID`, or `hostIPC` is true; any container is privileged; any volume is not one of configMap, csi, downwardAPI, emptyDir, ephemeral, persistentVolumeClaim, projected, secret; any container lacks `allowPrivilegeEscalation: false`; neither the pod nor that container sets `runAsNonRoot: true`; pod or container `runAsUser` is `0`; seccomp is unset at both pod level and that container, or is `Unconfined`; any container does not drop `ALL` capabilities, or adds a capability other than `NET_BIND_SERVICE`. Do not treat `readOnlyRootFilesystem` as a restricted requirement. Do not add a new Go module

**Checkpoint**: `go test ./charts/weir/ -count=1` still passes. Helpers compile. No production template has changed yet

---

## Phase 3: User Story 1 - Install and upgrade in a restricted namespace (Priority: P1) 🎯 MVP

**Goal**: Every chart-run workload is admissible under restricted Pod Security. `weir-migrate` declares the explicit security fields, runs as UID 70, and uses default helper `postgres:18-alpine`. API, operator, `weir-retire-subscription`, and Postgres are verified and changed only if a restricted check fails. A live restricted namespace can install and upgrade that updated chart.

**Independent Test**: On a live cluster, label a namespace `pod-security.kubernetes.io/enforce: restricted`, install the updated chart with default helper `postgres:18-alpine`, confirm every chart-run workload is admitted, the migrate Job completes, Postgres is available, and API and operator pods become Ready, then upgrade the same release and confirm the same outcomes. Chart render checks may support this story; they do not replace the live install and upgrade.

### Tests for User Story 1

- [X] T004 [US1] In `charts/weir/restricted_test.go`, assert the rendered `weir-migrate` Job matches `specs/014-restricted-migrate-job/contracts/migrate-job.md`: pod `securityContext.runAsNonRoot: true`, `runAsUser: 70`, `runAsGroup: 70`, `seccompProfile.type: RuntimeDefault`; container `migrate` has `allowPrivilegeEscalation: false`, `runAsNonRoot: true`, `runAsUser: 70`, and `capabilities.drop: ["ALL"]`; `runAsUser` is never `0`; `readOnlyRootFilesystem` is not required. Expected to fail before T007, because the current Job sets no security context
- [X] T005 [US1] In `charts/weir/restricted_test.go`, render the default chart and run the T003 restricted evaluator on the migrate, API, operator, and `weir-retire-subscription` pod specs. A failure on API, operator, or `weir-retire-subscription` is a real defect to fix in T009; a failure on migrate is expected until T007. Do not require API, operator, or `weir-retire-subscription` to copy the migrate field list
- [X] T006 [US1] In `charts/weir/restricted_test.go`, render `--set migration.enabled=false`, `--set api.enabled=false`, and `--set database.enabled=false` separately. The omitted workload is absent. Remaining chart-rendered pod specs still pass the restricted evaluator. Expected to pass for disable flags before T007; migrate restricted checks still fail until T007

### Implementation for User Story 1

- [X] T007 [US1] Edit `charts/weir/templates/migration-job.yaml` for security context. Add the pod and container fields from `specs/014-restricted-migrate-job/contracts/migrate-job.md`: pod `runAsNonRoot: true`, `runAsUser: 70`, `runAsGroup: 70`, `seccompProfile.type: RuntimeDefault`; container `allowPrivilegeEscalation: false`, `runAsNonRoot: true`, `runAsUser: 70`, `capabilities.drop: ["ALL"]`. Keep command, wait loop, SQL files, Secret, ConfigMap volume, `backoffLimit`, `restartPolicy`, and hook annotations unchanged. Do not set `readOnlyRootFilesystem` on the migrate container
- [X] T008 [US1] Set `charts/weir/values.yaml` `migration.image.tag` to `"18-alpine"` so the default helper is `postgres:18-alpine`. Leave `charts/weir/values.yaml` `database.postgresVersion` at `16`. Update `charts/weir/digest_test.go` so `TestPlaceholderRender`, `TestPackagedChartDefaultsToAppVersion`, and `TestDigestOverrides` expect `postgres:18-alpine` instead of `postgres:16-alpine`. Complete T008 before the live restricted install in T010
- [X] T009 [US1] Re-run `go test ./charts/weir/ -count=1`. If the restricted evaluator fails on `charts/weir/templates/deployment.yaml`, `charts/weir/templates/deployment-api.yaml`, or `charts/weir/templates/retire-subscription-crd-job.yaml`, change only the failing fields required to pass restricted checks. If those workloads already pass, leave those files unchanged
- [ ] T010 [US1] On a live cluster with PGO, follow `specs/014-restricted-migrate-job/quickstart.md` section 3 only after T007 and T008: label namespace `weir` with `pod-security.kubernetes.io/enforce=restricted`, install the chart, and confirm Helm succeeds, `weir-migrate` uses `postgres:18-alpine` and completes, Postgres instance pods are admitted, `weir-retire-subscription` is admitted, and API and operator pods become Ready. Then upgrade once and confirm the same outcomes. If live Postgres instance pods fail restricted admission, edit `charts/weir/templates/postgrescluster.yaml` only with the fields PGO needs to emit compliant instance pods; otherwise leave that file unchanged. This live check is required. If no cluster is available, leave T010 open; do not mark US1 or this feature complete

**Checkpoint**: Chart tests pass. Rendered migrate, API, operator, and `weir-retire-subscription` pods pass restricted checks. The default helper is `postgres:18-alpine`. A live restricted namespace install and upgrade of that chart succeed. US1 is the MVP only after T010 succeeds

---

## Phase 4: User Story 2 - Keep the current migration behavior (Priority: P1)

**Goal**: The hardened migrate Job still waits for the PGO Secret, applies the existing SQL files with `psql` from `postgres:18-alpine`, keeps the current hook annotations, succeeds on a second live upgrade when schema objects already exist, and still fails the Helm hook if migrate fails for a database or SQL reason.

**Independent Test**: On a live cluster, install the updated chart, confirm the migrate Job waited for the database Secret, applied the existing SQL files with `postgres:18-alpine`, and finished. Upgrade once more and confirm the Job completes again without failing on objects that already exist.

### Tests for User Story 2

- [X] T011 [P] [US2] Add `charts/weir/migrate_behavior_test.go` (package `chart_test`). Render the default chart and assert `weir-migrate` still has `helm.sh/hook: post-install,post-upgrade`, `helm.sh/hook-weight: "5"`, `helm.sh/hook-delete-policy: before-hook-creation,hook-succeeded`, the wait loop (`waiting for database`, `psql "$DATABASE_URL"`), `psql` `-f` of `000001` through `000005` `.up.sql` files, Secret key `uri`, ConfigMap mount `/migrations` read-only, `backoffLimit: 30`, and `restartPolicy: OnFailure`. After T008, the default image MUST be `postgres:18-alpine`. `--set migration.enabled=false` omits the Job. This rendered-annotation check is the FR-017 proof: the Job MUST keep delete policy `before-hook-creation,hook-succeeded` and MUST NOT have an annotation that continues the release after a failed hook. A live induced migrate failure is not required. This test should pass for hooks and SQL both before and after T007 if T007 did not change runtime behavior; the `postgres:18-alpine` assertion fails until T008

### Implementation for User Story 2

- [X] T012 [US2] If T011 fails after T007 or T008, restore the unchanged runtime fields in `charts/weir/templates/migration-job.yaml` and leave `charts/weir/migrations/*.up.sql` and `charts/weir/templates/migrations-configmap.yaml` untouched. Do not change hook timing to pre-install or pre-upgrade. Do not change the PGO Secret lookup
- [ ] T013 [US2] On the same live restricted install from T010, confirm migrate logs show the Secret wait and `migrations applied`, and that the Job used `postgres:18-alpine`. Run `helm upgrade` a second time with `--reuse-values` as in `specs/014-restricted-migrate-job/quickstart.md` section 3. The Job completes and does not fail because schema objects already exist. Do not require a live induced migrate failure for FR-017; T011 is that proof. This live check is required. If no cluster is available, leave T013 open; do not mark US2 or this feature complete

**Checkpoint**: Rendered migrate behavior matches the contract, including `postgres:18-alpine` and FR-017 hook annotations. A second live upgrade succeeds

---

## Phase 5: User Story 3 - See the change in the published chart (Priority: P2)

**Goal**: Operators can tell from the published chart version and its release notes that all chart workloads, including `weir-migrate`, now meet restricted Pod Security. The in-tree chart version stays a placeholder; the next shipping release publishes `X.Y.Z` newer than `0.3.0`. Implement completion prepares the README and shipping commit subject. Published version and notes stay open until that release exists.

**Independent Test**: Before publish, confirm `charts/weir/Chart.yaml` stays a development placeholder and the shipping commit subject plus `charts/weir/README.md` carry the restricted-compliance sentence. After this change is published, inspect the published chart version and its release notes, and confirm the version is newer than `0.3.0` and the notes state that all chart workloads, including `weir-migrate`, now meet restricted Pod Security.

### Implementation for User Story 3

- [X] T014 [P] [US3] Update `charts/weir/README.md` with an operator note that all chart workloads, including `weir-migrate`, now meet restricted Pod Security, that a namespace may set `pod-security.kubernetes.io/enforce: restricted`, and that the default migrate helper is `postgres:18-alpine`. Do not claim the in-tree `Chart.yaml` version is the published version
- [X] T015 [US3] Leave `charts/weir/Chart.yaml` at `version: 0.0.0-dev` and `appVersion: "0.0.0-dev"`. Do not edit `hack/release/publish.sh`. Record that the shipping commit subject for this change MUST include `all chart workloads, including weir-migrate, now meet restricted Pod Security`, because GitHub Release notes list counted commit subjects. Implement completion depends on T014 and T015, not on a published release
- [ ] T016 [US3] After the change is merged and released, open the GitHub Release for that `vX.Y.Z` as in `specs/014-restricted-migrate-job/quickstart.md` section 5. Confirm the chart version is newer than `0.3.0` and the notes include `all chart workloads, including weir-migrate, now meet restricted Pod Security`. This is a post-release check, not an implement gate. Leave FR-009 published-version and SC-005 outcomes open until a release exists

**Checkpoint**: README documents the operator-facing claim. Chart.yaml is unchanged. Release-note wording is ready for the shipping commit. Published-version confirmation remains open until release

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Confirm existing chart tests, unrestricted install, and the quickstart still hold.

- [X] T017 Run `go test ./charts/weir/ -count=1` and `helm lint charts/weir`. Confirm `charts/weir/digest_test.go` sees migration image `postgres:18-alpine` and `charts/weir/values.yaml` still has `database.postgresVersion: 16`
- [ ] T018 Follow `specs/014-restricted-migrate-job/quickstart.md` section 4: on a live cluster, install in a namespace without the restricted label and confirm the migrate Job uses `postgres:18-alpine`, completes, and API and operator pods become Ready. This live check is required. If no cluster is available, leave T018 open; do not mark this feature complete
- [X] T019 Run the remaining `specs/014-restricted-migrate-job/quickstart.md` render steps in sections 1 and 2 and confirm every expected result

**Checkpoint**: Chart tests, lint, and quickstart render checks pass. Live unrestricted install succeeds. Live restricted checks from T010 and T013 have already succeeded

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup. Blocks all user stories
- **User Story 1 (Phase 3)**: Depends on Foundational. MVP after T008 and live T010 succeed
- **User Story 2 (Phase 4)**: Depends on T007 and T008 so the hardened Job and `postgres:18-alpine` helper are the ones whose behavior is checked. T011 can be written after T003
- **User Story 3 (Phase 5)**: Depends on the chart change existing (T007 and T008). T014 can proceed in parallel with US1 after Foundational
- **Polish (Phase 6)**: Depends on US1 and US2 render work. Live polish task T018 is required

### User Story Dependencies

- **User Story 1 (P1)**: After Foundational. Live T010 is required for story completion and MUST run after T008
- **User Story 2 (P1)**: After T007 and T008. Independently testable by render assertions and a second live upgrade
- **User Story 3 (P2)**: After the shipping chart change. Independently testable from README and shipping commit subject before publish; published notes after release

### Within Each User Story

- Render tests before implementation
- T007 and T008 before T010
- T008 before T010, T013, T017, and T018
- T010 before T013
- Story complete before treating the next priority as done
- Live tasks T010, T013, and T018 stay open if no cluster is available

### Parallel Opportunities

- T014 can run in parallel with US1 implementation (different file)
- T011 can be written in parallel with T004–T006 after T003 (different test file)
- T008 can run in parallel with T007 (different files) after T002
- Live tasks T010, T013, and T018 cannot run in parallel on the same namespace

---

## Parallel Example: User Story 1

```bash
# After T003, write the US1 render tests (same file, sequential):
Task: "T004 migrate explicit fields in charts/weir/restricted_test.go"
Task: "T005 restricted evaluator on rendered pods in charts/weir/restricted_test.go"
Task: "T006 disable-flag renders in charts/weir/restricted_test.go"

# After T002, these different files can proceed together:
Task: "T007 migrate security context in charts/weir/templates/migration-job.yaml"
Task: "T008 helper image switch in charts/weir/values.yaml and charts/weir/digest_test.go"
Task: "T014 README note in charts/weir/README.md"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1, including T008 helper switch and required live T010
4. **STOP and VALIDATE**: `go test ./charts/weir/ -count=1` and live restricted install and upgrade of `postgres:18-alpine`
5. Demo that a restricted namespace admits every chart-run workload

### Incremental Delivery

1. Setup + Foundational → helpers ready
2. US1 → `postgres:18-alpine` and restricted admission work on a live cluster (MVP)
3. US2 → migrate behavior, FR-017 annotations, and second live upgrade still work
4. US3 → README and release-note wording; published notes after release
5. Polish → lint, existing chart tests, live unrestricted install, quickstart

### Parallel Team Strategy

1. Team completes Setup and Foundational together
2. After T003:
   - Developer A: US1 tests, T007, and T009
   - Developer B: T008, T011, and T014
3. Live cluster checks stay serial on one namespace and start only after T008

---

## Notes

- [P] tasks = different files, no dependencies on unfinished tasks
- [Story] label maps task to spec.md user stories
- Do not bump `charts/weir/Chart.yaml`
- Do not change `database.postgresVersion`
- Do not change API, operator, `weir-retire-subscription`, or `PostgresCluster` unless a restricted check fails
- UID 70 is required because `postgres:18-alpine` starts as root and the Job replaces the image entrypoint
- Switch to `postgres:18-alpine` before the required live restricted install
- FR-017 proof is the rendered migrate Job annotations; a live induced migrate failure is not required
- Commit after each task or logical group only when the user asks
- Live tasks T010, T013, and T018 are required. Skipping them does not complete this feature
- T016 stays open until a published release exists and is not an implement gate
