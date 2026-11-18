# Feature Specification: Identity and Multi-User API

**Feature Branch**: `002-multi-user-api`

**Created**: 2026-11-18

**Status**: Draft

**Input**: User description: "Feature 002 — Identity and the multi-user API. Human users authenticate via standard OIDC only (issuer, discovery, JWKS, standard claims); IdP is deployment-time config with zero IdP-product code. Auto-provision on first login by subject claim. Stories: OIDC login to empty workspace; create subscription by URL with shared Feed idempotency; private read/star state over shared articles; folders; delete subscription with last-subscriber Feed GC. Acceptance: 401 for missing/expired tokens; cross-user isolation proven by negative tests; concurrent same-URL subscribe yields one Feed; API tests against ephemeral DB + generic OIDC container; API deployment has no internet egress."

## Clarifications

### Session 2026-11-18

- Q: How should the API get OIDC discovery and JWKS for token validation while having no general internet egress? → A: Narrow NetworkPolicy: API may reach only the configured issuer host
- Q: Where should each user’s subscription records live relative to the shared Feed control-plane objects? → A: Per-user subscriptions in app storage (data-plane); ensure one shared Feed per URL and GC when zero users remain
- Q: When user A requests or mutates user B’s subscription, folder, or article-state by id, what should the API return? → A: HTTP 404 Not Found (or empty list) so foreign ids are not confirmed
- Q: Must the API validate the access token’s audience (`aud`) against a deployment-configured value? → A: Yes — audience (or equivalent client id) is required config; mismatch → 401
- Q: What should the default article list return for an authenticated user with no filter query params? → A: All subscribed articles (newest first); optional unread/starred filters

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Sign In and Receive a Private Workspace (Priority: P1)

As a user, I authenticate with my organization's OIDC provider and gain access to my own empty workspace (no subscriptions, no articles, no folders until I add them). My stable identity is the OIDC subject (`sub`). The first successful login provisions my account automatically—no admin invite or local password.

**Why this priority**: Without trusted identity and auto-provisioned users, no multi-user features are safe or usable.

**Independent Test**: Complete OIDC sign-in against a generic OIDC provider; call a “me/workspace” style endpoint with the issued access token; observe a provisioned user bound to `sub` and an empty personal workspace. Repeat with a second user and confirm separate empty workspaces.

**Acceptance Scenarios**:

1. **Given** a configured OIDC issuer and a new subject who has never used the product, **When** they present a valid access token from that issuer, **Then** the system provisions a user for that `sub` and returns their empty workspace.
2. **Given** an already provisioned user, **When** they authenticate again with the same `sub`, **Then** no duplicate user is created and they regain the same workspace.
3. **Given** no token, an invalid token, or an expired token, **When** any protected endpoint is called, **Then** the response is 401 (not 500).

---

### User Story 2 - Subscribe by URL with Shared Fetch (Priority: P1)

As a user, I create a subscription by feed URL through the API. The underlying shared Feed is ensured idempotently: if anyone already subscribes to that URL, we share one Feed and no second fetcher appears—including when two users subscribe to the same URL at the same time.

**Why this priority**: Subscriptions are the core product action; incorrect sharing would double fetch cost and break the 001 control-plane model.

**Independent Test**: Authenticated user A posts a subscription for URL U; observe A’s subscription and exactly one shared Feed for U. User B posts the same URL; still one Feed. Concurrent A+B subscribe to a fresh URL; still exactly one Feed afterward.

**Acceptance Scenarios**:

1. **Given** an authenticated user and a valid feed URL, **When** they create a subscription, **Then** they own a personal subscription for that URL and a shared Feed for the normalized URL exists (created if absent).
2. **Given** user A already subscribed to URL U, **When** user B subscribes to U, **Then** exactly one Feed remains for U and both users have their own subscriptions.
3. **Given** two authenticated users concurrently creating subscriptions to the same new URL, **When** both requests complete, **Then** exactly one Feed exists for that URL (race handled, not ignored).

---

### User Story 3 - Private Read and Star State (Priority: P1)

As a user, I see articles only from feeds I subscribe to. I mark articles read or starred. My read/star state is private to me even though article content is shared across subscribers.

**Why this priority**: Cross-user leakage of read state or feed membership is a correctness failure, not a later hardening item.

**Independent Test**: Users A and B share a feed URL; both see the same article bodies for that feed. A marks an article read/starred; B’s view is unchanged. A cannot list B’s subscriptions or B’s read/star state (negative tests).

**Acceptance Scenarios**:

1. **Given** user A subscribed to U and articles stored for that feed, **When** A lists articles with no filter params, **Then** all articles from A’s subscriptions appear (newest first) with A’s personal read/star flags; optional filters MAY restrict to unread or starred.
2. **Given** users A and B both subscribed to U, **When** A marks an article read and starred, **Then** B still sees that article as unread/unstarred for B.
3. **Given** authenticated user A, **When** A attempts to get or mutate B’s subscriptions, folders, or read/star state by id, **Then** the API returns HTTP 404 with no cross-user data; listing another user’s resources is not possible (lists are scoped to the caller and return only the caller’s rows, empty when none).

---

### User Story 4 - Organize Subscriptions into Folders (Priority: P2)

As a user, I organize my subscriptions into folders (named groupings I control).

**Why this priority**: Improves personal navigation but is secondary to auth, subscribe, and isolation.

**Independent Test**: User creates folders, assigns subscriptions to folders, lists folder contents; another user cannot see those folders.

**Acceptance Scenarios**:

1. **Given** an authenticated user, **When** they create a folder with a name, **Then** the folder appears only in their workspace.
2. **Given** a user with subscriptions and folders, **When** they move a subscription into a folder, **Then** subsequent lists show that membership for that user only.
3. **Given** user A’s folder ids, **When** user B requests or mutates them, **Then** B receives HTTP 404 and A’s folders are unchanged.

---

### User Story 5 - Unsubscribe and Trigger Shared Feed GC (Priority: P2)

As a user, I delete my subscription. If I was the last subscriber to that feed URL, the shared Feed is garbage-collected end-to-end (extending 001 finalizer behavior through the API). If others still subscribe, the Feed and its stored articles remain.

**Why this priority**: Completes the multi-user lifecycle; prevents orphan fetch load when the last human leaves a feed.

**Independent Test**: Two users subscribe to U; A deletes subscription → Feed remains; B deletes → Feed and feed items are removed and fetching stops.

**Acceptance Scenarios**:

1. **Given** two users subscribed to U, **When** one deletes their subscription, **Then** the shared Feed remains and the other user still receives articles.
2. **Given** one remaining subscriber to U, **When** they delete their subscription, **Then** the shared Feed is removed after cleanup and stored items for that feed are deleted.
3. **Given** a user deletes a subscription they do not own, **When** the request is made, **Then** the API returns HTTP 404 without affecting another user’s data.

---

### Edge Cases

- Expired access token: 401 on protected routes; no partial writes.
- Token with valid signature but wrong issuer or wrong audience: 401.
- Missing `sub` claim: reject authentication (401); do not provision a user.
- Duplicate subscribe to same URL by the same user: idempotent success or conflict with no duplicate personal subscription rows.
- Invalid feed URL syntax on subscribe: 4xx with clear error; no Feed created.
- Empty workspace listing: success with empty collections, not error.
- Default article list with no filters: all articles from current subscriptions, newest first; unread/starred filters narrow the set when requested.
- Folder delete with subscriptions inside: subscriptions become unfiled (or reject delete until empty)—default: unfiled on folder delete.
- API process must not have general internet egress; manifests/tests must allow egress only to the configured OIDC issuer host (plus required in-cluster dependencies), not arbitrary hosts.
- Concurrent unsubscribe of last two subscribers: Feed still ends GC’d exactly once (no stuck finalizer / no leaked Feed).
- Access to another user’s subscription, folder, or article-state by id: HTTP 404 (never 403); no body fields that reveal the foreign resource.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The product MUST expose a multi-user application API for humans; authentication MUST use only standard OIDC (issuer URL, discovery document, JWKS validation, standard claims including `sub`). The codebase MUST contain zero references to any specific IdP product name or vendor SDK.
- **FR-002**: IdP connection details MUST be deployment-time configuration (issuer, expected audience / client id for token `aud` validation, and a secret reference for the client secret as required by the chosen OIDC client profile)—not compiled into the application. Audience configuration is mandatory; tokens whose `aud` does not match MUST be rejected with HTTP 401.
- **FR-003**: The system MUST NOT implement local accounts or password storage.
- **FR-004**: On first successful authentication, the system MUST auto-provision a user keyed by the OIDC `sub` claim; subsequent logins with the same `sub` MUST reuse that user.
- **FR-005**: Missing, malformed, invalid, or expired bearer tokens on protected endpoints MUST yield HTTP 401 (never HTTP 500 solely due to auth failure). Invalid includes wrong issuer, failed signature/JWKS checks, missing `sub`, and audience (`aud`) mismatch against required deployment config.
- **FR-006**: Authenticated users MUST be able to create, list, and delete their own subscriptions by feed URL through the API.
- **FR-007**: Creating a subscription MUST persist a per-user subscription in the application data plane (not as the primary user-facing record in etcd) and MUST ensure exactly one shared Feed control-plane object for the normalized feed URL (idempotent with feature 001 identity rules), including under concurrent create from multiple users.
- **FR-008**: Users MUST only see articles belonging to feeds they currently subscribe to. The default article list (no filter query params) MUST return all such articles newest-first; the API MUST support optional filters for unread-only and starred-only.
- **FR-009**: Users MUST be able to mark articles read/unread and starred/unstarred; those flags MUST be per-user and MUST NOT alter another user’s flags or the shared article body.
- **FR-010**: Users MUST be able to create, rename, list, and delete personal folders and assign subscriptions to folders.
- **FR-011**: Deleting a user’s subscription MUST remove only that user’s data-plane subscription; when no data-plane subscriptions remain for the feed URL, the shared Feed MUST be garbage-collected (including stored items), preserving feature 001’s last-subscriber GC semantics with data-plane subscriptions as the ownership source of truth.
- **FR-012**: Cross-user isolation MUST be enforced on every list/get/mutate path for subscriptions, folders, and read/star state. Get/mutate of another user’s resource id MUST return HTTP 404 (not 403). Lists MUST be scoped to the authenticated caller only (empty when they have no rows). Negative tests MUST prove user A cannot access user B’s data and that foreign ids are not confirmed via 403.
- **FR-013**: The API workload MUST run as a separate deployable unit from the feed operator. Network policy MUST deny general internet egress for the API and MUST allow egress only to the configured OIDC issuer host (for discovery and JWKS) plus in-cluster dependencies required to serve the API (e.g. database, Kubernetes API as needed). Test manifests MUST reflect that constraint.
- **FR-014**: API integration tests MUST run against an ephemeral database instance and a containerized generic OIDC provider (not a vendor-specific mock).
- **FR-015**: Article content remains shared in durable storage; user-specific state (subscriptions, folders, read/star) MUST NOT be stored on Feed custom-resource status.

### Key Entities

- **User**: Provisioned from OIDC `sub` (stable id); optional profile fields from standard claims (e.g. email) when present.
- **Subscription**: Per-user interest in a feed URL stored in the application data plane; drives shared Feed lifecycle (ensure on create, GC when zero remain); may reference a folder.
- **Feed**: Shared control-plane feed (from feature 001); one per normalized URL; not the store of per-user subscription rows.
- **Article (Item)**: Shared fetched content; visible to a user only via their subscriptions.
- **ArticleState**: Per-user read and starred flags for an article.
- **Folder**: Per-user named grouping of that user’s subscriptions.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A new user can go from OIDC login to a personalized empty workspace in under 2 minutes in a standard test environment.
- **SC-002**: 100% of protected API calls without a valid token (missing, invalid, or expired) return 401 in automated auth tests.
- **SC-003**: Negative isolation tests pass at 100%: user A cannot list, read, or mutate user B’s subscriptions, folders, or read/star states.
- **SC-004**: In a concurrent subscribe stress test (N≥2 users, same URL), final shared Feed count for that URL is exactly 1 in 100% of runs (no flakes attributed to “unlikely race”).
- **SC-005**: After the last subscriber to a URL unsubscribes, the shared Feed and its stored articles are gone within one cleanup cycle; remaining subscribers are unaffected when they were not last.
- **SC-006**: Two subscribers to the same feed can independently mark the same article read/starred; each sees only their own flags while both can access the shared article body. Default article list (no filters) includes both read and unread items newest-first; unread/starred filters behave as specified in automated list tests.
- **SC-007**: Automated API integration suite runs successfully using an ephemeral database and a generic containerized OIDC provider, with zero vendor-specific IdP test doubles.
- **SC-008**: Deployed API manifests under test show no general internet egress; egress to the configured OIDC issuer (when required for discovery/JWKS) is explicitly allowed and token validation still succeeds for issued test tokens.

## Assumptions

- Clients perform the interactive OIDC login with the IdP; the API validates access tokens (bearer JWT) via discovery/JWKS material and does not store user passwords. Expected token audience is required deployment config; audience mismatch is treated like any other invalid token (401).
- OIDC `sub` is the sole stable user key; `email` may be stored when present but is not required for authorization.
- Feed URL normalization and Feed identity continue to follow feature 001 / constitution rules.
- Folders are flat (no nested folders) in this feature; a subscription belongs to at most one folder; deleting a folder unfiles its subscriptions.
- Duplicate subscribe by the same user to the same URL is idempotent (returns the existing subscription).
- The API MAY reach only the configured OIDC issuer host for discovery/JWKS (narrow egress allow-list). It MUST NOT have unrestricted outbound internet. In-cluster generic OIDC providers used in tests are reached via cluster networking under the same policy model.
- Feature 001 operator continues to own fetching. Per-user Subscriptions are data-plane state; the control plane keeps only shared Feed objects. Feed ensure/GC is driven by whether any data-plane subscriptions remain for that URL (adapting 001’s last-subscriber semantics).
- The opaque `Subscription.owner` string CR model from 001 is superseded for human users by data-plane subscriptions keyed by OIDC `sub`; cluster operators may still observe Feeds via kubectl.
- Out of scope for 002: web UI, GraphQL, password reset, admin user-management UI, per-article comments, full-text search productization, and IdP “batteries included” bundling of a specific IdP product.
