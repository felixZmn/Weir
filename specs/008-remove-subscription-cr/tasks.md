---
description: "Task list for removing the Subscription control object"
---

# Tasks: Remove the Subscription Control Object

**Input**: Design documents from `/specs/008-remove-subscription-cr/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md, and constitution XIII require envtest for the Feed reconciler, ephemeral Postgres for the library count, and a chart render that shows the kind is gone. Author each story's tests before its implementation. A test is expected to pass only after the implementation tasks named in its description exist.

**Organization**: Tasks are grouped by user story. US2 edits `internal/controller/feed_controller_test.go` after US1. US3 deletes the Go type those tests use. Do not implement the three stories in parallel.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1–US3 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- Follower count: `internal/controller/feed_controller.go`
- Library GC from requests: `internal/api/handlers/subscriptions.go`, `internal/api/greader/subscription_edit.go`, `internal/api/feedbridge/bridge.go`
- Retired kind: `api/v1alpha1/subscription_types.go`, `internal/controller/subscription_controller.go`, `charts/weir/crds/weir.rss_subscriptions.yaml`, `config/crd/bases/weir.rss_subscriptions.yaml`
- Upgrade hook: `internal/retire/`, `cmd/main.go`, `charts/weir/templates/retire-subscription-crd-job.yaml`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Keep this feature inside the existing operator, API, and chart. No new module, no SQL, no reader change.

- [X] T001 Leave `go.mod`, `go.sum`, `db/migrations/`, `charts/weir/migrations/`, and `web/` unchanged. Do not add a Helm value. The Postgres table `subscriptions` and the Feed CRD stay as described in `specs/008-remove-subscription-cr/data-model.md`

**Checkpoint**: The worktree has no new migration and no reader diff for this feature

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The operator process must be able to start when the Subscription kind is missing. The reconcile count is still the old list until US1.

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [X] T002 In `cmd/main.go`, do not call `SubscriptionReconciler.SetupWithManager`. Leave `internal/controller/subscription_controller.go` in the tree so its envtest still compiles. Do not open `DATABASE_URL` in a new path and do not start a second manager

**Checkpoint**: `go test ./internal/controller/ -count=1` still passes with `KUBEBUILDER_ASSETS` or `ENVTEST=1`. `cmd/main.go` has no `SetupWithManager` call for `SubscriptionReconciler`

---

## Phase 3: User Story 1 — Keep every library through the removal (Priority: P1) 🎯 MVP

**Goal**: A feed check no longer lists the Subscription kind. A missing kind cannot fail the check. A library follow keeps the feed. A missing store does not delete feeds

**Independent Test**: With envtest, delete every Subscription object for an address and reconcile. The feed is still fetched once and remains. With `DATABASE_URL` set, one library row for that address keeps the feed across a reconcile

### Tests for User Story 1

- [X] T003 [US1] Rewrite the "fetches once per feed and removes the feed with the last subscription" case in `internal/controller/feed_controller_test.go`. Keep one successful fetch for one address. After every Subscription object for that address is deleted, the Feed remains and the server still has one hit. Do not require a second Subscription object. Expected to fail before T005, because today's count treats those objects as followers and deletes the Feed when the last one is gone

- [X] T004 [P] [US1] Add a case to `internal/controller/feed_controller_test.go`. Skip when `DATABASE_URL` is unset. Reuse the migration setup in `openIconStore` (`000001`, `000002`, `000005`). Insert one `users` row (`id` UUID, `oidc_sub` unique) and one `subscriptions` row for the feed URL through `Store.CreateSubscription`. Set that store on the reconciler. Reconcile a due Feed. The server receives one request and the Feed still exists. Expected to pass after T005

### Implementation for User Story 1

- [X] T005 [US1] Change `countSubscriptions` in `internal/controller/feed_controller.go` to the rule in `specs/008-remove-subscription-cr/data-model.md` and `specs/008-remove-subscription-cr/research.md` decision 1. Do not list `weirv1a1.SubscriptionList`. When `r.Store` is nil, do not delete the Feed and continue the check. When `r.Store` is set, `n` is only `CountSubscriptionsByNormalizedURL`. A store error returns that error and does not delete the Feed and does not change Ready. `n == 0` still deletes the Feed before the fetch. Remove the kubebuilder marker that grants `subscriptions` get/list/watch on this reconciler. Leave `cmd/main.go` able to run with a nil store when the DSN is absent

**Checkpoint**: With envtest assets, the controller suite passes. A reconcile does not list Subscription. US2's zero-row removal is already the `n == 0` branch; the API still consults the CR count

---

## Phase 4: User Story 2 — Keep a feed only while someone follows it (Priority: P1)

**Goal**: The last library row for an address removes the shared Feed. A Subscription object is not a follower. Reader unsubscribe, a URL change, and sync unsubscribe all use that rule

**Independent Test**: Two library rows share one Feed. Deleting one leaves the Feed and does not fetch again. Deleting the last removes the Feed. The same holds for `DELETE /v1/subscriptions/{id}` and for Google Reader unsubscribe, even if a Subscription object for that address exists

### Tests for User Story 2

- [X] T006 [US2] Extend `internal/controller/feed_controller_test.go` for quickstart section 1. Skip when `DATABASE_URL` is unset. Two `subscriptions` rows for one normalized URL: after one row is deleted, reconcile leaves the Feed and does not fetch a second time. After the last row is deleted, reconcile removes the Feed. A later reconcile of that name does not fetch. Insert users the same way as T004. Expected to pass after T005

- [X] T007 [P] [US2] Add `TestUnsubscribeKeepsSharedFeed` and `TestUnsubscribeLastFollowerDeletesFeed` to `test/api/subscriptions_test.go`, and `TestGreaderUnsubscribeLastFollowerDeletesFeed` to `test/api/greader_stream_feed_test.go`. Use `feedPresent` in `test/api/harness_test.go` and the bridge namespace `test`. Two subjects follow one URL: one `DELETE /v1/subscriptions/{id}` leaves the Feed; the last delete removes it. Before the last delete, `h.Bridge.Client.Create` a `weirv1a1.Subscription` in namespace `test` whose `spec.url` is that address, so today's CR count would keep the Feed. `PATCH /v1/subscriptions/{id}` that changes the URL removes the old Feed when no row remains and ensures the new Feed. Google Reader `subscription/edit` with `ac=unsubscribe` for the last follower removes the Feed. Expected to pass after T008 and T009, and to be updated by T016 when the Go type is deleted

### Implementation for User Story 2

- [X] T008 [US2] In `internal/api/handlers/subscriptions.go`, `Delete` and `releaseFeed` follow `specs/008-remove-subscription-cr/contracts/feed-lifecycle.md`. When `CountSubscriptionsByNormalizedURL` is zero, call `DeleteFeed`. Do not call `CountCRSubscriptions`. A store count error on `Delete` stays 500. `releaseFeed` still returns without deleting when the bridge is nil, the count errors, or the count is above zero. Do not change `/v1/subscriptions` status codes or JSON for a follow that remains

- [X] T009 [P] [US2] In `internal/api/greader/subscription_edit.go`, `doUnsubscribe` deletes the Feed when the library count is zero. Do not call `CountCRSubscriptions`. A missing follow stays a success no-op. Do not change the edit request or the `OK` body

- [X] T010 [US2] Delete `CountCRSubscriptions` from `internal/api/feedbridge/bridge.go` after T008 and T009. `EnsureFeed` and `DeleteFeed` stay. No other file may call the deleted function

**Checkpoint**: `go test ./test/api/ ./internal/controller/ -count=1` passes with `DATABASE_URL` and envtest assets. A Subscription object cannot keep a Feed. The kind is still installed

---

## Phase 5: User Story 3 — Stop accepting the retired object (Priority: P2)

**Goal**: The kind, its controller, its RBAC, and its example are gone. An install or upgrade deletes `subscriptions.weir.rss` after the new operator is ready, without deleting a Feed or reading the database

**Independent Test**: `helm template` has no Subscription CRD, no `subscriptions` rule on the operator or API Role, and a retire Job. envtest runs the retire function against a leftover object and the Feed remains. `kubectl`-level absence is quickstart section 4

### Tests for User Story 3

- [X] T011 [US3] Copy `charts/weir/crds/weir.rss_subscriptions.yaml` to `internal/retire/testdata/subscriptions.weir.rss.yaml` and add `internal/retire/retire_test.go`. Skip unless `KUBEBUILDER_ASSETS` or `ENVTEST=1` is set. Start envtest with `config/crd/bases` and that testdata directory. Create a Feed and an unstructured `weir.rss/v1alpha1` Subscription that has finalizer `weir.rss/subscription-finalizer`. Create a Deployment and set its status so `observedGeneration` matches `metadata.generation`, and `updatedReplicas`, `readyReplicas`, and `replicas` are 1, with `unavailableReplicas` empty. `Retire` then returns nil, the CRD `subscriptions.weir.rss` is not found, and the Feed still exists. A second `Retire` when the CRD is already absent returns nil. Expected to pass after T013

- [X] T012 [P] [US3] Add `charts/weir/retire_chart_test.go` with `package chart_test`. Skip when `helm` is not on `PATH`. Run `helm template weir charts/weir --namespace weir --set auth.issuer=https://idp.example/application/o/weir/ --set auth.audience=weir-reader`. Assert the rendered manifests have no CustomResourceDefinition named `subscriptions.weir.rss`, the operator Role and the API Role contain `feeds` and do not contain the resource `subscriptions`, and one Job has arg `--retire-subscription-crd`, annotations `helm.sh/hook: post-install,post-upgrade` and `helm.sh/hook-weight: "10"`, and a ServiceAccount other than the operator ServiceAccount. Also assert the file `charts/weir/crds/weir.rss_subscriptions.yaml` is absent and `charts/weir/crds/weir.rss_feeds.yaml` is present. Expected to pass after T017, T018, and T019

### Implementation for User Story 3

- [X] T013 [US3] Add `internal/retire/retire.go` implementing `specs/008-remove-subscription-cr/contracts/retired-kind.md`. `Retire(ctx, cfg *rest.Config, namespace, deploymentName string, timeout time.Duration) error` uses a controller-runtime client with the core scheme plus `apiextensions.k8s.io`. Wait until Deployment `deploymentName` in `namespace` is ready: `observedGeneration` is at least `metadata.generation`, `updatedReplicas` equals `spec.replicas`, `readyReplicas` equals `spec.replicas`, and `unavailableReplicas` is zero. Then get CRD `subscriptions.weir.rss`. NotFound returns nil. Otherwise list unstructured Subscriptions in all namespaces (`GroupVersionKind` `weir.rss/v1alpha1`, Kind `Subscription`), merge-patch each object's `metadata.finalizers` to an empty list, delete the CRD, and wait until it is NotFound. Do not delete a Feed, do not read Postgres, and do not start the manager. A timeout while waiting is a returned error

- [X] T014 [US3] In `cmd/main.go`, parse `--retire-subscription-crd` (default false). When it is set, read the namespace from `WATCH_NAMESPACE` and the Deployment name from `RETIRE_DEPLOYMENT`, call `retire.Retire` with a 180 second timeout, and exit 0 on success or non-zero on error. Do this before the database pool and before `ctrl.NewManager`. When the flag is unset, startup stays as T002 left it

- [X] T015 [US3] In `internal/controller/feed_controller_test.go`, make `ensureFeed` create the Feed directly and delete `reconcileSub` calls. Delete `internal/controller/subscription_controller.go` and `internal/controller/subscription_controller_test.go`. The cases from T003, T004, and T006 stay. Do not import `weirv1a1.Subscription`

- [X] T016 [US3] Delete `api/v1alpha1/subscription_types.go`, including `Subscription`, `SubscriptionList`, `SubscriptionSpec`, `SubscriptionStatus`, and `ObjectRef`. Delete their methods from `api/v1alpha1/zz_generated.deepcopy.go`. Keep Feed deep-copy methods. Update T007 so `test/api/subscriptions_test.go` and `test/api/greader_stream_feed_test.go` no longer construct `weirv1a1.Subscription`; the last-follower assertions still expect the Feed to be removed. `go test ./api/v1alpha1/ ./internal/controller/ ./test/api/ -count=1` compiles

- [X] T017 [P] [US3] Delete `charts/weir/crds/weir.rss_subscriptions.yaml`, `config/crd/bases/weir.rss_subscriptions.yaml`, and `charts/weir/examples/subscription-demo.yaml`. Leave `charts/weir/crds/weir.rss_feeds.yaml` and `internal/retire/testdata/subscriptions.weir.rss.yaml`. Do not edit `specs/001-feed-ingestion/`

- [X] T018 [P] [US3] Remove `subscriptions`, `subscriptions/status`, and `subscriptions/finalizers` from `charts/weir/templates/rbac.yaml`, from the API Role in `charts/weir/templates/rbac-api.yaml`, and from `config/rbac/role.yaml`. Keep every `feeds` rule, including the API verbs `get`, `list`, `watch`, `create`, and `delete`

- [X] T019 [US3] Add `charts/weir/templates/retire-subscription-crd-job.yaml` per `specs/008-remove-subscription-cr/contracts/retired-kind.md`. A dedicated ServiceAccount, a namespace Role that can get and watch Deployment `{{ include "weir.fullname" . }}-operator`, and a ClusterRole that can get and delete `customresourcedefinitions` named `subscriptions.weir.rss` and can get, list, and patch `subscriptions` in group `weir.rss`. The Job uses the operator image and args `--retire-subscription-crd`, env `WATCH_NAMESPACE` from `metadata.namespace` and `RETIRE_DEPLOYMENT` set to the operator Deployment name, and no `DATABASE_URL`. Annotations: `helm.sh/hook: post-install,post-upgrade`, `helm.sh/hook-weight: "10"`, `helm.sh/hook-delete-policy: before-hook-creation,hook-succeeded`. `restartPolicy: OnFailure`. Pod labels use `app.kubernetes.io/component: crd-retire`, not `operator`. `runAsNonRoot: true`, `allowPrivilegeEscalation: false`, drop capability `ALL`, and `readOnlyRootFilesystem: true`, matching `charts/weir/templates/deployment.yaml`

- [X] T020 [P] [US3] In `README.md`, change the operator row so it reconciles `Feed` only. In `charts/weir/README.md`, replace the sentence that says the API ServiceAccount lists Subscriptions for GC. Say the API creates and deletes Feeds from the library count, and that upgrades run the retire Job. Do not rename library, OPML, or sync wording

**Checkpoint**: `go test ./internal/retire/ ./internal/controller/ ./test/api/ ./charts/weir/ -count=1` passes when envtest assets, `DATABASE_URL`, and `helm` are available. `rg SubscriptionReconciler` and `rg CountCRSubscriptions` under the repo, excluding `specs/001-feed-ingestion/` and this feature's docs, find nothing

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Format the removal and run the quickstart

- [X] T021 Run `gofmt` on every Go file this feature touched, including `cmd/main.go`, `internal/controller/feed_controller.go`, `internal/controller/feed_controller_test.go`, `internal/api/handlers/subscriptions.go`, `internal/api/greader/subscription_edit.go`, `internal/api/feedbridge/bridge.go`, `internal/retire/`, `api/v1alpha1/zz_generated.deepcopy.go`, and `charts/weir/retire_chart_test.go`

- [X] T022 Run quickstart sections 1–3 in `specs/008-remove-subscription-cr/quickstart.md`. Section 4 is a cluster upgrade and is not required to mark this task done

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup. Blocks every story
- **User Story 1 (Phase 3)**: Depends on Foundational. No dependency on US2 or US3
- **User Story 2 (Phase 4)**: Depends on T005. Uses the same reconciler test file as US1
- **User Story 3 (Phase 5)**: Depends on US2, because T015 rewrites the tests T006 and T007 added and T016 deletes the type T007 constructs
- **Polish (Phase 6)**: Depends on US3

### User Story Dependencies

- **User Story 1 (P1)**: First increment. After it, checks run without listing the kind, and a library row keeps the feed. The CRD is still installed
- **User Story 2 (P1)**: Request paths stop using the CR count. Independently testable with the API harness once T005 has landed. Not safe to write in parallel with US1
- **User Story 3 (P2)**: Removes the kind. Independently testable with the retire envtest and `helm template` once the Go type is gone

### Within Each User Story

- Tests are written first and fail for the reason named in the task
- US1: T003 and T004 before T005
- US2: T006 and T007 before T008 and T009; T010 after both callers are gone
- US3: T011 before T013; T013 before T014; T015 before T016; T017 and T018 after T016; T019 after T014; T012 passes only after T017, T018, and T019

### Parallel Opportunities

- T003 and T004 touch one file; write them together, not as two agents
- T007 can be written while T006 is written (different test files)
- T008 and T009 touch different files and can be implemented together
- T011 and T012 can be written together
- T017 and T018 can be implemented together
- T020 can be written while T019 is written

---

## Parallel Example: User Story 2

```bash
# Tests in different files, after US1:
Task: "T006 library-count removal in internal/controller/feed_controller_test.go"
Task: "T007 last-follower API and sync tests in test/api/"

# Request GC after those tests exist:
Task: "T008 Delete and releaseFeed in internal/api/handlers/subscriptions.go"
Task: "T009 doUnsubscribe in internal/api/greader/subscription_edit.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2
2. Complete Phase 3
3. Stop and run the controller suite. Feeds check without listing Subscription, a library row keeps the feed, and a nil store does not delete feeds. The CRD may still be installed

### Incremental Delivery

1. Setup + Foundational → the process no longer watches the kind
2. User Story 1 → checks survive a missing kind (MVP)
3. User Story 2 → the last follower removes the feed from the reader and from sync
4. User Story 3 → the chart deletes the kind on upgrade
5. Polish → quickstart sections 1–3

### Parallel Team Strategy

One implementer, in order. US2 and US3 edit the US1 test file and then delete the type, so a second implementer on a later story will conflict.

---

## Notes

- [P] tasks = different files, no unfinished dependency
- [US1], [US2], and [US3] map to spec.md in that order
- Do not rewrite `specs/001-feed-ingestion/`
- Do not change reader, OPML, or Google Reader request shapes
- The retire testdata CRD is a fixture for envtest. It is not installed by the chart
- Commit after each task or logical group
