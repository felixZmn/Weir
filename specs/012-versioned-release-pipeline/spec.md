# Feature Specification: Versioned Release Pipeline

**Feature Branch**: `012-versioned-release-pipeline`

**Created**: 2026-12-05

**Status**: Draft

**Input**: User description: "Fully automatic CI/CD release for a project that publishes a private container image and a matching private Helm chart. After I merge shipping work to the default branch (main), I get a new versioned image and a new Helm chart that references that exact image, with no manual Chart.yaml bumps and no hand-pushed version tags. The consuming deployment repo can install/upgrade from the new chart version alone."

## Clarifications

### Session 2026-12-05

- Q: Should every published image and chart also be signed so a consumer can verify it, and should a failed signature stop the release before the tag and GitHub Release? → A: Yes. Every image and the chart is signed. A signing or verification failure fails the run before the tag and GitHub Release are created. A retry skips artifacts that are already signed.
- Q: What should the GitHub Release for `vX.Y.Z` contain besides the tag? → A: Notes that list the counted commits since the previous release and the image and chart references for `X.Y.Z`.

## User Scenarios & Testing *(mandatory)*

A maintainer merges work to `main`. Today, the version a consumer installs depends on hand-edited chart metadata and on per-component image identities. This feature replaces that with one release identity, `X.Y.Z`, derived from the commit history. For one release, the same `X.Y.Z` names the published images, the published chart, the git tag `vX.Y.Z`, and the GitHub Release. A maintainer never tags, packages, or logs in to a registry by hand. The consuming deployment repository can move to the new chart version alone, because that chart already points at the matching images. Upgrading any live cluster stays outside this feature.

### User Story 1 - Merge shipping work and get a matching image and chart (Priority: P1)

A maintainer merges a change that touches shipping paths to `main`. Without any further step, a new version `X.Y.Z` is computed, the private images are published as `X.Y.Z`, the private chart is published as `X.Y.Z` with default image tags of `X.Y.Z`, and finally the tag `vX.Y.Z` and a GitHub Release appear on that commit. The maintainer can then find image `X.Y.Z` and chart `X.Y.Z` in the registry, and installing the chart pulls those images by default.

**Why this priority**: This is the whole value of the feature. Without it, there is no release the consumer can follow.

**Independent Test**: Merge a small change to an application source file on `main` and wait for the run to finish. Confirm the images and chart exist at the same new version, that `helm template` of the published chart shows image references ending in that version, that the tag and GitHub Release exist on the merge commit, and that `Chart.yaml` in the repository was not modified by the run.

**Acceptance Scenarios**:

1. **Given** the latest tag is `v1.4.2` and a merged change touches a shipping path with a non-conventional commit message, **When** the release run completes, **Then** images and chart `1.4.3` exist, the chart's default image tags are `1.4.3`, and tag `v1.4.3` and a GitHub Release exist on the merged commit.
2. **Given** a release run is in progress, **When** the images are not yet available, **Then** no chart with that version is visible, and no tag or GitHub Release for that version exists.
3. **Given** the images were published and the chart publication then failed, **When** a consumer looks for the latest version, **Then** no tag or GitHub Release for that version exists, so the latest tag still names the last fully released version.
4. **Given** a release completed, **When** a maintainer inspects the repository history, **Then** no commit was added to `main` by the release run, and the only version record in git is the tag `vX.Y.Z`.
5. **Given** a release completed, **When** the chart is pulled and rendered, **Then** its chart version and application version equal `X.Y.Z`, even though the chart metadata checked into the repository is only a placeholder.
6. **Given** each image was published, **When** a maintainer looks it up, **Then** it carries both the tag `X.Y.Z` and an immutable short-sha tag for the source commit.
7. **Given** a release completed, **When** a consumer verifies each image and the chart against this project's identity, **Then** verification succeeds for every one of them.
8. **Given** an image or the chart was published but its signature is missing or does not verify, **When** the run reaches that point, **Then** the run fails, and no tag or GitHub Release is created for that version.
9. **Given** a release completed, **When** a maintainer opens the GitHub Release for `vX.Y.Z`, **Then** its notes list the counted commits since the previous release tag, leave out commits containing `[skip release]`, and give the image and chart references for `X.Y.Z`.

---

### User Story 2 - Quiet when nothing ships; safe on pull requests (Priority: P1)

A maintainer merges documentation, specification, test, or tooling-only work and nothing new is published. A pull request, including one from a dependency bot or from a fork, runs tests and build validation but cannot publish anything. A maintainer can also mark a commit with `[skip release]` so it does not contribute to a release.

**Why this priority**: A pipeline that releases on every merge, or from pull requests, would flood consumers with versions and risks publishing unreviewed code. This is as important as the release itself.

**Independent Test**: Open a pull request that changes a shipping file and confirm validation runs and no image, chart, tag, or release appears. Merge a documentation-only change and confirm no new version appears. Merge a shipping change whose message contains `[skip release]` and confirm no new version appears.

**Acceptance Scenarios**:

1. **Given** a pull request that touches shipping paths, **When** its checks run, **Then** tests and build validation run, including producing the images and the chart without publishing them, and no image, chart, tag, or GitHub Release is created.
2. **Given** a merge to `main` that changes only non-shipping paths, **When** the pipeline runs, **Then** it publishes nothing and creates no tag.
3. **Given** a merge to `main` that changes both a shipping and a non-shipping path, **When** the pipeline runs, **Then** it publishes a release.
4. **Given** a merge to `main` whose only shipping changes are in commits containing `[skip release]`, **When** the pipeline runs, **Then** it publishes nothing.
5. **Given** several unreleased commits since the last tag where one contains `[skip release]` and another touches shipping paths without it, **When** the pipeline runs, **Then** a release is published, and the skipped commit neither triggers the release nor influences the bump size.
6. **Given** a merge to `main` with commit type `docs`, `chore`, `ci`, or `test` that touches shipping paths, **When** the pipeline runs, **Then** it publishes a patch release. Commit type never skips a release.
7. **Given** a pull request from a contributor without write access, **When** its checks run, **Then** no publishing credentials are available to it.

---

### User Story 3 - Version is derived from commits, not typed (Priority: P1)

The maintainer writes commits in the conventional style and gets the version bump that style implies. Commits that do not follow the style, such as free-form dependency-bot messages, still release as patches.

**Why this priority**: Without derivation from history, a maintainer must edit a version number by hand, which is the manual step this feature exists to remove.

**Independent Test**: With the last tag `v1.4.2`, merge one change in each of these forms and confirm the resulting versions: a `fix:` commit, a `feat:` commit, a `feat!:` commit, a commit with a `BREAKING CHANGE:` footer, a commit with a free-form message.

**Acceptance Scenarios**:

1. **Given** the last tag is `v1.4.2`, **When** unreleased shipping commits contain a `feat`, **Then** the next version is `1.5.0`.
2. **Given** the last tag is `v1.4.2`, **When** unreleased shipping commits contain a type with `!` or a `BREAKING CHANGE` footer, **Then** the next version is `2.0.0`, regardless of other commits.
3. **Given** the last tag is `v1.4.2`, **When** unreleased shipping commits contain only `fix`, `chore`, `refactor`, `perf`, `docs`, `ci`, or non-conventional messages, **Then** the next version is `1.4.3`.
4. **Given** several unreleased commits of mixed kinds, **When** the version is derived, **Then** the highest bump among the counted commits wins.
5. **Given** the current commit already has tag `vX.Y.Z`, **When** the release run is retried, **Then** it reuses `X.Y.Z` and does not compute a newer version.
6. **Given** no `vX.Y.Z` tag exists yet, **When** the first release runs, **Then** the bump is computed from version `0.0.0`.

---

### User Story 4 - Retries are safe and never overwrite (Priority: P1)

A release run fails halfway, a maintainer reruns it, or two merges land close together. The release for a given version either completes with the same artifacts or fails visibly. It never silently replaces something that consumers may already have pulled.

**Why this priority**: Versioned artifacts that can change after publication make a release identity meaningless. Retries are the normal way to recover from a transient registry failure.

**Independent Test**: Run a release, then rerun it for the same commit and confirm it succeeds without changing any artifact. Then simulate a pre-existing artifact for the same version that came from a different commit and confirm the run fails without changing it.

**Acceptance Scenarios**:

1. **Given** image `X.Y.Z` exists from the same source commit and is already signed, **When** the run is retried, **Then** the image step is skipped as identical and the run continues to the chart step.
1a. **Given** image `X.Y.Z` or chart `X.Y.Z` exists from the same source commit but has no verifiable signature, **When** the run is retried, **Then** the run signs it, verifies it, and continues, without changing its contents.
2. **Given** image `X.Y.Z` or chart `X.Y.Z` exists but was produced from a different source commit or with different contents, **When** the run reaches that artifact, **Then** the run fails with a message that names the conflicting artifact, and the existing artifact is unchanged.
3. **Given** the image and chart `X.Y.Z` both exist and are identical but the tag is missing, **When** the run is retried, **Then** it creates the tag and GitHub Release and the whole run succeeds.
4. **Given** two merges to `main` close together, **When** their release runs overlap, **Then** neither run cancels the other while it is publishing, and each version is published from a consistent state.
5. **Given** a queued run's commit is already covered by a newer release tag, **When** that run starts, **Then** it publishes nothing and exits successfully.

---

### User Story 5 - Dependency updates release themselves (Priority: P2)

The project's existing dependency automation opens update pull requests. The bot does not edit chart version metadata. When one is merged and it touches shipping paths, it produces a patch release without human action. When it only changes CI configuration, nothing is released.

**Why this priority**: Staying current on dependencies is already in place and must keep working. It is secondary because it reuses the rules from the stories above.

**Independent Test**: Merge a dependency PR that changes a lockfile and confirm a patch release. Merge a dependency PR that changes only a CI workflow file and confirm no release.

**Acceptance Scenarios**:

1. **Given** a dependency PR touches an application lockfile, base-image reference, chart dependency, or application source and is merged, **When** the pipeline runs, **Then** a patch release is published, whatever the commit message type, even when the update itself is a major version bump.
2. **Given** a dependency PR changes only files under the CI configuration path, **When** it is merged, **Then** no release is published.
3. **Given** a dependency PR is open, **When** it is validated, **Then** it does not need to bump any chart version metadata to pass.
4. **Given** a dependency PR is merged by the existing automerge automation rather than a person, **When** the merge lands on `main`, **Then** the release pipeline still runs for it.

---

### User Story 6 - Maintainer can force or auto-derive a release by hand (Priority: P3)

A maintainer can start a release manually from `main` and choose to let the commits decide the bump, or to force a major, minor, or patch bump. This is for unusual situations, such as recovering from a conflicting artifact or cutting a deliberate release.

**Why this priority**: The automatic path covers normal use. The manual path is a convenience and a recovery tool.

**Independent Test**: Start a manual release with "auto" on a commit that has no shipping changes since the last tag and confirm no release. Start one forcing "minor" and confirm the next minor version is released in full.

**Acceptance Scenarios**:

1. **Given** a manual start with "auto", **When** it runs, **Then** it follows the same path and bump rules as a push, including publishing nothing when nothing qualifies.
2. **Given** a manual start forcing "major", "minor", or "patch" and the current commit has no release tag, **When** it runs, **Then** it releases the version that results from applying that bump to the last tag, even if no shipping path changed.
3. **Given** a manual start when the current commit already has tag `vX.Y.Z`, **When** it runs, **Then** it reuses `X.Y.Z` as for a retry.
4. **Given** a manual start from a branch other than `main`, **When** it is requested, **Then** it does not publish.

---

### Edge Cases

- A release is retried after a partial failure when the new head of `main` has moved on and a fresh version would be computed: the new version is published from the new head. Any orphaned artifacts from the earlier attempt remain and are never tagged. If the new head computes to the same version as the orphan, the run fails on the conflict (see User Story 4), and the maintainer recovers with a manual start that forces a higher bump.
- A squash merge commit message lists several conventional commits in its body: the squash commit's own header and footers decide the bump; nothing is parsed from the body unless it contains a `BREAKING CHANGE` footer.
- A merge changes a shipping path and carries `[skip release]` in the squash message: it does not release by itself, but its content is still included in the next release's images because those are built from the head commit.
- A commit message contains `[skip release]` only in a quoted revert or discussion line: it still counts as the marker, because the rule is on the message text.
- A rename or deletion of a non-shipping file is a non-shipping change; deletion of a shipping file is a shipping change.
- A path that is not in the non-shipping list is shipping. A new top-level directory is shipping until the list says otherwise.
- The registry rejects credentials: nothing is published, no tag is created, and the run fails.
- Signing is unavailable or a signature does not verify: the run fails, and no tag or GitHub Release is created. A rerun completes the signing for identical artifacts.
- The image publishes but the registry is unavailable for the chart: no tag is created, the failure is visible, and a rerun resumes.
- The same chart version is requested while a different chart already exists for it: the run fails; it does not overwrite.
- The `main` branch protection or token permissions prevent tag creation after publishing: the run fails visibly, and the rerun completes the tag from the existing artifacts.
- Tags created by hand that do not match `vX.Y.Z` are ignored when finding the last release.
- A version tag is pushed by hand: it never starts a publication, and only a run on `main` publishes.

## Requirements *(mandatory)*

### Functional Requirements

**Release trigger**

- **FR-001**: A push to `main` whose counted commits change at least one shipping path MUST start a release that publishes.
- **FR-002**: A pull request MUST run tests and build validation of the images and chart. It MUST NEVER publish an image, chart, tag, or GitHub Release, and MUST NOT have access to publishing credentials.
- **FR-003**: A push to `main` that changes only non-shipping paths MUST NOT publish and MUST NOT create a tag.
- **FR-004**: A commit whose message contains `[skip release]` MUST NOT contribute to a release. Its changed paths MUST NOT make a release necessary, and its message MUST NOT influence the bump.
- **FR-005**: The release decision MUST be computed over all commits since the last `vX.Y.Z` tag, so commits left unreleased by an earlier failed run are still released.
- **FR-006**: A manual start MUST let the maintainer choose "auto", "major", "minor", or "patch". With "auto" the normal rules decide whether and how to release. With a forced level the release is published even when no shipping path changed, unless the current commit already carries a release tag. A manual start MUST NOT publish from any branch other than `main`.
- **FR-007**: Commit type MUST NEVER be used to skip a release. Only changed paths and `[skip release]` may skip.
- **FR-008**: The non-shipping paths are `specs/`, `*.md`, `.cursor/`, `.claude/`, `.opencode/`, `.specify/`, `.github/`, `test/`, `tests/`, `testdata/`, files named `*_test.go`, and the repository's release-tooling directory `hack/`. Every other path is shipping.

**Versioning**

- **FR-009**: The next version MUST be derived from the conventional commits that count since the last `vX.Y.Z` tag. A `feat` commit gives a minor bump. A type with `!` or a `BREAKING CHANGE` footer gives a major bump. Every other counted commit gives a patch bump. The highest bump wins.
- **FR-010**: A commit that does not follow the conventional style, including free-form dependency-bot messages, MUST give a patch bump when it counts.
- **FR-011**: The git tag `vX.Y.Z` MUST be the only version record in git. The pipeline MUST NOT commit a version change to `main`, and MUST NOT require the chart metadata in the repository to carry the current version.
- **FR-012**: The published chart MUST have its chart version and application version set to `X.Y.Z` when it is packaged, and its default image tags set to `X.Y.Z`.
- **FR-013**: If the head commit already carries tag `vX.Y.Z`, a rerun MUST reuse `X.Y.Z`.
- **FR-014**: With no earlier release tag, the first bump MUST be computed from `0.0.0`.

**Publish contract**

- **FR-015**: A release MUST publish each shipped image as `X.Y.Z`, plus an immutable short-sha tag of the source commit. The shipped images are the operator image and the API-and-web image the chart already installs. Both receive the same `X.Y.Z`.
- **FR-016**: The chart MUST be packaged and published only after every shipped image for that version exists in the registry.
- **FR-017**: The tag `vX.Y.Z` and a GitHub Release MUST be created on the released commit only after every image and the chart have been published and their signatures verified.
- **FR-017a**: Every published image and the chart MUST be signed, and a consumer MUST be able to verify each signature against this project's identity. A signing or verification failure MUST fail the run before the tag and GitHub Release are created. A retry MUST sign an identical artifact that lacks a signature, and MUST NOT sign or alter an artifact that differs (FR-019).
- **FR-017b**: The GitHub Release notes MUST list the counted commits since the previous release tag and the image and chart references for `X.Y.Z`. They MUST NOT list commits containing `[skip release]`.
- **FR-018**: Publication MUST NOT depend on a separate workflow started by a tag. The tag MUST be created by the same run that published, and creating it MUST NOT be required in order to start any later publishing step.
- **FR-019**: A retry for the same version MUST skip an artifact that already exists and is identical, and MUST FAIL without overwriting if an existing artifact differs. An artifact is identical if it records the same source commit and content as the one that would be published.
- **FR-020**: Overlapping release runs on `main` MUST NOT cancel each other once publishing has started. A run whose commit is already covered by a release tag MUST publish nothing.
- **FR-021**: A failed run MUST leave every previously published version and its tag unchanged and still installable.
- **FR-022**: The chart's default pull settings MUST allow a consumer to install from the private registry using the consumer's own pull credentials, with no edit to image references.

**Dependency automation**

- **FR-023**: The project's existing dependency automation MUST remain in place. A dependency pull request MUST NOT need to edit chart version metadata.
- **FR-024**: A merged dependency pull request that changes a shipping path MUST produce a patch release automatically, even when its commit type is not `fix` and even when the update is a major version bump of a dependency.
- **FR-025**: A merged dependency pull request that changes only non-shipping paths, such as CI configuration, MUST NOT produce a release.
- **FR-026**: A merge performed by the existing automerge automation MUST start the release pipeline in the same way as a merge by a person.

**Operator outcomes**

- **FR-027**: A normal release MUST NOT require a maintainer to create a tag, package a chart, or log in to a registry.
- **FR-028**: After a successful release, a maintainer MUST be able to find image `X.Y.Z` and chart `X.Y.Z` using the version alone, and the chart MUST pull that image by default.
- **FR-029**: Failures MUST be visible in the run and MUST name the artifact or step that failed.
- **FR-030**: Credentials MUST NOT be stored in the repository.
- **FR-031**: The pipeline MUST NOT upgrade or modify any live cluster. Deployment and GitOps auto-upgrade remain out of scope.

### Key Entities

- **Release identity (`X.Y.Z`)**: The one semantic version shared by the images, the chart, the git tag, and the GitHub Release of a single release.
- **Shipping path**: Any repository path not on the non-shipping list. A change to one makes a release necessary.
- **Counted commit**: A commit since the last release tag that does not contain `[skip release]`. Counted commits decide whether a release is needed and how large the bump is.
- **Release tag (`vX.Y.Z`)**: The git tag that records a fully completed release. It is created last.
- **Published image**: A private image for a shipped component with tags `X.Y.Z` and a short-sha of its source commit. Neither is ever changed after publication.
- **Published chart**: A private chart version `X.Y.Z` whose application version and default image tags are `X.Y.Z`.
- **Release run**: One execution of the pipeline on `main`, which is a push, a manual start, or a retry. It ends with a full release, a no-op, or a visible failure.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After a shipping change is merged to `main`, a maintainer can find image `X.Y.Z`, chart `X.Y.Z`, tag `vX.Y.Z`, and a GitHub Release within 30 minutes with zero manual commands.
- **SC-002**: In 100% of releases, installing the published chart with only the consumer's own pull credentials runs the images of the same `X.Y.Z`, with no image-reference edits. Every image and the chart of that release also verifies as published by this project.
- **SC-003**: Across 20 consecutive merges of documentation-only, specification-only, test-only, or CI-only changes, zero new versions are published.
- **SC-004**: Across all pull requests, including those from forks and bots, zero images, charts, tags, or GitHub Releases are created.
- **SC-005**: Rerunning a completed release for the same commit changes zero artifacts. Rerunning when a differing artifact exists fails in 100% of cases and leaves the existing artifact unchanged.
- **SC-006**: Across a set of test commits covering `fix`, `feat`, `feat!`, `BREAKING CHANGE`, `chore`, `docs`, and free-form messages that touch shipping paths, the computed version matches the bump rules in 100% of cases.
- **SC-007**: After a merged shipping dependency update, a patch release exists within 30 minutes with no human action. After a merged CI-only dependency update, no release exists.
- **SC-008**: The history of `main` contains zero commits authored by the release pipeline.
- **SC-009**: After any failed run, the latest tag and the latest chart that a consumer can see still refer to the last fully completed release.

## Assumptions

- Images and chart are published to private `ghcr.io` locations that already exist for this project, and consumers hold the pull credentials. Registry visibility and access are managed outside this feature.
- The project ships two images, the operator and the API-and-web image, and one Helm chart. Unlike a single-image project, both images are published under the same `X.Y.Z` on every release. They are not versioned independently.
- The database image and the helper image used for migrations are third-party and are not built or published by this pipeline.
- The default branch is `main`, and the repository is hosted on GitHub, so tags and releases are GitHub tags and GitHub Releases.
- The existing dependency automation is Dependabot, which merges verified pull requests through the project's automerge workflow. This feature keeps both. Free-form messages such as those from Renovate are handled the same way, as patch releases.
- The existing `v0.1.1` tag is the starting point, and the first release made by this pipeline continues from it.
- A breaking change at a major version of 0 bumps the major version, so the first breaking change after `0.x` releases `1.0.0`. This replaces the earlier rule in feature 011, where a breaking change at major 0 bumped the minor number.
- This feature replaces the release and versioning mechanism of feature 011 (`011-automated-delivery`), including its chart-version stepping from the in-tree chart and its per-component image identities. The earlier feature's dependency proposal rules, automerge rules, and verification before merge continue to apply. Signing is restated in this feature as FR-017a.
- "Identical" for an existing artifact means it records the same source commit and the same contents. How this is recorded is a planning decision.
- Commit-message conventions follow the Conventional Commits style. Squash merges use the pull request title as the commit header, so maintainers write PR titles in this style.
- Test files kept next to source code (`*_test.go`) do not change what is shipped, so changes limited to them do not release. A change that mixes them with other shipping files does release.
- A forced manual release on a commit with no new shipping change is allowed for recovery and deliberate cuts; the maintainer accepts that the images are rebuilt from the same sources.
- A conflicting artifact left by an earlier failed attempt is resolved by a manual start with a higher forced bump. This is a documented recovery step and is not part of a normal release.
- Automatic deployment, GitOps auto-upgrade of the consuming installation, and cluster operation are out of scope.
