# Implementation Plan: Automated Delivery

**Branch**: `011-automated-delivery` | **Date**: 2026-11-29 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/011-automated-delivery/spec.md`

## Summary

Publish the feed operator image, the reader API image, and the Weir Helm chart from GitHub Actions when an accepted change on `main` actually changes them. Images are built with ko, pushed to the existing `ghcr.io/felixzmn/weir` package, and signed with keyless cosign using GitHub's OIDC token. The chart is packaged with those image digests and pushed as an OCI artifact to `ghcr.io/felixzmn/weir/charts/weir`. A GitHub Release records which chart version belongs to which digests. Dependabot groups minor and patch updates into one pull request per ecosystem and leaves each major update as its own pull request. A Dependabot pull request is squash-merged after the delivery workflow succeeds. Security fixes are proposed by Dependabot alerts rather than the weekly schedule. Nothing in this feature upgrades a live cluster.

## Technical Context

**Language/Version**: Go 1.27.4 for the version and path-decision code. Node 22 for the reader build and unit tests, matching `web/package.json`. Workflows run on GitHub-hosted Ubuntu runners.

**Primary Dependencies**: ko for image builds, Helm 3 for lint, package, and OCI push, cosign for keyless signing, GitHub Actions, GitHub Container Registry, GitHub Releases, and Dependabot. No Renovate app and no new Go or npm library.

**Storage**: N/A. Publication state lives in GHCR and in GitHub Releases. No database, no CRD, and no secret in the repository.

**Testing**: `go test` for the version bump, the release mark, and the path classifier. `helm template` for digest-versus-tag rendering. The verify job runs `make test` with envtest assets and `make web-test` on Node 22. Playwright end-to-end is not a merge gate.

**Target Platform**: GitHub Actions publishes artifacts. The artifacts still run only on Kubernetes. Consumers install the OCI chart with Helm, Flux, or Argo CD.

**Project Type**: Delivery automation for the existing operator, API, and chart. No product behavior change.

**Performance Goals**: A publication that is going to happen finishes within 30 minutes of the push to `main`. The verify job is capped at 10 minutes and the publish job at 15, so a hung job fails instead of holding the publication open. Docs-only pushes publish nothing.

**Constraints**: Constitution v1.0.0. Images stay distroless and non-root via ko, and are signed with cosign. Credentials are the built-in `GITHUB_TOKEN` and GitHub OIDC; no signing key and no personal access token in git. Fork pull requests and unmerged proposals cannot publish. Chart defaults in a published version are digests, not `latest`. The database image and the `postgres:16-alpine` migration helper are not built, signed, or version-bumped by this automation. Overlapping pushes are serialized and get distinct chart versions. A failed chart push does not replace the previous release.

**Scale/Scope**: Two images and one chart. Three Dependabot ecosystems: `gomod` at `/`, `npm` at `/web`, and `github-actions` at `/`. No second registry and no cluster credentials.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|------|--------|-------|
| I. Kubernetes-only | PASS | Actions is the publisher, not a way to run Weir. Operator and API images remain the only runnable product artifacts, and both still deploy only into a cluster |
| II. Cloud-native multi-user | PASS | No user data and no new identity path |
| III. CRDs control / PG data | PASS | No CRD and no table. Chart CRDs are packaged as they already are |
| IV. No secrets in git | PASS | `GITHUB_TOKEN` and keyless OIDC only. Dependabot uses GitHub's own integration. No cosign key, registry password, or kubeconfig |
| V. Reconciliation over orchestration | PASS | No fetch loop and no CronJob in the product. Dependabot's weekly scan is GitHub's scheduler, not a feed CronJob |
| VI. Identity by URL hash | PASS | Feed identity is untouched |
| VII. Process isolation by risk | PASS | Operator and API stay separate images. The migration helper stays the upstream Postgres image |
| VIII. Untrusted input is hostile | PASS | No new parser. Fork workflows get `contents: read` and cannot publish |
| IX. Standard OIDC | PASS | No IdP change. The only OIDC use is GitHub's token for keyless signing |
| X. Least privilege | PASS | ko images, non-root, cosign. Publish permissions are job-scoped: `packages: write`, `id-token: write`, `contents: write` for the Release, and `pull-requests: read` for release labels. Verify stays read-only |
| XI. GitOps-able | PASS | One chart, including CRDs, pushed as an OCI artifact a Flux or Argo CD source can follow. No manual install step is added |
| XII. Observability | PASS | No new product metric. The GitHub Release is the publication record |
| XIII. Test the contract | PASS | Version, mark, and path rules are Go tests. Chart rendering is tested with Helm. Controller envtest runs in verify. No mock registry is required for those tests |
| Tech mandates | PASS | ko, Helm, and consumer-side Flux or Argo CD. Go stays the product language |
| Simplicity gates | PASS | No broker, search, GraphQL, feature flag, or extra bot. Dependabot is the native updater; Renovate is not added |

**Post-design re-check**: PASS. The design adds two workflow jobs, Dependabot config, a small Go decision package, digest fields on the existing chart, and docs for the OCI install. It does not add a runtime, a secret, a CRD, a database migration, or a cluster write. No gate is waived.

## Project Structure

### Documentation (this feature)

```text
specs/011-automated-delivery/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── delivery.md
│   ├── dependencies.md
│   └── consumer.md
└── tasks.md                 # /speckit-tasks (not this command)
```

### Source Code (repository root)

```text
.github/workflows/delivery.yml          # verify on every proposal; publish only on main
.github/dependabot.yml                  # gomod, npm, github-actions; minor and patch grouped
hack/release/version.go                 # next chart version from the current one and the mark
hack/release/version_test.go
hack/release/decide.go                  # which images and whether the chart publishes
hack/release/decide_test.go
charts/weir/templates/deployment.yaml   # operator image uses digest when set
charts/weir/templates/deployment-api.yaml
charts/weir/templates/retire-subscription-crd-job.yaml
charts/weir/values.yaml                 # digest fields; local tag remains for unpackaged installs
charts/weir/digest_test.go              # helm template: digest wins, tag remains the fallback
README.md                               # OCI install and verify, replacing hand-set tags
charts/weir/README.md                   # same consumer contract
```

**Structure Decision**: Keep delivery in GitHub and the decision rules in `hack/release`, where `go test` can reach them. The chart gains a digest field but keeps its current name, CRDs, and database settings. Image repository stays `ghcr.io/felixzmn/weir`. The chart is a different GHCR package, `ghcr.io/felixzmn/weir/charts/weir`, so a chart tag cannot overwrite an image tag.

## Complexity Tracking

No constitution violations require justification.

## Delivery design

Publish and verify are jobs in `.github/workflows/delivery.yml`. Workflow permissions start empty. The verify job requests `contents: read`. The publish job requests `contents: write`, `pull-requests: read`, `packages: write`, and `id-token: write`, and runs only when `github.event_name == 'push'`, `github.ref == 'refs/heads/main'`, and `github.repository == 'felixZmn/Weir'`. Pull requests, including Dependabot and forks, run verify and skip publish. Do not use `pull_request_target`.

A push to `main` uses a concurrency group `publish` with `cancel-in-progress: false`, so two merges queue instead of picking the same next version.

The publish job:

1. Reads the latest GitHub Release whose tag is `v<semver>`. If none exists, the baseline is `charts/weir/Chart.yaml` (`0.1.0`) and that baseline is not itself published.
2. Classifies paths in the push (or since the recorded source commit). See [contracts/delivery.md](./contracts/delivery.md). An unclassified path fails the job rather than publishing or skipping silently.
3. Builds a candidate image only when its paths changed. The operator build is `KO_DOCKER_REPO=ko.local ko build ./cmd --bare --push=false`. The reader build is the web build and then `KO_DOCKER_REPO=ko.local GOFLAGS=-tags=weirweb ko build ./cmd/api --bare --push=false`, so the embedded page is the Vite build. `ko.local` loads the image into the local daemon. ko does not push, and `latest` is never a registry tag. An empty `KO_DOCKER_REPO` makes ko 0.17.1 reject the image name `:latest`.
4. Pushes that local image with crane using only the work tag `operator-<commit>` or `api-<commit>`, then signs the digest. `latest` is never a tag. If signing fails, delete the work tag and fail before the chart step. If the work tag already exists and the digest verifies, reuse it and do not push another manifest. If the tag exists and the signature does not verify, delete that tag and fail before the chart step.
5. Compares digests with the latest release. A rebuilt image whose digest matches the released digest is unchanged.
6. Publishes a chart only when an image digest changed or `charts/weir/**` changed since the release's recorded source commit. A push of ignored paths publishes nothing, including the first push. When no Release exists yet, the first push that does qualify builds and signs both images, because there is no previous digest to copy. Packaging rewrites a temporary `Chart.yaml` and `values.yaml`: `version` and `appVersion` are the next version, and each shipped component's `digest` is the digest this publication will offer. The database and migration image values are copied through unchanged.
7. If the chart version is absent from GHCR, `helm push` goes to `oci://ghcr.io/felixzmn/weir/charts` and the job signs that digest. If the version is already there and the signature verifies, the job does not push again. If the version is there and the signature does not verify, the job fails without overwriting it and without creating a Release. The GitHub Release is created only after the chart signature verifies, including on a retry that finds the chart already signed. The release body is the record in [data-model.md](./data-model.md).

Version marks, in order of severity: `breaking`, then `incompatible`, then unmarked (patch). For each commit in the push, the job reads associated pull-request labels from `GET /repos/felixZmn/Weir/commits/{sha}/pulls`. A label `release:breaking` or `release:incompatible` counts. A direct push to `main`, and any commit message, also counts the trailer `Release-As: breaking` or `Release-As: incompatible`. The most severe mark in the push wins. `breaking` always increments the major number, so the first stable release from `0.y.z` is `1.0.0`. `incompatible` increments the minor number.

Login to GHCR uses `GITHUB_TOKEN` for both Helm and cosign. There is no `latest` tag move. There is no Kubernetes deploy step and no kubeconfig.

## Dependency design

Dependabot is the updater. Renovate is not installed. Configuration and the rejected Helm updater are in [research.md](./research.md) and [contracts/dependencies.md](./contracts/dependencies.md).

One-time repository settings, named in [quickstart.md](./quickstart.md), are not files: dependency graph, Dependabot alerts, Dependabot security updates, and branch protection that requires the verify job. The release job has no required reviewer, because a reviewer would be a second manual publish step.
