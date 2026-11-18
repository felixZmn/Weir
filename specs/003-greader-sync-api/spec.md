# Feature Specification: Google Reader Compatible Sync API

**Feature Branch**: `003-greader-sync-api`

**Created**: 2026-11-18

**Status**: Draft (backfilled 2026-11-18 to match deployed protocol behavior)

**Input**: User description: "Feature 003 — Google Reader (greader) compatible sync API. The product becomes usable from existing third-party clients (Reeder, NetNewsWire, Feedme, etc.) before we build any UI of our own. Implement the greader protocol surface needed by those clients: client authorization, subscription list, unread counts, item fetching, mark-read, mark-starred, and edit-subscription operations. User stories: add server to existing RSS client and see subscription list; read state round-trips; subscribe from client creates system subscription (and Feed if needed). Acceptance: round-trip tests with at least two real client implementations (or documented wire behavior) for auth, subscription list, unread counts, stream fetch, mark-read/starred, unsubscribe; read state via greader and native API converge. Design tension: greader user/password credentials vs no-password-storage — resolve via scoped revocable API tokens (OIDC first, then mint token; greader auth validates tokens). Spec must NOT invent a password store. Flag token lifecycle (expiry, revocation, per-device) for clarify. Out of scope: web UI, token management UI beyond an API endpoint."

## Clarifications

### Session 2026-11-18

- Q: Do sync credentials expire automatically? → A: No automatic expiry; valid until revoked
- Q: What happens on revoke? → A: Immediate revoke of the credential **and** any derived greader sessions
- Q: May a user hold multiple concurrent sync credentials? → A: Yes — multiple concurrent credentials; optional labels; revoking one leaves the others
- Q: What must the user enter in the greader ClientLogin username field? → A: Username must match the user’s OIDC email (when present); identity still requires a valid sync credential in the password field
- Q: After mint, can the sync credential secret be retrieved again? → A: Secret shown once at mint only; later list/get returns metadata never the secret
- Q: How long may a derived greader session stay valid while its parent sync credential is unrevoked? → A: Match original greader / Google ClientLogin behavior — Auth session TTL of 2 weeks (604800 seconds); ClientLogin MAY advertise `expires_in=604800`; clients re-ClientLogin on 401; parent sync credential still never auto-expires
- Q: Which two clients define the acceptance round-trip matrix? → A: NetNewsWire + Reeder (live clients and/or documented wire fixtures derived from them)
- Q: Must mutations use the original short-lived edit token (`/token` + `T=`)? → A: Yes — real edit tokens; issue via token endpoint; require valid `T` on mark/edit/subscribe mutations; reject missing/invalid
- Q: (analyze) Mark-read/star for an item the user cannot see? → A: Success no-op (no state change); must not reveal foreign existence via privileged errors
- Q: (analyze) How is ClientLogin email compared? → A: Case-insensitive `EqualFold` against stored OIDC email (v1); missing email fails ClientLogin

### Session 2026-11-18 (implementation backfill)

- Q: What ClientLogin success body MUST clients parse? → A: At least `SID=` and `Auth=` lines in FreshRSS-compatible `id/token` form. Product **omits** `LSID` and **omits** `expires_in` in the default text body (FR-005a still allows advertising TTL separately; session TTL remains 2 weeks regardless).
- Q: What stable feed stream identity do list/unread/origin responses use? → A: Canonical `feed/<numeric>` derived stably from the normalized feed URL. Clients MAY send `feed/<url>` on subscribe/stream/edit input; responses MUST use the numeric form consistently so articles bind to subscriptions.
- Q: How must articles attribute their feed? → A: Each item’s `origin.streamId` MUST be that feed’s canonical stream id (not the reading-list stream). Mis-attributing to reading-list creates ghost feeds in clients.
- Q: Does subscription edit support rename / folder move? → A: Yes — `ac=edit` with optional title `t` and label add/remove `a`/`r` (`user/-/label/Name`), in addition to subscribe/unsubscribe.
- Q: May subscriptions carry display title and site URL? → A: Yes — optional stored title and website; list/origin use them for `title` / `htmlUrl` with hostname / feed-URL fallbacks when unset.
- Q: Must per-feed stream pagination stay within that feed? → A: Yes — limiting and continuation for a feed stream MUST apply only to that feed’s items (not filter after a global page).
- Q: FreshRSS-style base path? → A: Same protocol handlers are also available under `/api/greader.php/…` for clients that expect that prefix.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Connect an Existing Client With a Token (Priority: P1)

As a user who already has an account via OIDC (feature 002), I mint a scoped, revocable sync credential through the product’s token API (not a password store). I enter my server address and that credential into an existing Google Reader–compatible RSS client. The client’s authorization exchange succeeds, and subsequent sync calls act as me.

**Why this priority**: Without a constitution-compatible way through greader’s username/password-shaped auth, no third-party client can attach to the product.

**Independent Test**: After OIDC-provisioned identity exists, mint a sync credential via the token API; complete the greader client login/auth handshake with that credential; call a protected greader operation and observe it is scoped to that user. Reject a wrong or revoked credential.

**Acceptance Scenarios**:

1. **Given** a provisioned user with an OIDC email and a valid sync credential they minted, **When** a greader-compatible client performs ClientLogin with that email as username and the sync credential as password, **Then** the client receives a usable auth token (`Auth=` / `SID=`) for subsequent greader calls as that user.
2. **Given** a missing, wrong, or revoked sync credential, **When** the same auth exchange is attempted (even with the correct email), **Then** authorization fails and no user data is exposed.
3. **Given** a valid sync credential but a username that does not match the user’s OIDC email, **When** ClientLogin is attempted, **Then** authorization fails.
4. **Given** only an OIDC access token and no sync credential, **When** a client attempts greader auth with a real account password or empty secret, **Then** auth fails—the system never accepts or stores account passwords.

---

### User Story 2 - See My Subscriptions in the Client (Priority: P1)

As a user, after connecting my client, my full subscription list (already maintained via the native multi-user API) appears in the client, including unread counts the client expects from the greader protocol.

**Why this priority**: First-run value of “add my server and it just works” depends on listing and counts matching the user’s existing workspace.

**Independent Test**: Seed subscriptions and unread articles via the native API; connect a client (or replay documented wire traffic); verify subscription list and unread counts match the user’s workspace.

**Acceptance Scenarios**:

1. **Given** a user with N subscriptions created through the native API, **When** the client requests the greader subscription list, **Then** all N subscriptions appear with **stable canonical feed stream ids** the client can use for later edits and for matching article origins.
2. **Given** unread articles across those subscriptions, **When** the client requests unread counts, **Then** counts match the same unread source of truth used by the native API for that user, keyed by the same canonical feed stream ids.
3. **Given** a user with zero subscriptions, **When** the client lists subscriptions and unread counts, **Then** responses succeed with empty/zero results (not an auth or server error).
4. **Given** a subscription with an optional display title and/or website, **When** the client lists subscriptions, **Then** those values appear as the feed title and html/site link (with documented fallbacks when unset).

---

### User Story 3 - Read and Star State Round-Trips (Priority: P1)

As a user, I mark an article read or starred in my phone client; that state is stored on my account and is visible from any other connected client and from the native API. Conversely, marks made through the native API appear in greader clients on the next sync.

**Why this priority**: Divergent read state between protocol surfaces would make multi-client use untrustworthy.

**Independent Test**: Mark read/star via greader; assert native API shows the same flags for that user. Mark via native API; assert greader stream/item state reflects it. A second user sharing the feed is unaffected.

**Acceptance Scenarios**:

1. **Given** an unread article for user A, **When** A marks it read (and optionally starred) through greader with a valid edit token, **Then** the native API reports the same read/star flags for A, and user B’s flags for the shared article are unchanged.
2. **Given** an article state changed only through the native API, **When** A’s greader client fetches streams/items, **Then** A sees the updated read/star state without a separate “greader-only” copy.
3. **Given** concurrent mark-read from greader and native API for the same user and article, **When** both complete, **Then** the final stored state is a single coherent per-user state (last write wins or equivalent deterministic merge)—never two conflicting stores.
4. **Given** a mark/edit/subscribe call without a valid edit token `T`, **When** the client sends the mutation, **Then** it is rejected and no state changes.

---

### User Story 4 - Fetch Article Streams (Priority: P1)

As a user, my client pulls reading-list / subscription streams (including continuation/pagination as the protocol and clients require) and shows article titles and content already ingested for my subscriptions.

**Why this priority**: Listing subscriptions without item bodies is not a usable reader experience.

**Independent Test**: With ingested articles for the user’s feeds, perform greader stream fetch (and at least one continuation page if more items exist); verify items belong only to the user’s subscriptions and match shared article content.

**Acceptance Scenarios**:

1. **Given** articles stored for feeds the user subscribes to, **When** the client fetches the reading list or a per-subscription stream, **Then** items appear with identifiers usable for mark-read/star and content consistent with the native article model, and each item’s origin identifies the correct subscription feed stream.
2. **Given** more items than one response page on the reading list or a single feed, **When** the client continues with the protocol’s continuation token, **Then** further items are returned without duplicates required by the client’s normal sync loop; per-feed pages do not silently drop that feed’s items behind other feeds’ newer items.
3. **Given** feeds the user does not subscribe to, **When** stream fetch runs, **Then** those items never appear in the user’s streams.

---

### User Story 5 - Subscribe and Unsubscribe From the Client (Priority: P2)

As a user, I add a feed URL in my existing client; the system creates my data-plane subscription and ensures the shared Feed control-plane object when needed. I can also unsubscribe from the client; last-subscriber Feed GC behavior from feature 002 still applies. I can rename a feed and place it in a folder/label from the client when the protocol supports it.

**Why this priority**: Completes client-driven lifecycle; secondary to auth, list, and read-state sync for first usable attach.

**Independent Test**: Edit-subscription add via greader for a new URL → native subscription exists and one Feed for that URL; unsubscribe via greader → subscription gone; if last subscriber, Feed is GC’d as in 002; edit renames / moves folder.

**Acceptance Scenarios**:

1. **Given** an authenticated greader session and a new feed URL, **When** the client performs edit-subscription subscribe (optionally with title and label), **Then** the user has a native subscription for that URL and a shared Feed exists (created if absent), idempotent with concurrent native subscribe.
2. **Given** the user subscribed only via greader, **When** they unsubscribe via greader, **Then** their subscription is removed; if no subscribers remain, shared Feed GC proceeds as in feature 002.
3. **Given** user A and user B both subscribed to U, **When** A unsubscribes via greader, **Then** B’s subscription and the Feed remain.
4. **Given** an existing subscription, **When** the client performs edit with a new title and/or label add/remove, **Then** subsequent subscription list reflects the title and folder membership.

---

### Edge Cases

- Sync credential presented after revocation: greader auth and subsequent calls fail closed; no partial writes.
- Replaying an old greader session/auth token after the underlying sync credential was revoked: rejected immediately (sessions die with the credential).
- Greader Auth session older than 2 weeks: rejected (401); client must ClientLogin again with email + sync credential; sync credential itself remains valid until revoked.
- User holds multiple labeled credentials; revoking the phone credential must not invalidate the tablet credential or its sessions.
- Duplicate subscribe to the same URL via greader: idempotent with the user’s existing subscription (same as native API); optional title/folder from the new call MAY update metadata.
- Invalid feed URL on edit-subscription: client-visible failure; no Feed created.
- Mark-read/star for an item id the user cannot see (not in their subscriptions / foreign user): success **no-op** (no `article_states` change for any user); must not reveal foreign existence via 403/privileged errors.
- Empty workspace: subscription list and streams succeed with empty results.
- Client sends protocol fields the server does not implement beyond the required surface: ignore or respond in a way that does not break NetNewsWire/Reeder flows (document unsupported optional ops as out of scope rather than inventing them).
- State-changing greader call missing or with invalid edit token `T`: rejected (not applied). Auth/session material MUST NOT substitute for `T`.
- Native API OIDC bearer auth and greader sync-credential auth MUST map to the same user subject and the same subscription/article-state rows.
- ClientLogin username that does not match the user’s stored OIDC email: auth fails (even with a valid sync credential).
- User provisioned without an email claim: greader ClientLogin cannot succeed until an email is available on the user record (OIDC re-login updating email is acceptable; inventing a local username is not).
- List/get of sync credentials after mint: never includes the plaintext secret; stolen list responses cannot replay ClientLogin.
- Path forms that collapse `https://` in feed stream paths MUST still resolve to the correct subscription when the URL is recoverable.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The product MUST expose a Google Reader–compatible sync protocol surface sufficient for NetNewsWire and Reeder to: authorize (ClientLogin), list subscriptions, obtain unread counts, fetch item streams, mark items read/unread, mark items starred/unstarred, and edit subscriptions (subscribe, unsubscribe, and edit title/folder membership). Edit-token gating for mutations is specified in FR-001a.
- **FR-001a**: The product MUST implement the original Reader edit-token flow: authenticated clients obtain a short-lived edit token from the protocol token endpoint; state-changing operations (mark-read/star, subscription edit, and other in-scope mutations) MUST require a valid `T` parameter. Missing or invalid `T` MUST be rejected. Edit tokens are distinct from Auth sessions and from sync credentials.
- **FR-001b**: Subscription list, unread counts, and item `origin` MUST use the same canonical feed stream id per subscription (`feed/<numeric>` stable for that feed URL). Input that uses `feed/<url>` MUST resolve to the same subscription. Item origins MUST NOT use the reading-list stream id as a stand-in for the feed.
- **FR-001c**: Stream contents and item-id listing for a specific feed stream MUST paginate within that feed (limit and continuation apply to that feed’s items only).
- **FR-001d**: The same greader handlers MUST be reachable at classic root paths and under the `/api/greader.php` prefix used by FreshRSS-oriented clients.
- **FR-002**: Greader authorization MUST NOT accept or store user account passwords. Credentials accepted in the protocol’s password-shaped field MUST be scoped, revocable sync tokens minted by the product after the user already has an OIDC-backed identity (feature 002). See FR-002a for ClientLogin field rules. The system MUST NOT introduce a password store or local password accounts. (Sync-credential hashes are API-token material, not account passwords—constitution IX.)
- **FR-002a**: For Google Reader–style ClientLogin, the username field MUST match the user’s stored OIDC email using case-insensitive comparison (`EqualFold` on the stored value for v1). The password field MUST be a valid sync credential for that same user. Mismatched username, missing email on the user, or invalid credential MUST fail auth. Email matching alone MUST never authenticate without a valid sync credential.
- **FR-002b**: Successful ClientLogin text responses MUST include `SID=` and `Auth=` in `id/token` form suitable for clients that parse those lines. The product’s default text body omits `LSID` and `expires_in` for FreshRSS/FeedMe compatibility; Auth session lifetime remains per FR-005a regardless.
- **FR-003**: The product MUST provide an API endpoint to mint (and manage: list metadata, revoke) sync credentials for the authenticated OIDC user. The plaintext secret MUST be returned only in the mint response and MUST NEVER be returned by list/get afterward (metadata only: id, optional label, created time, revoked state). Web UI and any token-management UI beyond that API are out of scope. Lost secrets require minting a new credential (and typically revoking the old one).
- **FR-004**: Sync credentials MUST NOT expire automatically; a credential remains valid until the owning user explicitly revokes it (or the account is otherwise deprovisioned by a future admin path out of scope here).
- **FR-005**: Users MUST be able to revoke a sync credential immediately via the token API. Revocation MUST invalidate that credential and all greader sessions derived from it at once (fail closed on next use).
- **FR-005a**: Greader Auth sessions issued by ClientLogin MUST expire after 2 weeks (604800 seconds), matching original Google ClientLogin / Reader Auth lifetime. ClientLogin responses MAY include `expires_in=604800` (product currently omits it per FR-002b). Expired sessions MUST fail closed (typically HTTP 401) so clients re-authenticate with the same sync credential. Revocation of the parent sync credential still invalidates sessions immediately, before TTL end.
- **FR-006**: A user MUST be allowed multiple concurrent sync credentials (e.g. phone and tablet). An optional human-readable label MAY be set at mint time. Revoking one credential MUST NOT revoke the others or their sessions.
- **FR-007**: All greader operations that read or mutate user data MUST act only on the authenticated user’s workspace (same isolation rules as feature 002: no cross-user leakage; foreign ids must not be confirmed via privileged errors).
- **FR-008**: Subscription list and edit-subscription results MUST use the same per-user subscription source of truth as the native multi-user API (feature 002), including Feed ensure on subscribe and last-subscriber Feed GC on unsubscribe. Optional subscription title and website fields are part of that source of truth when set via greader edit/subscribe.
- **FR-009**: Unread counts, stream contents, and read/star mutations MUST use the same per-user article-state source of truth as the native API so that changes through either surface converge with no divergent stores.
- **FR-010**: Stream fetch MUST return only articles from feeds the user currently subscribes to, with pagination/continuation behavior adequate for **NetNewsWire** and **Reeder** (live clients and/or their documented wire fixtures), including correct per-feed pagination (FR-001c) and origin attribution (FR-001b).
- **FR-011**: Automated acceptance MUST include round-trip coverage (live clients and/or documented wire fixtures) for **NetNewsWire** and **Reeder** covering: auth, subscription list, unread counts, stream fetch, mark-read, mark-starred, and unsubscribe. Other clients MAY work but are not required acceptance targets for this feature.
- **FR-012**: The greader surface remains subject to constitution constraints: Kubernetes-only deployment, no IdP-product-specific code, API without general internet egress, and shared Feed control plane with data-plane user state.

### Key Entities

- **User**: Existing OIDC-provisioned identity (feature 002); greader access is always attributable to this subject.
- **SyncCredential**: User-minted, scoped secret used only for greader-shaped client auth; not an account password; no automatic expiry; optional label; many per user; immediately revocable; plaintext secret visible only at mint time.
- **GreaderSession**: Auth material issued after successful ClientLogin-style exchange; TTL of 2 weeks (604800 seconds) matching original Google ClientLogin / Reader Auth behavior; invalidated immediately on expiry, on 401-driven re-auth replacement, or when its parent SyncCredential is revoked.
- **EditToken**: Short-lived token from the greader token endpoint; required as `T` on in-scope mutations; distinct from Auth session and sync credential.
- **Subscription / Article / ArticleState / Feed / Folder**: Same meanings as feature 002; greader is an alternate protocol façade over these entities. Subscription MAY store optional **title** and **website** for protocol display fields. Folders exposed insofar as required for NetNewsWire and Reeder list/edit flows (including greader label add/remove on edit).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user who already has OIDC identity and at least one subscription can connect a supported third-party client and see their full subscription list on first sync in under 5 minutes in a standard test environment (credential mint + client auth + list).
- **SC-002**: Round-trip acceptance for auth, subscription list, unread counts, stream fetch, mark-read, mark-starred, and unsubscribe passes for **NetNewsWire** and **Reeder** (live and/or documented wire fixtures derived from each) with 100% of those scenarios green in CI or recorded lab runs.
- **SC-003**: In paired tests, every read/star mutation performed via greader is visible via the native API for the same user within one subsequent read, and vice versa, in 100% of trials (no divergent state stores).
- **SC-004**: 100% of greader auth attempts with wrong or revoked sync credentials (and sessions after parent revoke) fail closed in automated tests; 0% succeed in accessing another user’s data. Multi-credential tests show revoke-one leaves sibling credentials working.
- **SC-005**: Subscribe via greader to a new URL yields exactly one shared Feed for that URL when tested concurrently with native subscribe; unsubscribe of the last subscriber removes the Feed per feature 002 GC expectations in automated checks.
- **SC-006**: Cross-user isolation holds for greader paths: user A’s marks and subscription edits never alter user B’s workspace in negative tests (100% pass).
- **SC-007**: In automated checks, articles returned for a user never attribute `origin` to the reading-list stream when a matching subscription exists; subscription list ids and unread-count feed ids match those origins.
- **SC-008**: Mutations without `T` are rejected in automated tests; Auth alone is insufficient.

## Assumptions

- Feature 002 (OIDC multi-user API, data-plane subscriptions, article state, Feed ensure/GC) is available; this feature adds a protocol façade and sync-credential minting, not a second user database.
- “Google Reader compatible” means the undocumented-but-widely-implemented greader HTTP protocol surface commonly used by third-party readers—not a Google-hosted service and not an IdP integration. Where original Google Reader and FreshRSS/Miniflux diverge (notably feed stream id shape), the product follows the FreshRSS-compatible numeric feed id in **responses** while accepting URL-form ids on **input**.
- The minimum viable protocol surface is what NetNewsWire and Reeder need for the listed operations, plus the backfilled behaviors required for correct article-to-feed binding and edit-token enforcement; optional endpoints (OPML import/export, mark-all-as-read, rename-tag/disable-tag as standalone APIs, preferences, search) remain out of scope until justified.
- Folder/tag semantics are in scope for subscription list/edit compatibility (including `ac=edit` label add/remove); full tag product redesign is out of scope.
- Acceptance client matrix remains NetNewsWire + Reeder; other third-party readers (e.g. FeedMe) are best-effort but MUST not force broken origin/stream semantics for the acceptance clients.
- Interactive OIDC login remains the only way to establish human identity; sync credentials are always bound to an existing `sub`. Hashed sync credentials are delegated API tokens (not local account passwords) and do not violate constitution IX when mint requires a prior OIDC session.
- ClientLogin email comparison for v1 is case-insensitive `EqualFold` against the email stored from the OIDC claim; Unicode NFC beyond that is not required in v1.
- SC-001 “under 5 minutes” is a lab/manual quickstart check, not a CI timer assertion.
- Out of scope: web UI, token management UI beyond the mint/manage API endpoint, building a first-party mobile/desktop reader UI, inventing a password reset or local account system, OPML import/export, mark-all-as-read, standalone rename-tag/disable-tag endpoints, preference APIs, and search.
