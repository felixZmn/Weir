# Implementation Plan: Versioned Release Pipeline

**Branch**: `012-versioned-release-pipeline` | **Date**: 2026-12-05 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/012-versioned-release-pipeline/spec.md`

## Summary

Replace the per-component digest and chart-bump release of feature 011 with one release identity `X.Y.Z`. The version comes from conventional commits since the last `vX.Y.Z` git tag. A run on `main` builds both images, pushes them as `X.Y.Z` plus an immutable `sha-<commit>` tag, packages the chart with its version, appVersion, and default image tags stamped to `X.Y.Z` in a throwaway copy, signs every artifact, and only then creates the tag and GitHub Release on the released commit. Nothing is committed back to `main`. The decision logic lives in `hack/release` as Go and is unit-tested. The registry steps stay in `hack/release/publish.sh`, called from the existing `delivery.yml` so the cosign identity is unchanged. Merges made by the Dependabot automerge workflow start a release through a `workflow_dispatch`, because merges made with the default token do not start `push` workflows. No cluster is touched.

## Technical Context

**Language/Version**: Go 1.27.4 for the decision code and its CLI. Bash for registry orchestration, as in feature 011. Node 22 for the reader web build.

**Primary Dependencies**: ko 0.17.1 (image build, `--push=false` into `ko.local`), crane 0.20.2 (push, tag, digest, config), Helm 3.16.4 (lint, package, OCI push, show), cosign (keyless, GitHub OIDC), `gh` CLI (tag, Release, dispatch), GitHub Actions, GHCR. No new Go or npm library.

**Storage**: N/A. State is git tags, GHCR manifests, and GitHub Releases. No secret and no generated file is committed.

**Testing**: `go test ./hack/release/...` for the bump, skip, path, and conflict-free decision rules. `go test ./charts/weir/` with `helm template` and `helm package --app-version` for the default image tags. A publish test against a throwaway local registry container, with cosign replaced by a stub through an environment seam, covers skip-identical, fail-on-different, and resume-after-partial-failure. The existing verify steps (`make test` with envtest, `make web-test`, `helm lint`) stay.

**Target Platform**: GitHub-hosted Ubuntu runners. The released artifacts still run only on Kubernetes.

**Project Type**: Delivery automation for the existing operator, API, and chart. It changes no product behavior.

**Performance Goals**: A release finishes within 30 minutes of the merge (SC-001). Existing job timeouts stay (verify 10 min, publish 15 min). A no-release run finishes in the time of one checkout and one Go program, with no image build.

**Constraints**: Constitution v1.0.0. Images stay ko-built, distroless, non-root, and cosign-signed. Credentials are `GITHUB_TOKEN` and GitHub OIDC only, with no signing key and no personal access token. Pull requests never receive publish permissions and `pull_request_target` is not used. Publish never cancels mid-run. Version tags and artifacts are never overwritten. No bot commit lands on `main`.

**Scale/Scope**: Two images and one chart. One workflow file, one workflow edit for automerge, one Go package, one script, and a small chart template change.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Actions publishes artifacts. Nothing new runs outside a cluster |
| II. Cloud-native multi-user | PASS | No user data and no identity path changes |
| III. CRDs control / PG data | PASS | No CRD and no table. The chart still packages its CRDs unchanged |
| IV. No secrets in git | PASS | `GITHUB_TOKEN` and keyless OIDC only. Nothing is stored. The chart placeholder is a version string |
| V. Reconciliation over orchestration | PASS | No product fetch or scheduling change |
| VI. Identity by URL hash | PASS | Untouched |
| VII. Process isolation by risk | PASS | Operator and API stay separate images with separate repositories |
| VIII. Untrusted input is hostile | PASS | Pull requests, including forks and bots, get read-only validation and no credentials. Commit text is parsed as data, never executed |
| IX. Standard OIDC | PASS | The only OIDC use is GitHub's token for keyless signing |
| X. Least privilege | PASS | Publish job permissions are `contents: write`, `packages: write`, `id-token: write`. `pull-requests: read` from 011 is dropped. The automerge job gains only `actions: write` to dispatch one workflow |
| XI. GitOps-able | PASS | The chart is a semver OCI artifact with defaults that need no edits, so Flux and Argo CD can follow version ranges |
| XII. Observability | PASS | No product metric change. The run log, tag, and Release notes are the record |
| XIII. Test the contract | PASS | Version and path rules are Go tests. Idempotency and conflict behavior are tested against a real registry. Chart defaults are tested with Helm |
| Tech mandates | PASS | ko, Helm, cosign, and Go stay. No new build tool |
| Simplicity gates | PASS | No broker, search, GraphQL, feature flag, extra bot, or extra app. The label/trailer mark mechanism from 011 is removed |

**Post-design re-check**: PASS. Two design choices need a written reason and are covered in [research.md](./research.md): separate registry repositories per image, and the dispatch from automerge. Neither adds a runtime, a secret, or a gate waiver.

## Project Structure

### Documentation (this feature)

```text
specs/012-versioned-release-pipeline/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── pipeline.md       # triggers, jobs, permissions, ordering
│   ├── decision.md       # inputs and outputs of the release decision
│   └── artifacts.md      # registry layout, tags, identity, Release notes, consumer view
├── checklists/requirements.md
└── tasks.md              # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
.github/workflows/delivery.yml            # add workflow_dispatch, PR build check, version-aware publish
.github/workflows/dependabot-automerge.yml # dispatch a release after a successful merge
hack/release/version.go                   # semver bump from a level (replaces mark-based Next)
hack/release/commits.go                   # conventional-commit parsing, [skip release], bot rule
hack/release/paths.go                     # non-shipping path rules (replaces operator/api classifier)
hack/release/evaluate.go                  # release decision over counted commits (replaces Decide)
hack/release/*_test.go                    # rewritten to the new rules
hack/release/cmd/plan/main.go             # reads git, prints the decision as JSON
hack/release/publish.sh                   # images, chart, signing, tag, Release; idempotent
hack/release/test/                        # local-registry publish test and cosign stub
charts/weir/Chart.yaml                    # placeholder version 0.0.0-dev
charts/weir/values.yaml                   # per-image repositories, empty tag means appVersion
charts/weir/templates/_helpers.tpl        # one image-reference helper
charts/weir/templates/deployment.yaml     # use the helper
charts/weir/templates/deployment-api.yaml
charts/weir/templates/retire-subscription-crd-job.yaml
charts/weir/digest_test.go                # tag default, appVersion default, digest override
README.md                                 # replace release-mark text with the commit rules
charts/weir/README.md                     # install and verify with the new layout
```

**Structure Decision**: Keep the existing split: Go in `hack/release` decides, shell in `publish.sh` talks to registries, `delivery.yml` wires them. The package keeps its path and its CLI name, so history and the cosign workflow identity stay recognizable. The 011 classifier and mark parsing are replaced, not extended, because their per-component and label concepts no longer apply. `hack/` is non-shipping under FR-008, so edits to the release tooling do not release; verify still runs its tests on every pull request.

## Complexity Tracking

No constitution violations require justification.

## Release design

The decision runs first and is pure. The publish steps run only when it says release.

1. **Select the run's commit.** The run uses `GITHUB_SHA`. A dispatch outside `main` stops before anything else (FR-006).
2. **Find the last release.** The last release is the highest `vX.Y.Z` tag reachable from the commit. Other tag names are ignored. With none, the baseline is `0.0.0` (FR-014).
3. **Handle already-covered commits.** If the commit carries a release tag, reuse its version and run the publish steps as an idempotent retry (FR-013). If a newer release tag contains the commit, exit successfully with nothing published (FR-020).
4. **Count commits.** Walk non-merge commits from the last tag to the commit. Drop any whose message contains `[skip release]`. For each remaining commit, collect its changed paths and message. Shipping means a path outside the non-shipping rules in [contracts/decision.md](./contracts/decision.md).
5. **Decide.** Release if at least one counted commit touches a shipping path, or if a manual start forces a level. The bump is the highest of the counted commits only: `feat` is minor, `!` or a `BREAKING CHANGE` footer is major, everything else is patch (FR-009, FR-010). Commits written by dependency bots are patch regardless of body text (see research). A forced level replaces the derived one.
6. **Build.** Build both images locally with ko (`--push=false`), including the web build for the API image. Push to the per-image repositories (below), `sha-<commit>` first, then `X.Y.Z`, then sign by digest and verify.
7. **Chart.** Copy `charts/weir` to a temp directory, add the source-commit annotation to the copy, then `helm package --version X.Y.Z --app-version X.Y.Z`. The chart's empty image tags resolve to `appVersion`, so `values.yaml` is not edited. Push, sign, verify.
8. **Record.** Create the GitHub Release `vX.Y.Z` with `--target <commit>`, which creates the tag at the same moment. The notes list counted commits and the artifact references. This is the only step that creates a tag, and it runs in the same job, so no tag-triggered workflow is needed (FR-018).

Pull requests run a build check job (no credentials): ko builds, web build, `helm package` into a temp directory. It never logs in to a registry.

The automerge workflow, after a successful squash merge, runs `gh workflow run delivery.yml --ref main -f bump=auto`. Merges by the default token do not start `push` workflows, but `workflow_dispatch` is exempt from that rule. A manual start with "auto" follows the same rules as a push, so a merge with no shipping change publishes nothing (FR-026, FR-025).

Concurrency: group `publish`, `cancel-in-progress: false`, shared by push and dispatch runs. GitHub keeps one pending run and replaces older pending runs. That is safe, because each run derives its version from the tag at the time it starts, and the surviving run covers every commit since that tag (FR-005, FR-020).

## Failure and retry model

| Failure point | State left behind | Rerun result |
|---------------|-------------------|--------------|
| Before any push | Nothing | Normal release |
| After `sha-<commit>` push, before `X.Y.Z` | One tag | Retags `X.Y.Z` to the same digest, continues |
| After images, before chart push | Signed images | Images skipped, chart pushed |
| Chart pushed, signing fails | Unsigned chart for this commit | Signs and verifies it, continues |
| Everything pushed, tag or Release fails | Complete artifacts, no tag | Skips artifacts, creates the Release |
| Artifact exists from another commit | Unchanged | Fails naming the artifact (FR-019). Recover with a manual start forcing a higher level |

Identity checks use the `sha-<commit>` tag for images and the source-commit annotation for the chart. Details are in [contracts/artifacts.md](./contracts/artifacts.md) and the rationale is in [research.md](./research.md).
