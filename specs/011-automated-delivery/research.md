# Research: Automated Delivery

## Decision: Dependabot, not Renovate

**Decision**: Use Dependabot version updates and Dependabot security updates. Do not install Renovate.

**Rationale**: The updater has to live in the GitHub ecosystem the repository already uses, open reviewable version proposals, and open security fixes without waiting for the weekly scan. Dependabot is built into GitHub. It needs no app and no personal access token. Version updates come from `.github/dependabot.yml`. Security updates are a separate GitHub feature: when a Dependabot alert is raised, Dependabot opens a pull request for the minimum patched version, and that path is not the weekly schedule. GitHub's default three-day cooldown applies to version updates only, so a security fix is not delayed by it, while an ordinary release still has a short wait before a proposal appears. A four-week window still covers every version that remains current after that cooldown.

Minor and patch version updates for one ecosystem share a group named `minor-and-patch`. Major updates are outside that group, so each major stays its own pull request. The group applies to version updates only. Go, npm, and GitHub Actions are separate groups because a cross-ecosystem group that excludes majors does not open those major pull requests.

**Alternatives considered**:

- Renovate, as a GitHub App or as an Actions workflow, can also open grouped proposals. It needs a third-party app or a token that can open pull requests. That is a second credential and a second vendor for a result Dependabot already provides. Rejected.
- One pull request per dependency keeps a single failure isolated, and it was the first choice. The maintainer asked for the minor and patch updates to share a pull request instead. A failure can now hold the rest of that group. Majors stay outside it.
- `multi-ecosystem-groups` would put Go, npm, and Actions into one minor-and-patch pull request. A group limited to minor and patch in that form does not open the excluded major updates as their own pull requests. Rejected so that a major still gets a proposal.

## Decision: Merge Dependabot after verify

**Decision**: `.github/workflows/dependabot-automerge.yml` squash-merges a Dependabot pull request after the `delivery` workflow reports success. The merge workflow runs from `main` on `workflow_run`. The pull request job keeps a read-only token and cannot publish.

**Rationale**: This private repository cannot use branch protection, so a required status check cannot hold a merge. GitHub auto-merge would merge as soon as the pull request is clean. Waiting for the completed `delivery` run is the gate that tests passed. `workflow_run` uses the workflow on `main`, so a dependency pull request cannot edit the merge step. The merge is an ordinary push, and publication then follows the path and digest rules. The merge has no release label, so the chart patch number increments.

**Alternatives considered**:

- `pull_request_target` with a write token. It runs the workflow from `main`, but it also checks out untrusted pull request code with that token. Rejected.
- A write token on the `pull_request` job. Dependabot-triggered workflows are read-only unless permissions are widened on the pull request itself. That would let the proposal participate in its own merge. Rejected.

## Decision: Do not enable the Helm or Docker ecosystems

**Decision**: Dependabot watches `gomod` (`/`), `npm` (`/web`), and `github-actions` (`/`). It does not watch `helm` or `docker`.

**Rationale**: `charts/weir/Chart.yaml` declares no Helm dependencies. The Postgres database is a cluster prerequisite, and the migration job already uses the upstream `postgres:16-alpine` image. GitHub's Helm ecosystem also updates container image tags inside the chart. Turning it on would open proposals that move `image.tag`, `api.image.tag`, and `migration.image`, including the database helper. Accepting one of those would put a newer database image into the next chart publication, which this feature does not do. The Docker ecosystem would do the same for `test/oidc/compose.yaml` and for image tags in the chart. Weir's own image tags are outputs of publication, not inputs for a dependency bot.

**Alternatives considered**:

- Enable `helm` and ignore `postgres` and `ghcr.io/felixzmn/weir`. There is still no Chart.yaml dependency to update, so the only effect would be image-tag noise. Rejected until the chart actually declares a dependency.
- Let Renovate's Helm manager bump image tags in `values.yaml`. That is the same unwanted image movement. Rejected.

## Decision: GitHub Actions on the existing registry

**Decision**: One workflow, `.github/workflows/delivery.yml`, verifies proposals and publishes from `main`. Images stay on `ghcr.io/felixzmn/weir`. The chart is pushed to `oci://ghcr.io/felixzmn/weir/charts`, which consumers address as `oci://ghcr.io/felixzmn/weir/charts/weir`.

**Rationale**: The install docs already point operators at `ghcr.io/felixzmn/weir`. GHCR stores Helm charts as OCI artifacts, which Flux and Argo CD can follow without a separate chart index. Putting the chart at `ghcr.io/felixzmn/weir/charts/weir` keeps it off the image package, so a chart version tag cannot replace an image tag. `GITHUB_TOKEN` with `packages: write` is enough to push. No second registry is introduced.

**Alternatives considered**:

- A classic Helm HTTP repository, or a tag that only publishes when a person pushes `v*`. Both add a manual or extra distribution step. The spec requires publication as part of accepting a change on the main line.
- Publishing the chart to `oci://ghcr.io/felixzmn/weir` (package `ghcr.io/felixzmn/weir/weir`) splits the name away from the image repo but is easier to confuse with it. The `charts/weir` suffix is the clearer split.

## Decision: ko, then keyless cosign, by digest

**Decision**: Build with ko and `--push=false`, so ko cannot move `latest`. Crane pushes only the work tag `operator-<commit>` or `api-<commit>`. Sign that digest with cosign keyless (`id-token: write`) immediately after the push, and delete the work tag if verification fails. The chart references `repository@sha256:…`. A published chart is signed the same way. The certificate identity is `https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main` and the issuer is `https://token.actions.githubusercontent.com`.

**Rationale**: The constitution requires ko and cosign. `hack/ko-build.sh` already names keyless signing as the CI step and warns that a bare `ko build ./cmd/api` embeds the placeholder page. Keyless signing uses the workflow's OIDC token, so there is no signing key to store. Signing the digest, and pinning that digest in the chart, means a later tag move cannot change what a consumer installs. The workflow verifies the signature before the chart is allowed to reference the digest.

**Alternatives considered**:

- A long-lived cosign key in GitHub secrets. It works, and it is still a secret to rotate. Keyless OIDC avoids that.
- GitHub artifact attestations in addition to cosign. They are native, but they would be a second proof for the same digest. Cosign is the constitution's signature and the one consumers are asked to verify.
- `ko`'s built-in signing flag. The explicit `cosign sign` plus `cosign verify` in the same job makes a failed signature a hard stop before `helm push`.

## Decision: Digest compare decides "when required"; paths only choose what to build

**Decision**: Path sets choose which images to build. The published digest decides whether an image is new. The chart publishes when a digest is new or when `charts/weir/**` differs from the source commit recorded on the latest release. `hack/release/` is ignored with the workflow and the docs: changing the publisher does not itself publish an image. A path that is neither an input nor an ignored path fails the job.

**Rationale**: Path filters alone miss shared packages and also fire on test-only edits. `internal/store` is imported by both `cmd/main.go` and `cmd/api/main.go`, so a store change must build both images; the digest then shows whether each binary actually changed. Ignoring `specs/`, root docs, `.github/`, `hack/release/`, and `test/` keeps a documentation, workflow, or publisher edit from publishing. Failing closed on an unknown path means a new package cannot skip publication by being absent from the list.

**Alternatives considered**:

- Build both images on every push and only compare digests. Correct, but a docs push would still pay for two ko builds and a reader bundle. The path sets avoid that while the digest check remains the publication rule.
- Trust paths with no digest check. A comment-only Go change, or a test file under an input directory, would publish an identical image under a new chart version. Rejected.

## Decision: Version numbers come from GitHub Releases, and the release is written last

**Decision**: The next chart version is computed from the newest `v<semver>` GitHub Release, not from a commit back to `Chart.yaml`. `version` and `appVersion` are both that next number. The Release object is created only after the chart digest is signed. Its body stores the source commit and both image digests.

**Rationale**: Committing the bumped `Chart.yaml` back to `main` would start another workflow. Two overlapping runs that both read `0.1.0` from git would try to publish the same version. The Release list is the monotonic record. Creating it last means a failed chart push does not consume the version: the retry computes the same next number, reuses any image tag whose signature already verifies, and pushes the chart once. If that chart version is already present and its signature verifies, the retry creates the Release and does not push again. A chart tag that does not verify is left in place and is not overwritten. The release body is the maintainer-facing map from chart version to image digests, without inspecting a cluster.

**Alternatives considered**:

- Semver tags pushed by hand. That is the manual step this feature removes.
- Chart version equal to the commit SHA. Consumers' update tools follow semver. A SHA does not increment patch, minor, and major as the spec requires.

## Decision: Marks are labels and a commit trailer

**Decision**: `release:breaking` and `release:incompatible` on the merged pull request, or a `Release-As:` trailer on a direct commit to `main`. Unmarked means patch. Breaking beats incompatible.

**Rationale**: This repository accepts both pull requests and direct pushes to `main`. Labels are the GitHub-native mark when a pull request exists. A squash merge does not copy those labels into the commit, so the workflow loads them with `GET /repos/felixZmn/Weir/commits/{sha}/pulls` for every commit in the push. A trailer covers a push that has no pull request. The most severe mark wins.

**Alternatives considered**:

- Conventional Commits (`feat!`) as the only signal. They are easy to miss and they are not how this repo writes history.
- A GitHub Environment with a required reviewer. That would stop automatic publication.

## Decision: Verify what the repository can already test

**Decision**: The merge gate is `make test` with envtest assets (`ENVTEST=1`), `make web-test` on Node 22, `helm lint`, `helm template`, the chart render test, and `go test ./hack/release/`. `make web-e2e` is not required for merge.

**Rationale**: Controller tests skip unless envtest assets are present, so CI must turn them on or it never runs them. Web unit tests need Node 22; Node 26 is outside `web/package.json` engines. The browser suite needs Postgres, a fake issuer, and Playwright, and it is not part of today's `make test`. Gating publication on it would make the 30-minute bound depend on a stack this feature does not change.

**Alternatives considered**:

- Run Playwright on every pull request. It would catch reader regressions, and it is out of scope for the delivery contract. It can be added later without changing the publish rules.
