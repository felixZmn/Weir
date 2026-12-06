---

description: "Task list for the versioned release pipeline"
---

# Tasks: Versioned Release Pipeline

**Input**: Design documents from `/specs/012-versioned-release-pipeline/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/pipeline.md, contracts/decision.md, contracts/artifacts.md, quickstart.md

**Tests**: Included. The plan requires them: version, path, and commit rules are Go tests, chart defaults are Helm tests, and idempotency and conflict behavior are tested against a real local registry (Constitution XIII).

**Organization**: Tasks are grouped by user story. The release decision is shared, so Phase 2 builds a thin decision engine that handles tag discovery, reuse, covered commits, and forced bumps. US1 can then be exercised end to end through a forced manual start. US2 and US3 add the automatic rules on top.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on unfinished tasks)
- **[Story]**: Which user story the task belongs to (US1 to US6)
- Every task names the exact file path

## Path Conventions

Single repository. Go decision code in `hack/release/`, registry orchestration in `hack/release/publish.sh`, workflows in `.github/workflows/`, chart in `charts/weir/`. The module path is `github.com/felix/weir`.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Confirm the starting point. No files change.

- [X] T001 Run `go test ./hack/release/ ./charts/weir/ -count=1` and `helm lint charts/weir` from the repository root and record that both pass before any edit
- [X] T002 Run `git tag --merged main --list 'v[0-9]*.[0-9]*.[0-9]*'` and confirm `v0.1.1` is reachable, so the first release under this feature continues from it (spec FR-014)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Replace the feature-011 mark and per-component classifier with the new decision engine skeleton and its git reader.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 Rewrite `hack/release/version.go`: remove `Next`, `SevereMark`, and `trailer`; keep `parseVersion`; add `Apply(version, level string) (string, error)` where level is `major`, `minor`, or `patch`. `major` gives `(M+1).0.0`, `minor` gives `M.(m+1).0`, `patch` gives `M.m.(p+1)`. An unknown level is an error. Versions must match `MAJOR.MINOR.PATCH` with no leading zeros
- [X] T004 Delete `hack/release/decide.go` and `hack/release/decide_test.go` (the feature-011 operator/api/chart classifier and digest planner) and update `hack/release/doc.go` to say the package decides whether a release happens and which version it gets, without calling ko, Helm, cosign, or the GitHub API
- [X] T005 Create `hack/release/evaluate.go` with types `Commit{SHA, Author, Message string; Paths []string}`, `Input{Last, Head string; Covered bool; Force string; Commits []Commit}`, `CountedCommit{SHA, Subject, Kind string}`, and `Decision{Action, Version, Bump string; Forced bool; Reason string; Commits []CountedCommit}`, plus `Evaluate(Input) (Decision, error)`. Implement only these rules from `contracts/decision.md`: rule 1 (`Head` set gives `action=reuse`, `Force` ignored), rule 2 (`Covered` gives `action=none`), rule 5 (`Force` set gives `action=release` at that level), and rule 8 (apply the bump to `Last`, default `Last` is `0.0.0`). Auto mode with `Force` empty returns an error until US2 and US3 land
- [X] T006 [P] Rewrite `hack/release/version_test.go` for `Apply`: patch, minor zeroes patch, major zeroes minor and patch, `0.0.0` baseline, unknown level, and malformed versions (`1.2`, `01.2.3`, `1.2.x`)
- [X] T007 [P] Create `hack/release/evaluate_test.go` covering reuse (ignores `Force`), covered gives none, forced `major`, `minor`, and `patch` from `1.4.2`, forced from no tag giving `0.1.0` for minor, and auto mode returning an error
- [X] T008 Create `hack/release/git.go` with functions that call the `git` binary in a given directory: `ReleaseTags(dir, sha)` listing `git tag --merged <sha>` filtered to `^v[0-9]+\.[0-9]+\.[0-9]+$` and returning the highest by version (not the nearest), `HeadTag(dir, sha)` using `git tag --points-at`, `Covered(dir, sha)` using `git tag --contains` with the same filter and excluding tags that point at `sha`, and `CommitsSince(dir, lastTag, sha)` using `git rev-list --no-merges <lastTag>..<sha>` (all commits when no tag) and reading author, full message, and `git diff-tree --root --no-commit-id --name-only -r` for each. Pre-release names such as `v1.2.3-rc1` and hand-made names are ignored
- [X] T009 [P] Create `hack/release/git_test.go` that builds a throwaway repository with `git init` in `t.TempDir()` and tests: highest tag wins over nearest, `v1.2.3-rc1` and `foo` tags are ignored, `HeadTag` finds a tag on the commit, `Covered` is true only when a newer tag contains the commit, `CommitsSince` excludes merge commits, includes the root commit when no tag exists, and lists renamed and deleted paths
- [X] T010 Rewrite `hack/release/cmd/plan/main.go`: flags `--sha` (required) and `--bump` (default `auto`, values `auto`, `major`, `minor`, `patch`), a `--dir` flag defaulting to the current directory. It uses `git.go` to build `Input`, calls `Evaluate`, and prints one JSON object with fields `action`, `version`, `bump`, `forced`, `reason`, and `commits` to stdout. Diagnostics go to stderr. Any error exits 1 and prints no decision, and an error never prints `action: release`

**Checkpoint**: The decision CLI runs, handles reuse, covered, and forced starts, and refuses auto mode. User story work can begin.

---

## Phase 3: User Story 1 - Merge shipping work and get a matching image and chart (Priority: P1) 🎯 MVP

**Goal**: A release run builds both images as `X.Y.Z`, publishes a chart `X.Y.Z` whose default image tags are `X.Y.Z`, signs everything, and only then creates tag `vX.Y.Z` and a GitHub Release. Nothing is committed to `main`.

**Independent Test**: Start `delivery` manually on `main` with `bump: patch` (forced, so no automatic rules are needed). Confirm images and chart exist at the same new version, `helm template` of the pulled chart shows `…/operator:X.Y.Z` and `…/api:X.Y.Z`, tag and Release exist on the commit, signatures verify, and `Chart.yaml` in the repository is unchanged. Chart defaults can also be checked without a registry (quickstart section 2).

### Tests for User Story 1

> **NOTE: Write this test first and confirm it fails before the chart changes**

- [X] T011 [US1] Rewrite `charts/weir/digest_test.go` for the new defaults: plain `helm template charts/weir` renders operator and retire Job images as `ghcr.io/felixzmn/weir/operator:0.0.0-dev` and the API image as `ghcr.io/felixzmn/weir/api:0.0.0-dev`; a package made with `helm package charts/weir --version 9.9.9 --app-version 9.9.9` into `t.TempDir()` and rendered from the `.tgz` shows `:9.9.9` for all three; `--set image.tag=1.2.3` and `--set api.image.tag=4.5.6` override per image; `--set image.digest=sha256:abc` and `--set api.image.digest=sha256:def` render `repo@sha256:…` and the API does not take the operator digest; the migration image stays `postgres:16-alpine` in every case. Skip when `helm` is not on `PATH`, as the current test does

### Implementation for User Story 1

- [X] T012 [P] [US1] Set the placeholder in `charts/weir/Chart.yaml`: `version: 0.0.0-dev` and `appVersion: "0.0.0-dev"`
- [X] T013 [P] [US1] Edit `charts/weir/values.yaml`: `image.repository: ghcr.io/felixzmn/weir/operator`, `image.tag: ""`, `api.image.repository: ghcr.io/felixzmn/weir/api`, `api.image.tag: ""`. Keep `digest`, `pullPolicy`, `pullSecrets` (`regcred`), and `migration.image` exactly as they are. Update the header comment to say an empty tag means the chart's appVersion
- [X] T014 [US1] Add a helper in `charts/weir/templates/_helpers.tpl`, for example `weir.image`, that takes the root context, a repository, a tag, and a digest and prints `repo@digest` when the digest is set, else `repo:tag` when the tag is set, else `repo:<.Chart.AppVersion>`
- [X] T015 [P] [US1] Use the helper for the operator image in `charts/weir/templates/deployment.yaml`
- [X] T016 [P] [US1] Use the helper for the API image in `charts/weir/templates/deployment-api.yaml`, keeping the existing fallback so an empty `api.image.repository` still falls back to `image.repository`, and an empty `api.image.tag` takes `appVersion` rather than the operator's tag
- [X] T017 [P] [US1] Use the helper for the operator image in `charts/weir/templates/retire-subscription-crd-job.yaml`
- [X] T018 [US1] Run `go test ./charts/weir/ -count=1` and `helm lint charts/weir` and fix `charts/weir/templates/` until `TestDigestRender` from T011 passes
- [X] T019 [US1] Rewrite the head of `hack/release/publish.sh`: `set -euo pipefail`, required inputs `GITHUB_SHA`, `GITHUB_TOKEN`, `GITHUB_REPOSITORY`, and version and decision-JSON path as arguments. Constants: `REGISTRY` defaulting to `ghcr.io/felixzmn/weir`, certificate identity `https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main`, issuer `https://token.actions.githubusercontent.com`. Define a `step` function that prints the step name and artifact reference before each action and a `fail` function that prints the failed step and artifact and exits 1 (spec FR-029). Define test seams `COSIGN` (default `cosign`) and a build-hook variable, both honored only when `GITHUB_ACTIONS` is unset. Log in to GHCR with `crane auth login` and `helm registry login` using `GITHUB_TOKEN`. Remove every use of `GITHUB_EVENT_BEFORE`, `gh release list`, release labels, and `plan` digest handling
- [X] T020 [US1] In `hack/release/publish.sh`, add the image function for `operator` and `api` into `${REGISTRY}/operator` and `${REGISTRY}/api`: for `api`, run `cd web && npm ci && npm run build` first; build locally with `KO_DOCKER_REPO=ko.local ko build ./cmd --bare --push=false` (API: `GOFLAGS=-tags=weirweb ko build ./cmd/api --bare --push=false`), `docker save`, `crane push` the tarball to tag `sha-<first 12 hex of GITHUB_SHA>` first, then `crane tag` the same digest as `X.Y.Z`. Add the `org.opencontainers.image.source` label with ko's `--image-label` if 0.17.1 supports it, otherwise with `crane mutate --label` before the final tags (plan research: package linking). Sign the digest with `${COSIGN} sign --yes` and verify it with `cosign verify` using the identity and issuer constants. This task implements only the case where neither tag exists; the other cases are US4
- [X] T021 [US1] In `hack/release/publish.sh`, add the chart step: copy `charts/weir` to `mktemp -d`, add `annotations."org.opencontainers.image.revision": <full GITHUB_SHA>` to the copy's `Chart.yaml`, run `helm package <copy> --version X.Y.Z --app-version X.Y.Z --destination <tmp>`, `helm push` to `oci://${REGISTRY}/charts`, take the digest from the push output (fail if none), then sign and verify `${REGISTRY}/charts/weir@<digest>`. Do not edit `charts/weir/Chart.yaml` or `charts/weir/values.yaml` in the working tree
- [X] T022 [US1] In `hack/release/publish.sh`, add the final Release step: build the notes file with sections `## Changes` (one `- <short sha> <subject>` line per counted commit from the decision JSON, read with `jq`), `## Images` (operator and api as `repo:X.Y.Z@sha256:…`), `## Chart` (`oci://…/charts/weir --version X.Y.Z (sha256:…)`), and `## Verify` (the cosign command with identity and issuer), then `gh release create vX.Y.Z --target "$GITHUB_SHA" --title vX.Y.Z --notes-file <file>`. This is the only place a tag is created and it runs after every image and the chart are signed and verified (spec FR-017, FR-018)
- [X] T023 [US1] Edit the `publish` job in `.github/workflows/delivery.yml`: add `workflow_dispatch` with a `bump` input of type `choice` (`auto`, `major`, `minor`, `patch`; default `auto`); run on `push` or `workflow_dispatch` to `refs/heads/main` in `felixZmn/Weir` only; checkout with `fetch-depth: 0` and tags; remove `pull-requests: read` and the `GITHUB_EVENT_BEFORE` env; keep `contents: write`, `packages: write`, `id-token: write`, the `publish` concurrency group, and `cancel-in-progress: false`; install Go, Node, Helm, cosign, ko, and crane as today; run `go run ./hack/release/cmd/plan --sha "$GITHUB_SHA" --bump "<input or auto>"`, write the reason to `$GITHUB_STEP_SUMMARY`, stop successfully when `action` is `none`, otherwise call `hack/release/publish.sh <version> <decision.json>`. Change the verify job's `go test ./hack/release/ ./charts/weir/` to `go test ./hack/release/... ./charts/weir/`
- [X] T024 [US1] Update `hack/release/publish.sh` and the `plan` CLI so the `action: reuse` case runs the same publish steps (the artifact skip rules arrive in US4), and confirm by reading the script that no step commits, pushes a branch, or edits a tracked file

**Checkpoint**: US1 works for a forced start. Chart defaults pass without a registry. The first live validation is quickstart section 5, steps 2 and 8.

---

## Phase 4: User Story 2 - Quiet when nothing ships; safe on pull requests (Priority: P1)

**Goal**: Docs, spec, test, and tooling-only merges publish nothing. `[skip release]` commits never contribute. Pull requests build and validate but cannot publish.

**Independent Test**: A docs-only commit gives `action: none`. A shipping commit with `[skip release]` gives `none`. A pull request runs `verify` and `build-check`, with no registry login and no write permission.

### Tests for User Story 2

- [X] T025 [P] [US2] Create `hack/release/paths_test.go` with a table over `contracts/decision.md`: each prefix (`specs/`, `.specify/`, `.cursor/`, `.claude/`, `.opencode/`, `.github/`, `hack/`, `test/`, `tests/`, `testdata/`) is non-shipping; `README.md`, `docs/x.md`, and `charts/weir/README.md` are non-shipping; `internal/store/store_test.go` is non-shipping; `internal/store/store.go`, `cmd/main.go`, `Makefile`, `go.mod`, `go.sum`, `charts/weir/Chart.yaml`, `web/package-lock.json`, `.gitignore`, and an unknown top-level `newdir/file.txt` all ship; a path that only contains a prefix as a substring (`mytest/x.go`, `contest/y.go`) ships
- [X] T026 [P] [US2] Extend `hack/release/evaluate_test.go`: all-non-shipping commits give `none` with a reason naming the counted and shipping counts; shipping plus non-shipping paths in one commit gives `release`; a commit containing `[skip release]` (any case) adds no path and is absent from `commits`; a skipped shipping commit plus a counted docs commit gives `none`; a skipped commit plus a counted shipping commit gives `release` and lists only the counted one; commit type `docs`, `chore`, `ci`, and `test` touching a shipping path still gives `release` (spec FR-007)
- [X] T027 [P] [US2] Extend `hack/release/git_test.go` with a case that runs the CLI logic against a temporary repository whose only post-tag commit changes `README.md` and expects `none`, and one whose only post-tag commit changes `internal/x.go` with message `[skip release] fix: x` and expects `none`

### Implementation for User Story 2

- [X] T028 [US2] Create `hack/release/paths.go` with `Shipping(path string) bool` and `AnyShipping(paths []string) bool` implementing the non-shipping list in `contracts/decision.md`: directory prefixes `specs/`, `.specify/`, `.cursor/`, `.claude/`, `.opencode/`, `.github/`, `hack/`, `test/`, `tests/`, `testdata/`, the suffix `.md` at any depth, and the suffix `_test.go` at any depth. Everything else ships, including unknown paths. Never return an error
- [X] T029 [US2] In `hack/release/evaluate.go`, implement rules 3, 4, and 6 of `contracts/decision.md`: drop commits whose message contains `[skip release]` case-insensitively, mark a commit shipping when `AnyShipping` is true, return `none` with a reason when no counted commit ships, and otherwise return `release` at patch level for now (US3 replaces the fixed level). Auto mode no longer returns an error. Update the expectations in T007 that assumed the error
- [X] T030 [US2] Add a `build-check` job to `.github/workflows/delivery.yml` with `permissions: contents: read` that runs on `pull_request`, `push`, and `workflow_dispatch`: checkout, set up Go and Node, install ko, `make web-build`, `KO_DOCKER_REPO=ko.local ko build ./cmd --bare --push=false`, `KO_DOCKER_REPO=ko.local GOFLAGS=-tags=weirweb ko build ./cmd/api --bare --push=false`, and `helm package charts/weir --version 0.0.0-check --app-version 0.0.0-check --destination "$RUNNER_TEMP/chart"`. No login step and no `docker push`
- [X] T031 [US2] In `.github/workflows/delivery.yml`, make `publish` depend on `needs: [verify, build-check]`, and re-read the file to confirm that `pull_request` runs get no job with `packages`, `id-token`, or `contents: write`, that no job uses `pull_request_target`, and that the repository condition `github.repository == 'felixZmn/Weir'` is on `publish`

**Checkpoint**: Quiet merges and PRs behave as specified. US1 still works for forced starts and now also for automatic shipping changes at patch level.

---

## Phase 5: User Story 3 - Version is derived from commits, not typed (Priority: P1)

**Goal**: The bump follows conventional commits: `feat` gives minor, `!` or `BREAKING CHANGE` gives major, everything else patch, highest wins.

**Independent Test**: With last tag `v1.4.2`, run the CLI against temporary repositories containing a `fix:`, a `feat:`, a `feat!:`, a `BREAKING CHANGE:` footer, and a free-form commit, each touching `internal/x.go`, and confirm `1.4.3`, `1.5.0`, `2.0.0`, `2.0.0`, and `1.4.3`.

### Tests for User Story 3

- [X] T032 [P] [US3] Create `hack/release/commits_test.go` with a table over `contracts/decision.md`: `fix: x`, `chore: x`, `docs: x`, `refactor(core): x`, `perf: x`, `ci: x`, and `update stuff` give `other`; `feat: x`, `FEAT: x`, and `feat(api): x` give `feature`; `feat!: x`, `fix(api)!: x`, and a body line `BREAKING CHANGE: removes x` or `BREAKING-CHANGE: x` give `breaking`; a squash body line `* feat: add y` does not make a `fix:` header a feature; author `dependabot[bot]` or `renovate[bot]`, or scope `deps` or `deps-dev`, gives `other` even with `!` in the header and `BREAKING CHANGE:` quoted in the body; a non-bot commit with a body that says `BREAKING CHANGE` mid-line (not at line start) gives `other`
- [X] T033 [P] [US3] Extend `hack/release/evaluate_test.go` with bump cases from `1.4.2`: patch-only gives `1.4.3`, one `feature` gives `1.5.0`, one `breaking` gives `2.0.0` regardless of other commits, mixed commits take the highest, no tag baseline `0.0.0` with a `fix:` gives `0.0.1`, `feat:` gives `0.1.0`, and `feat!:` gives `1.0.0`; a docs-only `feat:` commit alongside a shipping `fix:` commit bumps minor because it counts; a skipped `feat!:` commit does not raise the bump
- [X] T034 [P] [US3] Extend `hack/release/git_test.go` with end-to-end CLI-logic cases in a temporary repository for the five commit forms listed in the independent test, a first release with no tags, and a `v1.2.3-rc1` tag that must not become the last release

### Implementation for User Story 3

- [X] T035 [US3] Create `hack/release/commits.go` with `Kind(c Commit) string` returning `breaking`, `feature`, or `other` by the table in `contracts/decision.md`: header grammar `^(?<type>[A-Za-z]+)(\((?<scope>[^)]*)\))?(?<bang>!)?: .+` on the first message line, bot detection (author `dependabot[bot]` or `renovate[bot]`, or scope `deps` or `deps-dev`) forcing `other` and skipping the body scan, footers recognized only when a body line starts with `BREAKING CHANGE:` or `BREAKING-CHANGE:`, and `feat` matched case-insensitively
- [X] T036 [US3] In `hack/release/evaluate.go`, replace the fixed patch level from T029 with the highest `Kind` among counted commits (`breaking` is `major`, `feature` is `minor`, anything else is `patch`), fill `CountedCommit.Kind` and `Subject` (first message line), and keep rule 6 so only paths decide whether a release happens
- [X] T037 [US3] Run `go test ./hack/release/... -count=1` and fix `hack/release/commits.go` and `hack/release/evaluate.go` until all cases from T032 to T034 pass

**Checkpoint**: US1, US2, and US3 together give the full automatic release decision.

---

## Phase 6: User Story 4 - Retries are safe and never overwrite (Priority: P1)

**Goal**: A rerun for the same commit skips identical artifacts, resumes after partial failure, and fails without overwriting when an artifact for the version came from a different commit.

**Independent Test**: Run `publish.sh` against a local registry, run it again for the same commit and see no change, then run it for a different commit at the same version and see a failure with the original artifacts unchanged.

### Tests for User Story 4

- [X] T038 [P] [US4] Create `hack/release/test/cosign-stub.sh`: a script that accepts `sign --yes <ref>` and `verify <ref> --certificate-identity … --certificate-oidc-issuer …`, keeps signed digests in a file named by `STUB_SIGNED_FILE`, fails `verify` for an unsigned digest, and fails `sign` once when `STUB_FAIL_SIGN_ONCE` is set
- [X] T039 [P] [US4] Create `hack/release/test/build-stub.sh`: the build hook used instead of ko, which writes a tiny locally generated image tarball whose content depends on `STUB_BUILD_SALT` so a different salt gives a different digest, and prints its path
- [X] T040 [US4] Create `hack/release/test/publish_test.go`: skip when `docker` or `crane` is missing; start a `registry:2` container on a free port in `t.TempDir()`-scoped test setup and stop it in cleanup; run `hack/release/publish.sh` with `REGISTRY=localhost:<port>/weir`, `COSIGN` and the build hook pointing at the stubs, `GITHUB_ACTIONS` unset, and a fake `gh` on `PATH` that records `release create` calls. Cases from quickstart section 3: first publish of `1.0.0` leaves both images with `1.0.0` and `sha-<12 hex>` at the same digest and the chart `1.0.0` with the commit annotation, and one Release call last; the same commit again changes nothing and exits 0; interrupted after the sha tags (stub fails the version tag step) and then rerun retags to the existing digest and finishes; chart pushed with `STUB_FAIL_SIGN_ONCE` then rerun signs and verifies it; a different commit at the same version with a different `STUB_BUILD_SALT` exits non-zero naming the artifact and leaves the original tags and digests untouched, with no Release call

### Implementation for User Story 4

- [X] T041 [US4] In `hack/release/publish.sh`, implement the image state table from `contracts/artifacts.md` for each image: `sha-<12 hex>` absent and `X.Y.Z` absent builds, pushes `sha-…`, then tags `X.Y.Z`; `sha-…` present and `X.Y.Z` absent retags `X.Y.Z` to the digest of `sha-…` without rebuilding; both present at the same digest skips the build; `X.Y.Z` present while `sha-…` is absent or at another digest fails via `fail` naming the image and version and changes nothing. Never delete a published tag
- [X] T042 [US4] In `hack/release/publish.sh`, make signing verify-then-sign: run `cosign verify` on the digest; if no verifiable signature exists, sign and verify again; fail the run before the Release step if verification still fails (spec FR-017a). Never sign or touch an artifact classified as a conflict
- [X] T043 [US4] In `hack/release/publish.sh`, implement the chart state table: chart `X.Y.Z` absent packages and pushes; present with `helm show chart oci://${REGISTRY}/charts/weir --version X.Y.Z` showing annotation `org.opencontainers.image.revision` equal to the full commit skips the push and goes to verify-then-sign; present with another or no annotation fails naming the chart version and changes nothing
- [X] T044 [US4] In `hack/release/publish.sh`, make the Release step idempotent: when `gh release view vX.Y.Z` succeeds, skip; when the tag exists at `$GITHUB_SHA` but no Release exists, use `gh release create vX.Y.Z --verify-tag`; when the tag exists at a different commit, fail naming the tag and creating nothing
- [X] T045 [US4] Re-read `.github/workflows/delivery.yml` and confirm the `publish` job concurrency group is `publish` with `cancel-in-progress: false`, shared by push and dispatch runs, and that the covered-commit path in the `plan` step (`action: none`) exits successfully. Run `go test ./hack/release/test/... -count=1` and fix `hack/release/publish.sh` until T040 passes

**Checkpoint**: Retries and conflicts behave as specified, proven against a real registry.

---

## Phase 7: User Story 5 - Dependency updates release themselves (Priority: P2)

**Goal**: A merged Dependabot PR that changes a shipping path releases a patch with no human action. A CI-only dependency bump releases nothing. Merges by the automerge workflow start the release pipeline.

**Independent Test**: Merge a Dependabot update touching `go.sum` and see a patch release start from the automerge dispatch. Merge one touching only `.github/workflows/` and see no release.

### Tests for User Story 5

- [X] T046 [P] [US5] Extend `hack/release/evaluate_test.go` with dependency cases: author `dependabot[bot]`, header `chore(deps): bump x from 1 to 2` with body `BREAKING CHANGE: upstream` and paths `go.mod` and `go.sum` gives `release` at patch; the same with `web/package-lock.json` and `web/package.json` gives patch; a header `Bump x` from `renovate[bot]` gives patch; a `build(deps): bump actions/checkout` commit touching only `.github/workflows/delivery.yml` gives `none`; a major dependency bump (`bump x from 1.9.0 to 2.0.0`) still gives patch

### Implementation for User Story 5

- [X] T047 [US5] Edit `.github/workflows/dependabot-automerge.yml`: add `actions: write` to the `merge` job permissions, and after `gh pr merge` succeeds (and in the branch that finds the pull request already `MERGED`), run `gh workflow run delivery.yml --repo "$GITHUB_REPOSITORY" --ref main -f bump=auto` with `GH_TOKEN` set from `github.token`. Do not dispatch when no open Dependabot pull request was found or when the merge failed and the pull request is not merged
- [X] T048 [US5] Re-read `.github/dependabot.yml` and `.github/workflows/delivery.yml` and confirm no step requires a chart version bump in a dependency pull request, and that `.github/` remains non-shipping so a dependency PR that only edits workflow files gives `none`. Change nothing unless a requirement is found

**Checkpoint**: Dependency merges release or stay quiet on the same rules as human merges.

---

## Phase 8: User Story 6 - Maintainer can force or auto-derive a release by hand (Priority: P3)

**Goal**: A manual start on `main` can use `auto` or force a level, reuses a tagged commit's version, and refuses to publish elsewhere.

**Independent Test**: `auto` on a commit with no shipping change gives no release. `minor` on an untagged commit gives the next minor. A start from another branch publishes nothing.

### Tests for User Story 6

- [X] T049 [P] [US6] Extend `hack/release/git_test.go` with CLI-logic cases in a temporary repository: `auto` with only a docs commit after the tag gives `none`; forced `minor` with only a docs commit gives `release` at the next minor; forced `patch` on a commit that already has tag `v1.4.3` gives `reuse` at `1.4.3`; forced `major` with no tags gives `1.0.0`; forced with an invalid value exits 1

### Implementation for User Story 6

- [X] T050 [US6] In `.github/workflows/delivery.yml`, add a first step to the `verify` job that fails with a clear message when `github.event_name == 'workflow_dispatch'` and `github.ref != 'refs/heads/main'`, so a manual start from another branch never reaches publish (spec FR-006). Keep the `publish` job's own `refs/heads/main` condition as a second guard
- [X] T051 [US6] In `hack/release/cmd/plan/main.go`, validate `--bump` and print a clear error and exit 1 for any value outside `auto`, `major`, `minor`, `patch`; confirm the workflow passes `github.event.inputs.bump` for dispatch runs and `auto` for push runs

**Checkpoint**: All six stories are complete.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Documentation, cleanup, and end-to-end validation

- [X] T052 [P] Replace the `## Release` section and the install paragraph in `README.md`: explain that a merge to `main` that touches shipping paths publishes `X.Y.Z` (images, chart, tag, Release), the commit rules (`feat` minor, `!` or `BREAKING CHANGE` major, else patch, `[skip release]`, non-shipping paths), that the old `release:*` labels and `Release-As:` trailers no longer apply, that the chart needs no image tag, that images moved to `ghcr.io/felixzmn/weir/operator` and `ghcr.io/felixzmn/weir/api`, and the cosign verify command against `delivery.yml@refs/heads/main`. Keep the Dependabot paragraph, correcting it to say a shipping merge releases a patch through the automerge dispatch
- [X] T053 [P] Update `charts/weir/README.md` header and the image notes: published versions default image tags to the chart's appVersion, `image.tag` and `api.image.tag` and the `digest` fields are overrides, the API repository default is now `ghcr.io/felixzmn/weir/api`, and a local checkout renders `…:0.0.0-dev`
- [X] T054 [P] Add a note at the top of `specs/011-automated-delivery/spec.md` stating that release versioning, image identity, chart packaging, and release marks are superseded by `specs/012-versioned-release-pipeline/spec.md`, and that its dependency and verification rules still apply
- [X] T055 [P] Run `bash -n hack/release/publish.sh hack/release/test/cosign-stub.sh hack/release/test/build-stub.sh` and, if available, `shellcheck` on the same files; fix findings
- [ ] T056 Run `go vet ./hack/release/...`, `go test ./hack/release/... ./charts/weir/ -count=1`, `ENVTEST=1 make test`, `make web-test`, and `helm lint charts/weir` from the repository root and fix any failure
  - Partial: vet, `go test ./...`, helm lint pass; `ENVTEST=1 make test` and `make web-test` not run locally
- [ ] T057 Run quickstart.md sections 1 to 4 locally and confirm every expected result
  - Partial: plan CLI run locally (HEAD tagged → reuse); registry flow covered by hack/release/test
- [ ] T058 After merge, run quickstart.md section 5 against `felixZmn/Weir`: record the one-time package link or access setting if the new GHCR packages need it, and confirm live steps 1 to 8, including `git log origin/main --author='github-actions'` returning nothing

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. Start immediately.
- **Foundational (Phase 2)**: Depends on Setup. Blocks every user story.
- **US1 (Phase 3)**: Depends on Foundational. Needs only the forced path of the decision engine.
- **US2 (Phase 4)**: Depends on Foundational. Edits `evaluate.go` and `delivery.yml`, so it follows US1's workflow edit (T023) before T030 and T031.
- **US3 (Phase 5)**: Depends on US2's T029, because it replaces the fixed patch level that task introduces.
- **US4 (Phase 6)**: Depends on US1's `publish.sh` (T019 to T022), which it extends.
- **US5 (Phase 7)**: Depends on US3's bot rule (T035) and US2's path rules for its tests. T047 is independent of them.
- **US6 (Phase 8)**: Depends on Foundational. The Go test and CLI tasks can run beside US3. T050 follows T023.
- **Polish (Phase 9)**: Depends on the stories being complete.

### User Story Dependencies

- **US1 (P1)**: Starts after Foundational. Independently testable with a forced manual start and the chart tests.
- **US2 (P1)**: Starts after Foundational. Independently testable through the CLI against temporary repositories.
- **US3 (P1)**: Needs US2's evaluate rules in place (T029) before replacing the patch level.
- **US4 (P1)**: Needs US1's script. Independently testable against a local registry.
- **US5 (P2)** and **US6 (P3)**: Small additions once the earlier stories exist.

### Within Each User Story

- Tests first, and confirm they fail before the implementation
- Go libraries before the CLI and workflow that use them
- Chart helper (T014) before the three templates that use it
- `publish.sh` functions are built in order: head (T019), images (T020), chart (T021), Release (T022)

### Parallel Opportunities

- T006, T007, and T009 touch different test files and can run together once their subjects exist
- T012, T013, then T015, T016, and T017 after T014
- T025, T026, and T027 can run together
- T032, T033, and T034 can run together
- T038 and T039 can run together
- T052 to T055 can run together

---

## Parallel Example: User Story 1 (chart templates)

```bash
# After T014 (helper) is in place, edit three templates together:
Task: "Use the helper for the operator image in charts/weir/templates/deployment.yaml"
Task: "Use the helper for the API image in charts/weir/templates/deployment-api.yaml"
Task: "Use the helper for the operator image in charts/weir/templates/retire-subscription-crd-job.yaml"
```

## Parallel Example: User Story 3 (tests)

```bash
Task: "Create hack/release/commits_test.go"
Task: "Extend hack/release/evaluate_test.go with bump cases"
Task: "Extend hack/release/git_test.go with end-to-end CLI-logic cases"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2
2. Complete Phase 3 (US1)
3. **Stop and validate**: chart defaults without a registry (quickstart section 2), then one forced manual release on `main`
4. A release now works end to end, by forced start only. Do not rely on push-triggered releases until US2 and US3 land, because the automatic decision is not complete yet

### Incremental Delivery

1. Setup and Foundational give the decision CLI and git reader
2. US1 gives matching, signed images and chart, a tag, and a Release
3. US2 and US3 turn on the automatic decision and correct versions. Merge these before enabling automatic releases on pushes
4. US4 adds retry safety. Merge it before the first automatic release in production
5. US5 and US6 finish dependency releases and the manual start
6. Polish updates the docs and runs the live checks

### Release-order caution

The workflow in this repository is the release mechanism. Until US2, US3, and US4 are merged, a push to `main` that runs the new `publish` job could release at the wrong level or without conflict protection. Land US1 through US4 in one pull request, or keep the push trigger inactive until they are in.

---

## Notes

- [P] tasks touch different files and have no dependency on unfinished tasks
- [Story] labels map each task to its user story
- Commit after each task or logical group, and never commit a version change to a tracked file as part of a release
- `hack/` is non-shipping (spec FR-008), so merging these tasks does not itself publish a release unless a shipping path such as `charts/` also changed
- Avoid: editing `charts/weir/Chart.yaml` or `values.yaml` from the pipeline, deleting published tags, and any step that creates a tag before every artifact is verified
