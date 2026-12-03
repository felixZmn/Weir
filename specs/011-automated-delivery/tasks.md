---
description: "Task list for automated image and chart publication"
---

# Tasks: Automated Delivery

**Input**: Design documents from `/specs/011-automated-delivery/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/delivery.md, contracts/dependencies.md, contracts/consumer.md, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md sections 1 and 2, and constitution XIII require them. Write each package's tests before the code that makes them pass. No Playwright test and no live cluster test. `make web-e2e` is not a merge gate.

**Organization**: US1 and US2 are both P1. US1 publishes signed images. US2 adds the chart release and the consumer install text. US3 is P2 and only adds Dependabot. US1 and US2 both edit `.github/workflows/delivery.yml`, so the chart push follows the image push. US3 does not.

**Release note**: The short release description belongs in `README.md`, after `## Build`. T014 writes it. T011 only changes `## Install` and the chart README.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1, US2, US3 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- Decision library: `hack/release/` inside the existing Go module `github.com/felix/weir`
- Workflow: `.github/workflows/delivery.yml`
- Dependencies: `.github/dependabot.yml`
- Chart: `charts/weir/`
- Reader docs: `README.md` and `charts/weir/README.md`
- Contracts: `specs/011-automated-delivery/contracts/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Add the release package without a new module, a new runtime, or Renovate.

- [x] T001 Create `hack/release/doc.go` with `package release`. The package comment states that this package chooses the next chart version and which artifacts publish, and that it does not call ko, Helm, cosign, or the GitHub API. Do not add a `go.mod` under `hack/`, do not add a dependency to the root `go.mod`, and do not add `renovate.json` or a Renovate workflow

**Checkpoint**: `hack/release` is part of module `github.com/felix/weir`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Version marks, path decisions, the planner command, and the verify job that every publication uses.

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [x] T002 [P] Create `hack/release/version_test.go`. Test `Next` and `SevereMark`. `Next("0.1.0", "")` is `0.1.1`. `Next("0.1.4", "incompatible")` is `0.2.0`. `Next("0.4.2", "breaking")` is `1.0.0`. `Next("1.2.3", "breaking")` is `2.0.0`. `Next("1.2.3", "incompatible")` is `1.3.0`. An unknown mark or an unparsable current version returns an error. `SevereMark` returns `breaking` when the labels contain `release:breaking` or a message contains a `Release-As: breaking` trailer, returns `incompatible` for `release:incompatible` or `Release-As: incompatible`, and returns `breaking` when both marks are present. No mark returns an empty string. Expected to fail before T004

- [x] T003 [P] Create `hack/release/decide_test.go`. Test `Decide` against the path classes in `specs/011-automated-delivery/data-model.md`. Operator inputs are `cmd/main.go`, `api/`, `internal/controller/`, `internal/fetch/`, `internal/icon/`, `internal/metrics/`, `internal/parse/`, `internal/retire/`, `internal/sanitize/`, `internal/schedule/`, `internal/store/`, `internal/urlhash/`, `go.mod`, `go.sum`, `Makefile`, and `hack/ko-build.sh`. API inputs are `cmd/api/`, `internal/api/`, `internal/opml/`, `internal/secrethash/`, `internal/store/`, `web/`, `go.mod`, `go.sum`, `Makefile`, and `hack/ko-build.sh`. `charts/weir/` makes the chart a candidate and does not by itself build an image. Ignored paths are `specs/`, `.specify/`, `.opencode/`, `.github/`, `test/`, `db/`, root `README.md`, and other root markdown; those alone publish nothing, including when `HasRelease` is false. A push that contains both `specs/` and `web/` still builds the API. `internal/store/` builds both images. An unclassified path returns an error and publishes nothing. When a built digest equals the previous digest, that image is not published. When no release exists and the push qualifies, both images are built and published. A chart candidate publishes the chart even if both digests match the previous release. Expected to fail before T005

- [x] T004 Implement `Next(current, mark string) (string, error)` and `SevereMark(labels, messages []string) string` in `hack/release/version.go` so T002 passes. Unmarked increments patch. `incompatible` increments minor and sets patch to 0. `breaking` increments major and sets minor and patch to 0. Do not treat `0.y.z` as a special case beyond that rule: breaking `0.4.2` is `1.0.0`

- [x] T005 Implement `Decide` in `hack/release/decide.go` so T003 passes. Accept the path list, whether a release already exists, whether the chart tree changed since that release, and the previous and candidate digests. Return which images to build, which images to publish, and whether to publish the chart. Building is path classification. Publishing an image requires a candidate digest different from the previous one, or no previous release. Do not shell out

- [x] T006 Add `hack/release/cmd/plan/main.go`, package `main`, importing `github.com/felix/weir/hack/release`. Flags: `--current`, repeatable `--label`, repeatable `--message`, repeatable `--path`, `--previous-operator`, `--previous-api`, `--operator-digest`, `--api-digest`, `--chart-changed`, `--has-release`. Print one JSON object with `next`, `mark`, `buildOperator`, `buildApi`, `publishOperator`, `publishApi`, and `publishChart`. Exit non-zero, with `publishChart` false, when `Decide` returns an unclassified path or `Next` rejects the version. Do not log into a registry

- [x] T007 Create `.github/workflows/delivery.yml` with workflow `permissions: {}`. Trigger `pull_request` and `push` to `main` only. Do not add `pull_request_target`, `workflow_dispatch`, or a tag trigger. The verify job sets `timeout-minutes: 10`, requests only `contents: read`, uses Go 1.27.4 and Node 22, installs Helm and the envtest assets, and runs `ENVTEST=1 make test`, `make web-test`, `helm lint charts/weir`, `helm template weir charts/weir --namespace weir --set auth.issuer=https://idp.example/application/o/weir/ --set auth.audience=weir-reader`, and `go test ./hack/release/ ./charts/weir/ -count=1`. Do not run `make web-e2e`. Pin third-party actions to a commit SHA with the release tag in a same-line comment. No publish job in this task

**Checkpoint**: `go test ./hack/release/ -count=1` passes. A pull request would run verify and would not publish

---

## Phase 3: User Story 1 — Publish images when they change (Priority: P1) 🎯 MVP

**Goal**: An accepted change on `main` that affects a shipped component produces signed images, and a change that affects neither image publishes nothing. Until a release records the previous digests, this story cannot yet keep one image unchanged.

**Independent Test**: A `specs/` commit pushes nothing. The first qualifying push, with no release recorded, signs both images, because there is no previous digest to copy. `cosign verify` succeeds with the `delivery.yml` identity, and neither image is tagged `latest`. Keeping the unchanged image back is spec scenario 2 and is checked at the US2 checkpoint, not here.

### Implementation for User Story 1

- [x] T008 [US1] Add the publish job to `.github/workflows/delivery.yml`. It `needs: verify`, sets `timeout-minutes: 15`, and runs only when `github.event_name == 'push'`, `github.ref == 'refs/heads/main'`, and `github.repository == 'felixZmn/Weir'`. Job concurrency group `publish` with `cancel-in-progress: false`; do not set that group on the workflow. Permissions for this story are `contents: read`, `packages: write`, and `id-token: write`. T012 replaces `contents: read` with `contents: write` when the job creates the Release. Install ko, cosign, and crane. Log in to `ghcr.io` with `GITHUB_TOKEN`. Diff `${{ github.event.before }}` `${{ github.sha }}` for the path list. Run `go run ./hack/release/cmd/plan` with those paths, `has-release=false` for this story, and empty previous digests. T012 is what starts passing the real release digests. When `buildOperator` is true, run `KO_DOCKER_REPO=ko.local ko build ./cmd --bare --push=false`. When `buildApi` is true, run the web build and `KO_DOCKER_REPO=ko.local GOFLAGS=-tags=weirweb ko build ./cmd/api --bare --push=false`. Do not run a bare `ko build ./cmd/api` without that flag, and do not let ko push. Push the local image with crane using only the work tag `operator-<full git commit>` or `api-<full git commit>` on `ghcr.io/felixzmn/weir`. Do not pass `latest`. Sign with `cosign sign --yes` on `ghcr.io/felixzmn/weir@<digest>`, then `cosign verify` with certificate identity `https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main` and issuer `https://token.actions.githubusercontent.com`. If verification fails, delete the work tag and fail. If the work tag already exists and the digest verifies, reuse it and do not push another manifest. If the plan publishes nothing, exit 0. Do not run `helm push`, do not create a GitHub Release, and do not contact a Kubernetes API

**Checkpoint**: US1 is independently functional. Images are signed and the chart consumers follow is still unchanged

---

## Phase 4: User Story 2 — Publish the chart for automatic upgrades (Priority: P1)

**Goal**: A qualifying change publishes one immutable chart version whose default image references are the digests from that same publication. Consumers install it without setting image tags.

**Independent Test**: `helm template` with an empty digest renders `repository:tag`, and a set digest renders `repository@sha256:…`. The API does not inherit the operator digest. The migration image stays `postgres:16-alpine`. After a reader-only publication, with a previous release already recorded, `helm show values` of the new OCI version shows the new API digest and the previous operator digest. That is spec scenario 2.

### Tests for User Story 2

- [x] T009 [P] [US2] Create `charts/weir/digest_test.go` in package `chart_test`, skipping when `helm` is not on `PATH`, using the same `helm template` invocation as `charts/weir/retire_chart_test.go`. With empty digests, the operator Deployment, the API Deployment, and the retire job render `ghcr.io/felixzmn/weir:latest` (the API inherits the repository and the tag). With `image.digest=sha256:abc` and `api.image.digest=sha256:def`, those two workloads render `ghcr.io/felixzmn/weir@sha256:abc` and the API renders `ghcr.io/felixzmn/weir@sha256:def`. The API must not render `sha256:abc`. The migration job still renders `postgres:16-alpine`. Expected to fail before T010

### Implementation for User Story 2

- [x] T010 [US2] Add `digest: ""` under `image` and under `api.image` in `charts/weir/values.yaml`. Leave `image.tag` as `latest` and leave `migration.image` as `postgres` / `16-alpine`. In `charts/weir/templates/deployment.yaml` and `charts/weir/templates/retire-subscription-crd-job.yaml`, render `{{ .Values.image.repository }}@{{ .Values.image.digest }}` when `image.digest` is non-empty, otherwise `repository:tag`. In `charts/weir/templates/deployment-api.yaml`, choose the repository as `api.image.repository` or else `image.repository`. Use `api.image.digest` when set, else `api.image.tag` when set, else `image.tag`. Do not fall back to `image.digest`

- [x] T011 [P] [US2] Update `## Install` in `README.md` and the install guidance in `charts/weir/README.md` to the consumer contract in `specs/011-automated-delivery/contracts/consumer.md`. The published install is `helm upgrade --install weir oci://ghcr.io/felixzmn/weir/charts/weir --version <version>` with namespace, issuer, and audience, and without `image.tag` or `api.image.tag`. State that a checkout of `charts/weir` still renders `repository:tag` when `digest` is empty. Keep the existing OIDC, NetworkPolicy, and database-secret guidance

- [x] T012 [US2] Extend the publish job in `.github/workflows/delivery.yml` so a qualifying plan packages and publishes the chart after image signing. Replace the job permission `contents: read` from T008 with `contents: write`; that write is only for creating the GitHub Release. Read the newest GitHub Release whose tag matches `v<semver>`. If none exists, `--current` is the `version` in `charts/weir/Chart.yaml` (`0.1.0`) and `--has-release=false`. Otherwise `--current` is that release version, `--has-release=true`, and the previous digests and source commit come from the release body lines `source:`, `operator:`, and `api:`. A missing line on that release fails the job. `--chart-changed` is true when `charts/weir/` differs between the recorded source commit and `github.sha`. For each commit in `${{ github.event.before }}`..`${{ github.sha }}`, read associated pull-request labels from `GET /repos/felixZmn/Weir/commits/{sha}/pulls` and pass `release:breaking` and `release:incompatible` to the planner as `--label`. Also pass each commit message as `--message` so `Release-As: breaking` and `Release-As: incompatible` trailers count. The most severe mark wins. Package a temporary copy only: `helm package` with `--version` and `--app-version` both set to `next`, and with `image.digest` and `api.image.digest` set to the digests this publication offers, copying a previous digest forward when that image is unchanged. Do not commit the temporary chart. If `oci://ghcr.io/felixzmn/weir/charts/weir` does not have `next`, `helm push` to `oci://ghcr.io/felixzmn/weir/charts` and sign the chart digest with the same identity as an image. If `next` is already present and `cosign verify` succeeds, do not push and do not overwrite it. If `next` is present and verification fails, fail without pushing and without creating a Release. Create GitHub Release `v<next>` only after the chart signature verifies, including when this attempt found the chart already signed. The body is exactly `source: <full git commit>`, `operator: ghcr.io/felixzmn/weir@sha256:<digest>`, `api: ghcr.io/felixzmn/weir@sha256:<digest>`, and `chart: ghcr.io/felixzmn/weir/charts/weir@sha256:<digest>`. Do not move `migration.image`. Do not deploy to a cluster

**Checkpoint**: US1 and US2 both work. A chart version consumers can install exists, and a failed chart step does not replace the previous release

---

## Phase 5: User Story 3 — Propose dependency updates (Priority: P2)

**Goal**: Newer direct dependencies appear as separate reviewable pull requests, including security fixes, without changing `main` or the published chart until a maintainer merges them.

**Independent Test**: `.github/dependabot.yml` lists `gomod` at `/`, `npm` at `/web`, and `github-actions` at `/`, each weekly with an open pull request limit of 20. It has no groups and no `helm` or `docker` ecosystem. A dependency pull request cannot run the publish job.

### Implementation for User Story 3

- [x] T013 [US3] Create `.github/dependabot.yml` at version 2 with three updates: `package-ecosystem: gomod` directory `/`, `package-ecosystem: npm` directory `/web`, and `package-ecosystem: github-actions` directory `/`. Each schedule interval is `weekly` and each `open-pull-requests-limit` is 20. Do not set `groups`, `multi-ecosystem-groups`, or `ignore`. Do not add `helm` or `docker`. Do not add Renovate. Leave the version-update cooldown at GitHub's default. Security pull requests stay on GitHub's separate alert path, which T016 turns on; do not encode that setting in this file

**Checkpoint**: US3 is independently functional. Proposals are defined, and publication still happens only from `main`

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Explain the release in the reader README, then run the local quickstart.

- [x] T014 Add a `## Release` section to `README.md` immediately after `## Build`. Keep it to about four short paragraphs, in the same voice as the rest of that file, not a workflow dump. Cover: a change on `main` is verified and then published only when an image or the chart changed; docs, specs, and workflow-only edits publish nothing; chart `version` and `appVersion` move together; an ordinary change increments the patch number; pull-request label `release:incompatible` or commit trailer `Release-As: incompatible` increments the minor number; `release:breaking` or `Release-As: breaking` increments the major number, and the first breaking release from `0.y.z` is `1.0.0`; GitHub Release `vX.Y.Z` records the source commit and the operator and API digests; install that version from `oci://ghcr.io/felixzmn/weir/charts/weir` without setting image tags; verify a digest with cosign against the `delivery.yml` workflow on `main` before install; Dependabot opens one pull request per Go module, npm package, or GitHub Action, and those proposals publish nothing until merged; this repository does not upgrade a live cluster. Do not repeat the install command already written by T011

- [x] T015 Run `specs/011-automated-delivery/quickstart.md` sections 1 and 2 from the repository root: `go test ./hack/release/ ./charts/weir/ -count=1`, `ENVTEST=1 make test`, `make web-test`, `helm lint charts/weir`, and `helm template`. Confirm the version examples, the path examples, and the digest render described in section 1

- [ ] T016 After `delivery.yml` and `dependabot.yml` are on `main` of `felixZmn/Weir`, complete quickstart.md sections 3 through 5. Turn on the dependency graph, Dependabot alerts, and Dependabot security updates. Require the verify job on `main`, and do not add a required reviewer or an environment wait to the publish job. Confirm a reader-only commit publishes a new signed API digest, keeps the previous operator digest, and leaves `migration.image` unchanged, within 30 minutes. Confirm a `specs/` commit creates no Release. Do not point the workflow at a cluster

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on T001. Blocks US1 and US2
- **US1 (Phase 3)**: Depends on Phase 2. No dependency on US2 or US3
- **US2 (Phase 4)**: T009 and T011 depend only on Phase 2. T010 depends on T009. T012 depends on T008 and T010 because it extends the same publish job after image signing
- **US3 (Phase 5)**: Depends on Phase 1 only. It does not import `hack/release` and can proceed beside Phase 2 and US1
- **Polish**: T014 after T011. T015 after T004, T005, T010, and T012. T016 after the workflow and Dependabot file are on `main`

### User Story Dependencies

- **US1 (P1)**: First publication increment. Images only
- **US2 (P1)**: Chart rendering can be built beside US1. The OCI push waits for US1's publish job
- **US3 (P2)**: Independent of both publication stories

### Within Each User Story

- Tests in T002, T003, and T009 are written to fail before T004, T005, and T010
- The planner command is in place before the workflow calls it
- Image signing is in place before the chart is allowed to reference a new digest
- The GitHub Release is created only after the chart signature verifies

### Parallel Opportunities

- T002 and T003 can run together
- T004 and T005 can run together after those tests exist
- T009 and T011 can run together, and both can run beside T008
- T013 can run beside Phase 2 and US1

---

## Parallel Example: User Story 2

```bash
# Chart render test and the consumer install text, different files:
Task: "Create charts/weir/digest_test.go"
Task: "Update README.md Install and charts/weir/README.md"

# After the digest test exists, templates and the image workflow can still be different files:
Task: "Add digest rendering in charts/weir/templates and charts/weir/values.yaml"
Task: "Add the image publish job in .github/workflows/delivery.yml"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2
2. Complete T008
3. Stop and validate US1: a component change signs a new digest, and a docs change publishes nothing

### Incremental Delivery

1. Setup and foundational tests, planner, and verify job
2. US1 signs images on `main`
3. US2 pins those digests into an OCI chart and records the GitHub Release
4. US3 opens dependency proposals
5. T014 adds the short `## Release` section to `README.md`
6. T016 is the live check after merge, not part of the local MVP

### Parallel Team Strategy

1. One person completes T001 through T007
2. Then, in parallel: image publish (T008), chart render and install docs (T009, T010, T011), Dependabot (T013)
3. T012 waits until the image job and the digest fields both exist

---

## Notes

- Do not store a cosign key, a personal access token, or a kubeconfig in the repository
- Do not publish from a fork or from a pull request
- Do not build or tag `postgres` or the migration helper
- The release description in `README.md` stays short; the workflow file is the runbook
