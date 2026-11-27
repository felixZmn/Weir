# Feature Specification: Remove the Subscription Control Object

**Feature Branch**: `008-remove-subscription-cr`

**Created**: 2026-11-26

**Status**: Draft

**Input**: User description: "please remove the subscription CR, as in the current implementation this is not longer needed and only unneeded overhead"

## User Scenarios & Testing *(mandatory)*

A person's library is the record of which feeds they follow. The shared feed for an address stays while at least one person follows it, and it is removed when the last follower leaves. A separate Subscription control object used to be a second way to name that same fact. The product no longer writes that object: following, importing, and syncing already record the follow in the library and ensure the shared feed. The object is now overhead. The control plane still lists it on every feed check, so a missing definition stops those checks even when the list is empty.

This feature retires that object. Existing libraries, articles, and feed checks continue. An ordinary upgrade finishes without a manual repair. Afterwards the only control object for a feed is the feed itself.

### User Story 1 - Keep every library through the removal (Priority: P1)

A person who already follows feeds opens the reader after the upgrade and finds the same library: the same feeds, folders, read and starred state, and the same articles. New articles continue to arrive for every feed that still has a follower. The upgrade does not ask an operator to restore a missing definition or to recreate follows.

**Why this priority**: The object is unused, but the checks that list it are on the path that delivers articles. Removing it must not interrupt reading.

**Independent Test**: On an installation that already has follows and saved article state, apply the upgrade and sign in as that person. Confirm the library, folders, and article state match the pre-upgrade library, and that a feed which was due for a check still receives new articles without an operator repairing the installation.

**Acceptance Scenarios**:

1. **Given** a person follows several feeds, some filed in folders, **When** the upgrade completes, **Then** that person still follows those same feeds in those same folders.
2. **Given** a person has read and starred articles, **When** the upgrade completes, **Then** those articles keep the same read and starred state.
3. **Given** a feed still has at least one follower and is due for a check, **When** the upgrade completes, **Then** that check runs and new articles from it appear, with no manual repair step.
4. **Given** the installation previously had no Subscription control objects, **When** the upgrade completes, **Then** every existing follow is still present and every feed those follows use is still checked.

---

### User Story 2 - Keep a feed only while someone follows it (Priority: P1)

Following an address still creates or reuses the one shared feed for that address. Unfollowing leaves the feed in place while anyone else follows it. When the last follower leaves, the feed and the articles stored for it are removed. A Subscription control object is not a follower and cannot keep a feed alive.

**Why this priority**: Retiring the object must leave one clear rule for when a feed exists. Two rules would bring the overhead back.

**Independent Test**: With two people following one address, unsubscribe one and confirm the feed and its articles remain for the other. Unsubscribe the last person and confirm the feed is removed. Follow the address again and confirm a new check starts for that address.

**Acceptance Scenarios**:

1. **Given** nobody follows an address yet, **When** a person follows it from the reader, an OPML import, or a sync client, **Then** one shared feed for that address is ensured and articles from it become available to that person.
2. **Given** two people follow the same address, **When** one unfollows, **Then** the shared feed remains and the other person still receives its articles.
3. **Given** one person is the last follower of an address, **When** that person unfollows, **Then** the shared feed is removed together with the articles stored for it.
4. **Given** a feed was previously kept only by a Subscription control object and no person follows that address, **When** the upgrade completes, **Then** that feed is removed.
5. **Given** a person follows an address that a Subscription control object also named, **When** the upgrade completes, **Then** the follow keeps the feed and the control object is discarded.

---

### User Story 3 - Stop accepting the retired object (Priority: P2)

An operator or an old manifest can no longer create, list, or update a Subscription control object. Submitting a document of that kind does not create a feed and does not recreate the kind. The installation no longer carries permission to manage that kind. Operators still list and watch feeds, which remain the control view of fetch health.

**Why this priority**: The library already works once the object is ignored. Removing the kind is what ends the overhead and the failed checks that happen when the definition is absent.

**Independent Test**: After the upgrade, submit the previous example subscription document and confirm it is rejected as an unknown kind and that no feed appears for its address. List feeds and confirm the feeds people follow are still listed.

**Acceptance Scenarios**:

1. **Given** the upgrade has completed, **When** an operator lists Subscription objects, **Then** the kind is reported as unknown.
2. **Given** a document that used the retired kind to name a feed address, **When** it is submitted after the upgrade, **Then** it is rejected and no feed is created for that address.
3. **Given** the upgrade has completed, **When** an operator lists feeds, **Then** the feeds that still have followers are listed with their existing health.
4. **Given** the installation is new, **When** it is installed, **Then** it includes the feed control object and does not include the Subscription kind.

---

### Edge Cases

- A check is in progress when the kind is removed. The check finishes or is retried under the existing schedule. It is not failed because the Subscription kind is gone.
- The cluster has Subscription objects at upgrade time. Each object is discarded with the kind. A feed those objects named stays only when a person's library still follows that address.
- The same address is followed again after its feed was removed. A new shared feed is ensured and articles are collected again with that feed.
- The reader, OPML import, and sync clients keep their existing subscription actions. People still follow and unfollow feeds. Only the cluster control object of that name is retired.
- An empty installation with no follows gains no feeds from this change.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: An upgrade MUST preserve every existing follow, folder, and saved article state.
- **FR-002**: A person MUST still be able to follow an address from the reader, an OPML import, or a sync client, and that follow MUST ensure the one shared feed for that address.
- **FR-003**: Unfollowing MUST leave the shared feed in place while any other person follows that address.
- **FR-004**: When the last follower of an address leaves, the system MUST remove that shared feed and the articles stored for it.
- **FR-005**: The system MUST NOT treat a Subscription control object as a follower. A feed with no library follow MUST be removed, including a feed that previously existed only because such an object named it.
- **FR-006**: A feed that still has a library follow MUST remain through the removal of the Subscription kind.
- **FR-007**: Feed checks for addresses that still have a follower MUST continue across the upgrade. A missing or removed Subscription kind MUST NOT fail a check or require a manual repair.
- **FR-008**: After the change, creating, listing, or updating a Subscription control object MUST be rejected because the kind does not exist.
- **FR-009**: Submitting a document of the retired kind MUST NOT create a feed and MUST NOT restore the kind.
- **FR-010**: The installation MUST no longer grant permission to manage the retired kind. Permission to manage feeds MUST remain.
- **FR-011**: A new installation and an upgrade of an existing installation MUST both finish as an ordinary install or upgrade, with no manual step to restore libraries or feed checks.

### Key Entities

- **Follow**: A person's choice to receive one feed address, including its place in a folder when they have filed it. Follows are the only record that keeps a shared feed alive.
- **Feed**: The single shared fetch of one address. It stays while at least one follow names that address, and it is removed with its stored articles when the last follow leaves.
- **Subscription control object**: The retired cluster object that used to name an address and an owner beside the library. It is not a follow, and it is no longer part of the product.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On an installation that already has follows, 100% of those follows, their folders, and their saved article state are still present after the upgrade.
- **SC-002**: With two people following one address, unsubscribing one leaves the feed and its articles available to the other. Unsubscribing the last person removes that feed. Following the address again makes its articles available from a new check.
- **SC-003**: After the upgrade, a request to list Subscription objects reports that the kind does not exist, and a request to list feeds still returns every feed that has a follower.
- **SC-004**: Every feed that still has a follower and is due for a check completes that check after the upgrade with no operator repair. No such feed is reported failed because the Subscription kind is absent.
- **SC-005**: Submitting a document of the retired kind creates zero feeds.

## Assumptions

- "Subscription" in the reader, in OPML, and in sync means a follow in a person's library. That vocabulary stays. This feature retires only the cluster control object of that name.
- The product already records follows in the library and ensures a feed from those follows. Nothing in the current product creates Subscription control objects. An empty list of those objects is the expected state of an existing installation.
- Principle VI remains satisfied by library follows: one feed per address, deletion that waits until the feed's stored records are removed with it, and removal when no follow remains. The retired object is not required for that rule.
- A Subscription control object found during the upgrade is discarded. If no library follow names its address, the feed it created is removed. There is no import of those objects into a person's library, because the object has no signed-in follower to attach them to.
- Fetch scheduling, article storage, folders, OPML, sync, icons, and sign-in stay as they are. The feed control object stays. This feature does not add a new way to follow a feed.
