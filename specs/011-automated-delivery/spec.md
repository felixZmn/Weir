# Feature Specification: Automated Delivery

**Feature Branch**: `011-automated-delivery`

**Created**: 2026-11-29

**Status**: Draft

**Superseded in part**: Release versioning, image identity, chart packaging, and release marks are replaced by [012-versioned-release-pipeline](../012-versioned-release-pipeline/spec.md). Its dependency proposal rules, automerge rules, and verification before merge still apply.

**Input**: User description: "as a developer i want to have full cicd capabilities. Dependencies should be updated automatically. images should be build and pushed automatically when required, and the helm chart should also be build and pushed automatically, so that consumer / users of this chart can use automatic tooling to keep their deployments up to date."

## User Scenarios & Testing *(mandatory)*

A maintainer accepts changes on the project's main line. Today, turning those changes into installable images and a chart that operators can follow is a manual release. This feature makes that release automatic: images are published only when their contents change, the chart is published so an operator's existing update tool can move a deployment forward, and newer dependencies are merged after their checks pass. Other changes still wait for a maintainer. The automation does not upgrade any live cluster by itself.

### User Story 1 - Publish images when they change (Priority: P1)

A maintainer accepts a change that affects a shipped component. Without a separate publish step, a new immutable image for each affected component becomes available to install, and a consumer can verify it was published by this project. A change that does not affect an image does not publish one.

**Why this priority**: Operators cannot track a deployment that was never published. Image publication is the smallest release that is useful on its own.

**Independent Test**: Accept a documentation-only change and confirm nothing is published. Accept the first change that affects either shipped component when nothing has been published yet and confirm both images are signed, because there is no previous image to keep. After both images have been published, accept a change that alters only the feed-fetching component and confirm that component has a new signed image and the reader image is unchanged.

**Acceptance Scenarios**:

1. **Given** the main line has a previously published image for a component, **When** a maintainer accepts a change that affects that component, **Then** a new immutable image for that component is available to install within 30 minutes, with no further publish action.
2. **Given** only one of the two shipped components changed, **When** publication finishes, **Then** only the changed component has a new image, and the other keeps its previous immutable identity.
3. **Given** a change does not affect either shipped component, **When** it is accepted, **Then** no new image is published.
4. **Given** a new image was published, **When** a consumer verifies it before install, **Then** the verification succeeds and shows the image came from this project.
5. **Given** image publication fails, **When** a consumer installs, **Then** they still receive the last successfully published image, not a partial or unsigned replacement.

---

### User Story 2 - Publish the chart for automatic upgrades (Priority: P1)

An operator who already installs Weir with an update tool learns that a newer chart version exists, selects it, and upgrades. The new chart version already points at the images from the same publication, so the operator does not clone this repository or edit image references by hand. The update tool performs the upgrade; this project does not reach into the operator's cluster.

**Why this priority**: The request's reason for publishing the chart is that consumers can keep deployments current. A chart that still asks for a floating image, or that lags behind the images, does not do that.

**Independent Test**: Accept a change that affects the reader component. Without editing image references, install the newly published chart version into a test cluster and confirm it runs the reader image from that same publication and the previous feed-fetching image.

**Acceptance Scenarios**:

1. **Given** a publication includes a new image, **When** the chart is published, **Then** its default image references identify exactly the images from that publication: the new identity for each changed component and the previous immutable identity for each unchanged one.
2. **Given** an operator tracks published chart versions with an update tool, **When** a new chart version is published, **Then** the tool can discover it without cloning this repository, and installing it requires no manual image-reference edits.
3. **Given** a change affects the chart but neither shipped image, **When** it is accepted, **Then** a new chart version is published and no image is rebuilt.
4. **Given** the images for a publication are not yet available, **When** publication is still running, **Then** the chart that consumers follow is still the previous complete version.
5. **Given** the images were published and the chart step then fails, **When** a consumer checks the published chart, **Then** the previous chart version remains the one consumers follow, and it still installs.
6. **Given** a chart version was published, **When** the same publication is run again, **Then** that version is not replaced or republished with different contents.
7. **Given** the current chart version is an ordinary release, **When** a maintainer accepts an unmarked change that publishes a chart, **Then** the new chart version and its application version both increment the patch number.
8. **Given** the maintainer marks a change as incompatible, **When** it is published while the major version is 0, **Then** the minor number increments instead of the patch number.
9. **Given** the maintainer marks a change as a breaking change for existing installs, **When** it is published, **Then** the major number increments.

---

### User Story 3 - Propose dependency updates (Priority: P2)

A maintainer finds proposed dependency updates waiting for review, including security fixes, without watching upstream lists. Accepting a proposal is the same kind of change as any other: checks run first, and only then can it publish images or a chart. A proposal that fails its checks never becomes the version consumers install.

**Why this priority**: Staying current on dependencies is explicitly requested, and it is independently useful before any release automation exists. It is second because a failed or unreviewed dependency change must not move consumer deployments.

**Independent Test**: With no maintainer watching package lists for a week, confirm minor and patch updates for each ecosystem share one proposal, each major update has its own proposal, a known security fix appears within 24 hours of its announcement, and rejecting one proposal leaves the other proposals and the published chart untouched.

**Acceptance Scenarios**:

1. **Given** direct dependencies have newer minor or patch versions, **When** the weekly scan runs, **Then** those updates for one ecosystem share one reviewable proposal, each major update has its own proposal, and the main line is unchanged.
2. **Given** a security fix for a direct dependency is announced, **When** 24 hours have passed, **Then** a proposal for that fix exists even if the weekly scan has not run.
3. **Given** one proposal fails its checks or conflicts with the main line, **When** the maintainer looks at the other proposals, **Then** proposals for the other ecosystems, for major updates, and for security fixes are still present and reviewable.
4. **Given** a Dependabot proposal passes verification, **When** the automerge workflow squash-merges it and the change affects a shipped component or the chart, **Then** publication follows the same rules as any other change on the main line.
5. **Given** a proposal has not been accepted, or its checks fail, **When** consumers look at the published chart, **Then** the published chart and images are unchanged.
6. **Given** someone who is not a maintainer proposes a change, **When** that proposal is verified, **Then** verification cannot publish images or a chart.

---

### Edge Cases

- Two accepted changes become ready to publish at the same time: each receives its own version, and neither overwrites the other.
- A publication is retried after a partial failure: already published immutable images are reused, and the chart is published only once a consistent set is available.
- A change affects both shipped components: both images are published, then one chart version that references both.
- The database image, and the database helper image the chart already uses for migration, are not built or published by this automation. A newer upstream database image is not pulled in by a chart publication.
- A dependency update is a major or otherwise incompatible upgrade: it is merged after verification passes, and the publication stays unmarked unless a release label or trailer is present.
- A proposed dependency update refers to a package the project does not directly use: no proposal is opened.
- Publishing credentials are absent or rejected: nothing new is published, and the credentials are not written into the project.
- An image is produced but its signature cannot be verified: it is not the image the chart offers to consumers.
- A documentation-only change, a specification change, or any other change outside the shipped components and the chart publishes neither images nor a chart version.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The automation MUST publish a new immutable image for each shipped component whose contents changed on an accepted main-line change, without a separate manual publish step.
- **FR-002**: The shipped components are the feed-fetching component and the reader component. The automation MUST NOT build or publish the database image or the database helper image the chart uses for migration.
- **FR-003**: A main-line change that does not affect a shipped component MUST NOT publish a new image for it.
- **FR-004**: Every image offered to consumers MUST carry a signature that a consumer can verify before install, and an image whose signature does not verify MUST NOT be referenced by the chart consumers follow.
- **FR-005**: Publishing credentials MUST stay outside the project. The automation MUST NOT store them in the project.
- **FR-006**: An accepted main-line change that affects the chart, or any image the chart installs for a shipped component, MUST publish a new immutable chart version.
- **FR-007**: Each published chart version MUST reference the exact images from the same publication: the new identity of each changed component and the previous immutable identity of each unchanged component.
- **FR-008**: A chart-only accepted change MUST publish a new chart version and MUST NOT rebuild unchanged images.
- **FR-009**: A chart consumer MUST be able to discover and install a new chart version with an existing update tool, without cloning this repository and without editing image references.
- **FR-010**: The chart consumers follow MUST NOT move to a new version until every image that version references is published and verifiable.
- **FR-011**: A failed chart publication MUST leave the previous chart version installable and unchanged.
- **FR-012**: Published image identities and chart versions MUST be immutable. A repeated run MUST NOT replace a published version with different contents.
- **FR-013**: Overlapping publications MUST receive distinct versions and MUST NOT overwrite one another.
- **FR-014**: The automation MUST open reviewable version proposals at least once a week, without a maintainer watching package lists. Minor and patch updates for one ecosystem share one proposal. Each major update has its own proposal.
- **FR-015**: The automation MUST open a proposal for a security fix of a direct dependency within 24 hours of the fix being announced.
- **FR-016**: A Dependabot proposal MUST NOT change the main line until verification succeeds. After that success, the automerge workflow MUST squash-merge it. A proposal that fails verification MUST NOT be merged and MUST publish nothing.
- **FR-017**: A failing or conflicting dependency proposal MUST NOT remove or block proposals for another ecosystem, a major update, or a security fix.
- **FR-018**: The automation MUST verify proposed changes before they can be accepted onto the main line. A change that fails verification MUST publish nothing.
- **FR-019**: A change proposed by someone who is not a maintainer MUST be verifiable without granting it the ability to publish images or the chart.
- **FR-020**: The automation MUST NOT upgrade or modify a live cluster. Upgrades remain the consumer's update tool acting on a published chart version.
- **FR-021**: Each chart publication MUST advance the chart version and the application version together. An ordinary publication increments the patch number. A maintainer MUST be able to mark an accepted change as incompatible so its publication uses the next minor number, or the next major number when the maintainer marks it as a breaking change for existing installs. While the chart's major version is 0, an incompatible chart change increments the minor number unless the maintainer marks it as the first stable major version.

### Key Entities

- **Shipped component**: The feed-fetching component or the reader component. Each has a published image identity. The database and its migration helper are outside this set.
- **Published image**: An immutable, signed image for one shipped component, produced from one accepted change, and safe for a later chart version to keep referencing.
- **Chart release**: One immutable chart version that records the application version and the exact image identity of each shipped component. Consumers follow these releases.
- **Dependency proposal**: A reviewable suggestion to move direct dependencies to newer released versions. Minor and patch updates for one ecosystem share a proposal. A major update is its own proposal. A proposal does not publish anything until it is accepted.
- **Publication**: The ordered result of one accepted main-line change: the images that needed publishing, then at most one chart release that references the resulting image set.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After a maintainer accepts a change that affects a shipped component, each affected component has a new signed image available to install within 30 minutes, with no further publish action.
- **SC-002**: A change that affects neither shipped component nor the chart produces no new image and no new chart version.
- **SC-003**: After a chart publication, a consumer can install that chart version with an update tool and no image-reference edits, and the installed components match the images from that same publication.
- **SC-004**: Every image referenced by a chart version consumers follow verifies as published by this project. An unverifiable image is never the one those chart versions reference.
- **SC-005**: Over any four-week period in which maintainers do not watch package lists, every direct dependency that released a newer minor or patch version is included in its ecosystem's grouped proposal, every major update has its own proposal, and a known security fix is proposed within 24 hours of its announcement.
- **SC-006**: After a failed publication, an unauthorized attempt, or a rejected proposal, the chart version consumers already follow still installs and is unchanged.
- **SC-007**: A maintainer can match each published chart version to the image identity of each shipped component without inspecting a cluster.

## Assumptions

- The only consumer-facing publications come from changes on the main line. A Dependabot proposal reaches the main line only after verification succeeds. Any other unmerged proposal is verified and then discarded or updated; it is not a release channel.
- A dependency update that passes verification is squash-merged without a separate maintainer step. The merge carries no release mark, so a publication increments the patch number, including when the dependency update itself is major. A failed verification does not merge.
- Direct dependencies are the libraries and chart dependencies the project declares, including the external steps the automation itself runs. Transitive dependencies are updated only by way of those direct declarations. Packages the project does not declare are ignored.
- Security announcements are the public advisories for those direct dependencies. The 24-hour window starts when the advisory is public.
- Minor and patch version updates share a proposal per ecosystem. A major update stays separate, so one incompatible upgrade does not ride along with the patch group. A failure inside the patch group can hold that group; it does not close the other ecosystems, the major proposals, or a security proposal.
- Ordinary publications increment the patch number from the current chart version, `0.1.0`. The maintainer marks incompatible and breaking changes at acceptance time; unmarked changes stay patch releases.
- Consumers already install this chart with their own update tooling. This feature publishes versions that tooling can follow. It does not operate those clusters, choose their update policy, or approve their upgrades.
- Images and the chart are published to the registry operators already use to install Weir. Publication does not add a second distribution channel.
- The project rule that published images are signed and that secrets never live in the project still applies. Signing and credential handling are part of publication, not a later hardening pass.
- The database remains the one managed by the database operator already required for install. This automation does not version, mirror, or upgrade that database image.
- Verification covers the same checks the project already requires before a change is accepted. This feature adds publication after acceptance; it does not redefine product behavior.
