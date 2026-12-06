# Research: Versioned Release Pipeline

## Decision: The git tag is the version source, not the Release list

**Decision**: The last release is the highest `vX.Y.Z` tag reachable from the run's commit (`git tag --merged <sha>`, filtered to `^v[0-9]+\.[0-9]+\.[0-9]+$`, sorted by version). The checkout fetches full history and tags.

**Rationale**: FR-011 makes the tag the only version record. Feature 011 read `gh release list` and a `source:` line in the Release body, which creates a second record that can drift. A tag reachable from the commit also keeps releases correct if two branches ever carry different tags. Pre-release names such as `v1.2.3-rc1` fail the filter and are ignored, as the spec requires.

**Alternatives considered**:

- `git describe --tags`. It matches pre-release tags with a glob and picks the nearest tag, not the highest. Rejected.
- Reading GitHub Releases. Drafts and hand-made releases would count, and it needs the API for a decision git can make offline. Rejected.

## Decision: Commits are counted individually, merges excluded

**Decision**: Walk `git rev-list --no-merges <last>..<sha>`. Per commit, read its full message and `git diff-tree --root --no-commit-id --name-only -r`. Drop commits whose message contains `[skip release]` (case-insensitive). The release happens when any remaining commit has a shipping path. The bump is the highest across remaining commits.

**Rationale**: The repository squash-merges, so one commit usually equals one pull request and the PR title is the header. Individual commits also work for merge-commit or rebase merges, where first-parent logic would lose the feature commits. Excluding merge commits avoids counting a merge's synthesized combined diff twice.

**Alternatives considered**:

- First-parent walk with `git diff <parent> <commit>`. Correct for squash merges only. Rejected as less robust.
- Compare only `before..sha` from the push event. A failed earlier run would leave its commits unreleased forever, which violates FR-005. Rejected.

## Decision: Dependency-bot commits are patch-capped

**Decision**: A commit is a dependency-bot commit when its author name is `dependabot[bot]` or `renovate[bot]`, or its conventional scope is `deps` or `deps-dev`. Such a commit contributes patch at most. Its body is not scanned for a `BREAKING CHANGE` footer, and a `!` in its header is ignored.

**Rationale**: Dependabot squash bodies include upstream release notes verbatim. Upstream text containing `BREAKING CHANGE:` would otherwise bump this project to a new major. FR-024 and the spec assumption say every dependency update is a patch, even when the dependency itself had a major bump. This is a narrowing of FR-009's footer rule to the project's own commits.

**Alternatives considered**:

- Scan only the last paragraph of the body for footers. Dependabot bodies end with its own trailer text that varies, so this is fragile. Rejected.
- Make bots release as `chore` and ignore breaking text everywhere. It would stop a human `feat!` commit from releasing a major. Rejected.

## Decision: Shipping is everything not on the non-shipping list

**Decision**: Non-shipping: `specs/`, `.specify/`, `.cursor/`, `.claude/`, `.opencode/`, `.github/`, `test/`, `tests/`, `testdata/`, `hack/`, any `*.md`, and any `*_test.go`. Every other path ships. An unknown path never fails the run; it ships.

**Rationale**: It is the rule in FR-008. Feature 011 treated unknown paths as an error, which would stop all releases on a new top-level directory. The safe failure mode for an unknown path is one extra patch release, not a stuck pipeline. `hack/ko-build.sh` was a shipping rule in 011, but CI invokes ko directly and never calls that script, so `hack/` as a whole is tooling.

**Alternatives considered**:

- An allow-list of shipping paths. A new package would silently not release. Rejected.
- Add `.gitignore` and `.golangci.yml` to the non-shipping list now. The spec says every other path ships; these cause one patch release when edited. Left for a later spec change so that this plan matches FR-008 exactly.

## Decision: One registry repository per image

**Decision**: Operator image `ghcr.io/felixzmn/weir/operator`, API image `ghcr.io/felixzmn/weir/api`, chart `ghcr.io/felixzmn/weir/charts/weir` (unchanged). Both images get the tag `X.Y.Z` plus `sha-<12 hex of commit>`.

**Rationale**: Today both images live in one repository and differ only by a work tag (`operator-<sha>`, `api-<sha>`), identified downstream by digest. The spec requires each image to be addressable as `X.Y.Z`, and two images cannot share one tag in one repository. Separate repositories keep the tags clean and let Flux or Argo CD image policies target one image. The chart template already supports a separate API repository, and the API repository default is the only value the chart must now set.

**Consequences**:

- The old package `ghcr.io/felixzmn/weir` stays and is no longer written to. Consumers who override `image.repository` to it must move to the new defaults. The first release under this feature is a patch release by the rules, but its notes include this change.
- New GHCR packages need to be linked to the repository, or the first push by `GITHUB_TOKEN` can be denied. Adding the `org.opencontainers.image.source` label at build time links them. The label flag differs across ko versions (`--image-label` exists in recent releases). If 0.17.1 lacks it, the label is applied with `crane mutate` before the final tag. If that still leaves the package unlinked, the one-time package setting in the quickstart covers it.

**Alternatives considered**:

- Keep one repository with tags `operator-X.Y.Z` and `api-X.Y.Z`. It contradicts "image X.Y.Z" in the spec and makes semver image policies awkward. Rejected.
- Digest-pinned chart defaults, as in 011. The spec requires tag defaults of `X.Y.Z`. A digest override stays available in values. Rejected as the default.

## Decision: Artifact identity without labels

**Decision**: Images are identical when the `sha-<12-hex commit>` tag exists and `X.Y.Z` resolves to the same digest. The push order is `sha-<commit>` first, then `X.Y.Z` by retagging that digest. The chart is identical when its packaged `Chart.yaml` carries the annotation `org.opencontainers.image.revision` equal to the full commit.

**Rationale**: Builds, especially the web bundle, are not guaranteed byte-identical across runs. Rebuilding on retry would produce a different digest for the same commit and fail a legitimate retry. Pushing the commit tag first means a rerun finds the already-built digest and retags it, so retries never rebuild. If `X.Y.Z` exists and points elsewhere, or the commit tag is absent, the artifact came from different input and the run fails (FR-019). For the chart the annotation is stamped into the temp copy at package time, and Helm exposes it through `helm show chart`.

**Alternatives considered**:

- Compare image digests after rebuilding. Flaky unless the build is reproducible. Rejected.
- Store the source commit in an OCI label. It needs an extra mutate step and a config read for every check. Rejected in favor of the tag, which is cheaper to check with `crane digest`.
- Edit `Chart.yaml` in place. Forbidden by FR-011. Rejected. A throwaway copy is used.

## Decision: Chart defaults come from appVersion

**Decision**: `values.yaml` gets `image.tag: ""` and `api.image.tag: ""`. A template helper resolves an image reference as digest if set, else explicit tag if set, else `.Chart.AppVersion`. `Chart.yaml` in the tree becomes the placeholder `0.0.0-dev` for both fields. Packaging uses `helm package --version X.Y.Z --app-version X.Y.Z`.

**Rationale**: Helm flags set the chart version and appVersion with no file edit. With the tag falling back to appVersion, `values.yaml` also needs no edit, so the only temp-copy change is the source-commit annotation. A local checkout renders `…:0.0.0-dev`, which clearly names a placeholder rather than a floating `latest`. The migration helper image is untouched.

**Alternatives considered**:

- Rewrite `values.yaml` tags in the temp copy. It works but needs a text editor step that 011 had to do in Python. Rejected as more moving parts.
- Keep `image.tag: latest`. A floating tag in a published chart breaks "pulls that exact image". Rejected.

## Decision: Automerge dispatches the release

**Decision**: After `gh pr merge` succeeds (or finds the pull request already merged), the automerge job runs `gh workflow run delivery.yml --ref main -f bump=auto`. The job gains `actions: write`. `delivery.yml` accepts `workflow_dispatch` with a `bump` choice of `auto`, `major`, `minor`, `patch`.

**Rationale**: Pushes and merges made with `GITHUB_TOKEN` do not trigger other workflows, with the exception of `workflow_dispatch` and `repository_dispatch`. Feature 011's automerge uses that token, so a merged Dependabot PR would never have started a release. Dispatching with "auto" uses the same decision rules as a push, so a CI-only dependency bump still publishes nothing (FR-025, FR-026). The dispatch run's identity is also `delivery.yml@refs/heads/main`, so signature verification is unchanged.

**Alternatives considered**:

- A personal access token or GitHub App for the merge. It would start the `push` workflow but needs a stored credential, which Principle IV and FR-030 forbid. Rejected.
- Call the publish job from automerge as a reusable workflow. It changes the signing identity and duplicates triggers. Rejected.
- Poll `main` on a schedule. It adds latency and wasted runs. Rejected.

## Decision: Signing, verification, and the tag gate stay keyless

**Decision**: Sign each image and the chart by digest with keyless cosign. Verify against the identity `https://github.com/felixZmn/Weir/.github/workflows/delivery.yml@refs/heads/main` and issuer `https://token.actions.githubusercontent.com`. An artifact that already exists for the same commit is verified; if the signature is missing it is signed, then verified. The Release (and so the tag) is created only after every verification passes (FR-017a).

**Rationale**: It is the mechanism feature 011 already uses and the constitution requires. Keeping the workflow file name keeps existing verification commands valid. Feature 011 deleted an unverifiable tag; this plan never deletes a published tag, because deleting breaks immutability.

**Alternatives considered**:

- Rename the workflow to `release.yml`. It would change the certificate identity for every consumer. Rejected.
- Sign after the tag. A tag would then exist for an unverified release. Rejected.

## Decision: Test publish logic against a real local registry

**Decision**: `hack/release/test/` starts a `registry:2` container, points `publish.sh` at it through environment variables, and replaces cosign with a stub through a `COSIGN` variable. Cases: first publish, rerun skips, a different commit at the same version fails and leaves the original, an interrupted run resumes.

**Rationale**: The skip, fail, and resume behavior is the risky part of the contract, and mocks would not prove registry semantics (Principle XIII). Signing needs GitHub OIDC and cannot run locally, so only that command is stubbed. The seam is read only when `GITHUB_ACTIONS` is unset, so production runs always use real cosign.

**Alternatives considered**:

- Test only the Go decision code. Leaves idempotency unproven. Rejected.
- Run the test against GHCR from CI. It needs credentials on pull requests. Rejected.

## Decision: PR validation builds without credentials

**Decision**: Add a job that runs on pull requests and on pushes, with `contents: read` only. It builds both images with ko into `ko.local` and runs `helm package` into a temp directory using a dummy version. It does not log in anywhere and does not run the decision step.

**Rationale**: FR-002 requires the images and chart to be produced without publishing, so a broken build or chart fails before merge, not during the release. Reusing the ko commands from publish proves the same code path.

**Alternatives considered**:

- Skip build validation on PRs. A build failure would first surface on `main`, after the merge. Rejected.
- Run the full dry-run publish script with a flag. It couples validation to the registry code. Rejected.

## Decision: Remove release marks from 011

**Decision**: Drop the `release:breaking` and `release:incompatible` labels, the `Release-As:` trailer, and the pull-request label lookup. Conventional commit syntax is the only signal.

**Rationale**: FR-009 defines the bump from commit text. Keeping two mark systems would let them disagree. Removing the label lookup also removes the `pull-requests: read` permission. The README text describing marks is replaced.

**Alternatives considered**:

- Keep labels as an override. The manual dispatch already covers forced bumps. Rejected.
