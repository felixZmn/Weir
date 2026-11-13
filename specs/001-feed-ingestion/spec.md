# Feature Specification: Feed Ingestion Engine

**Feature Branch**: `001-feed-ingestion`

**Created**: 2026-11-13

**Status**: Draft

**Input**: User description: "Feature 001 — Feed ingestion engine. The operator core of the RSS reader. At this stage the ONLY interface is kubectl against CRDs; there is no API, no auth, no UI. A minimal Helm chart sufficient to run the operator and the database must ship with this feature (full chart completeness comes later — zero-manual-steps install still applies). User stories cover Feed fetch/status, Subscription URL-hash convergence, finalizer GC, failure backoff, and conditional GET short-circuit. Acceptance covers RSS 2.0/Atom/JSON Feed, stable item identity, sanitization/limits/politeness, articles in database not CRD status, and controller contract tests. Out of scope: HTTP API, auth, per-user read state, web UI; Subscription.owner is a plain string."

## Clarifications

### Session 2026-11-13

- Q: How should feed URLs be normalized before computing the Feed identity hash so two Subscriptions count as the same feed? → A: Normalize scheme/host case, default ports, and trailing slashes; preserve query string
- Q: When an entry has some combination of guid/id, link, and title/date, which fields define stable item identity within a Feed? → A: Prefer guid/id; else link; else hash(title + published)
- Q: May the operator fetch feed URLs that resolve to private, loopback, or link-local addresses (SSRF posture)? → A: Block private/loopback/link-local/metadata ranges by default; optional allow-list override
- Q: What should happen to stored items that disappear from a later successful fetch of the same feed? → A: Retain items until the Feed itself is garbage-collected (no per-item prune in 001)
- Q: What should Feed status itemCount represent now that items are retained until Feed garbage-collection? → A: Total stored items for the Feed (cumulative retained rows)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Fetch a Feed on Schedule (Priority: P1)

As a cluster operator, I declare interest in a feed URL via a Subscription (which ensures a Feed exists). The operator fetches the feed on schedule, stores parsed items durably, and exposes health on the Feed so `kubectl get feeds` shows a Ready condition plus last-fetch and item-count status.

**Why this priority**: Without scheduled fetch, durable storage, and visible health, no later multi-user features have content to serve.

**Independent Test**: Install the minimal package into a cluster, apply one Subscription to a well-formed public feed URL, wait one reconcile cycle, and verify Ready=True, last-fetch and item-count populated, and items present in durable storage—not on the Feed status payload.

**Acceptance Scenarios**:

1. **Given** the operator and database are installed, **When** I apply a Subscription for a valid feed URL, **Then** exactly one Feed for that URL appears, Ready becomes True after a successful fetch, and status reports last fetch time and itemCount equal to stored items for that Feed.
2. **Given** a Ready Feed with a configured interval, **When** the interval elapses, **Then** the operator reconciles again and refreshes status without operator intervention.
3. **Given** a successful fetch that produced items, **When** I inspect Feed status and durable storage, **Then** article bodies and item lists are only in durable storage; Feed status holds summary fields and conditions only.

---

### User Story 2 - Converge Duplicate URLs to One Fetch (Priority: P1)

As a cluster operator, I apply two Subscriptions with the same feed URL but different owner strings. Exactly one Feed object exists for that URL, and fetching happens once—not once per Subscription.

**Why this priority**: Shared fetch cost is the core multi-tenant efficiency of the product; getting identity wrong early forces rework of storage and controllers.

**Independent Test**: Apply two Subscriptions with identical URLs and distinct owners; assert a single Feed and a single fetch cadence (one last-fetch timeline, not two independent schedules hammering the host).

**Acceptance Scenarios**:

1. **Given** no existing Feed for URL U, **When** I apply Subscription A (owner "alice") and Subscription B (owner "bob") both pointing at U, **Then** exactly one Feed exists whose identity is derived from U, and both Subscriptions reference that same Feed.
2. **Given** those two Subscriptions, **When** a fetch is due, **Then** the remote host is contacted once for that Feed—not once per Subscription.

---

### User Story 3 - Garbage-Collect Orphan Feeds (Priority: P2)

As a cluster operator, I delete the last Subscription that references a feed. A finalizer-driven cleanup removes the Feed and its stored items, and fetching stops.

**Why this priority**: Without lifecycle GC, abandoned feeds leak fetch load and durable storage indefinitely.

**Independent Test**: Create two Subscriptions for URL U, delete one (Feed remains, fetch continues), delete the last (Feed and items are removed; no further fetches for U).

**Acceptance Scenarios**:

1. **Given** two Subscriptions for URL U, **When** I delete one Subscription, **Then** the Feed for U remains and scheduled fetching continues.
2. **Given** one remaining Subscription for URL U, **When** I delete that Subscription, **Then** the Feed is removed after finalizer cleanup, stored items for that feed are deleted, and no further fetches target U.

---

### User Story 4 - Fail Softly on Bad or Unreachable Feeds (Priority: P2)

As a cluster operator, I point a feed at an unreachable host or malformed document. Ready becomes False with a meaningful message, an error count increments, and retries back off exponentially instead of hammering the host.

**Why this priority**: Real feeds fail constantly; unbounded retry is both incorrect and abusive to remote publishers.

**Independent Test**: Apply a Subscription to a non-routable URL or a URL serving invalid content; observe Ready=False, a clear condition message, increasing error count, and growing delay between attempts.

**Acceptance Scenarios**:

1. **Given** a Subscription to an unreachable URL, **When** reconciliation runs, **Then** Ready is False, the condition message explains the failure class, and errorCount increments.
2. **Given** repeated failures for the same Feed, **When** further reconciles occur, **Then** retry delay grows exponentially up to a documented cap (no tight retry loop).
3. **Given** a URL that returns a well-formed HTTP response with unparseable body, **When** the operator processes it, **Then** Ready is False with a parse/format-oriented message and the same backoff behavior applies.

---

### User Story 5 - Skip Unchanged Feeds via Conditional Fetch (Priority: P3)

As a cluster operator watching a healthy feed, repeated reconciles do not re-download unchanged content. Conditional requests (validators such as ETag / Last-Modified) that yield “not modified” short-circuit parsing and leave item storage unchanged.

**Why this priority**: Politeness and efficiency at scale depend on not reprocessing identical payloads; slightly lower priority than basic fetch/fail paths because correctness of first ingest comes first.

**Independent Test**: Serve a feed that returns validators on the first fetch and 304 on the second; confirm the second reconcile does not increase item count, does not treat 304 as failure, and completes without re-parsing a body.

**Acceptance Scenarios**:

1. **Given** a Feed previously fetched with change validators stored, **When** the next reconcile receives a not-modified response, **Then** Ready stays True (or remains healthy), item storage is unchanged, and the reconcile finishes without treating the response as an error.
2. **Given** a Feed whose content actually changed, **When** a full body is returned, **Then** items are upserted by stable identity and duplicates are not created.

---

### Edge Cases

- Feed URL redirects: follow a bounded number of redirects; fail clearly if the redirect limit is exceeded or the final URL is not fetchable.
- Empty but valid feed on first successful fetch (zero items ever stored): Ready True, itemCount zero, no error.
- Later successful parse returns fewer entries than previously stored: itemCount stays at the cumulative stored total (does not shrink); new identities still increase itemCount.
- Item identity collision across different logical items: identity is per-feed (guid/id → link → title+published, scoped to the Feed); items from different Feeds MUST NOT collide.
- URL spelling variants that normalize equally (e.g. `HTTPS://Example.com/feed/` vs `https://example.com/feed`) MUST map to the same Feed; variants that differ only in query string MUST map to different Feeds.
- Oversized response: fetch aborts at the size cap; Ready False with a size-limit message; backoff applies.
- Slow host: fetch aborts at the timeout; Ready False with a timeout message; backoff applies.
- Per-host politeness: concurrent or high-frequency fetches to the same host are rate-limited so one noisy Feed cannot starve politeness for that host.
- Malicious or unsafe HTML in item content: sanitized at ingest before durable storage.
- Feed URL resolves to a private, loopback, link-local, or cloud-metadata address: fetch is blocked unless the target matches an explicit allow-list override; Ready=False with a blocked-target message.
- Item present in an earlier fetch but missing from a later successful fetch: item remains in durable storage until Feed GC; no soft-delete or TTL prune in 001.
- Subscription owner is an opaque string in this feature; two owners may be any distinct strings (no user directory exists yet).
- Direct apply of a Feed without any Subscription: constitution requires Feeds with zero Subscriptions to be garbage-collected; durable scheduled fetch therefore requires at least one Subscription (see Assumptions).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Cluster operators MUST be able to manage feed interest solely via Kubernetes custom resources (Subscription and Feed); this feature MUST NOT require an HTTP API, authentication layer, or UI.
- **FR-002**: A Subscription MUST declare a feed URL and an owner string; owner is an opaque string with no user-directory semantics in this feature.
- **FR-003**: The system MUST ensure exactly one Feed exists per distinct feed URL, with Feed identity derived from a hash of the **normalized** URL, so duplicate Subscriptions converge on one Feed and one fetch schedule. Normalization MUST lowercase scheme and host, strip default ports (`:80` for http, `:443` for https), and remove a single trailing slash on the path; the query string MUST be preserved unchanged. Fragments MUST be ignored for identity.
- **FR-004**: The system MUST fetch each Feed on a configurable schedule using level-triggered reconciliation (no per-feed CronJob design; no fetch loops outside the operator).
- **FR-005**: Successful fetches MUST parse RSS 2.0, Atom, and JSON Feed documents; format support MUST be validated against a real-world corpus of example feeds.
- **FR-006**: Parsed items MUST be stored in the application database; article content and item payloads MUST NEVER be written into Feed or Subscription status (control-plane objects hold summary and conditions only).
- **FR-007**: Feed status MUST expose operator-visible health: a Ready condition, last fetch time, itemCount, and error count suitable for `kubectl get feeds` / watch workflows. itemCount MUST equal the total number of stored items for that Feed (cumulative retained rows), not merely the entry count in the latest parse.
- **FR-008**: Item identity MUST be stable within a Feed. Precedence MUST be: (1) guid/id when present, else (2) link when present, else (3) a deterministic hash of title + published timestamp. Refetching the same logical item MUST update or no-op rather than create duplicates. Entries with neither guid/id nor link MAY still be stored when title+published yields an identity.
- **FR-009**: Item HTML/content MUST be sanitized at ingest before durable storage.
- **FR-010**: Fetches MUST enforce response size caps, timeouts, and per-host politeness rate limiting.
- **FR-018**: Before connecting, the operator MUST resolve the feed host and reject targets in private, loopback, link-local, and cloud-metadata address ranges (SSRF protection). An optional allow-list override MAY permit specific hosts/CIDRs for lab or internal feeds; without an allow-list match, such fetches MUST fail with Ready=False and a clear blocked-target message.
- **FR-011**: On fetch or parse failure, Ready MUST be False with a meaningful human-readable message; errorCount MUST increment; retries MUST use exponential backoff with a documented upper bound.
- **FR-012**: When prior validators exist, fetches MUST use conditional request semantics; a not-modified response MUST short-circuit body parse and MUST NOT be treated as a hard failure.
- **FR-013**: Deleting the last Subscription for a Feed MUST finalize and remove the Feed and delete that Feed’s stored items; fetching for that URL MUST stop.
- **FR-019**: Items that are absent from a later successful parse MUST remain stored; this feature MUST NOT prune per-item for “disappeared from feed.” Item deletion for a feed occurs only when the Feed is garbage-collected (last Subscription removed).
- **FR-014**: Deleting a non-last Subscription MUST leave the Feed and its items intact and MUST NOT stop fetching.
- **FR-015**: A minimal install package MUST deploy the operator and the database into a Kubernetes cluster with no manual resource creation beyond installing that package (GitOps-friendly; full chart polish may follow in later features).
- **FR-016**: Operator reconcile behavior (schedule, backoff, Subscription→Feed convergence, finalizer GC) MUST be covered by automated tests against real Kubernetes API semantics; schedule/backoff timing MUST be testable without flaky wall-clock-only assertions where controllable clocks or deterministic requeue inspection can be used.
- **FR-017**: Feed parsing MUST be tested against a real-world RSS/Atom/JSON Feed corpus (not mocks alone).

### Key Entities

- **Subscription**: Declares that an owner string wants a feed URL. Drives Feed lifecycle; many Subscriptions may share one URL.
- **Feed**: Control-plane object for a unique feed URL (hash of the normalized URL). Holds schedule and conditions/summary status only—not article bodies.
- **Item (Article)**: A single entry from a feed, stored durably, uniquely identified within its Feed by stable identity (guid/id → link → title+published hash); includes sanitized content and metadata (title, link, published time, etc.).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An operator can go from package install to a Ready Feed for a valid public URL in under 10 minutes, using only standard cluster tooling to apply Subscription/Feed resources and observe status.
- **SC-002**: Applying N Subscriptions (N≥2) for the same URL results in exactly 1 Feed and a single fetch timeline for that URL (no multiplied fetch-per-subscription behavior under observation).
- **SC-003**: After the last Subscription for a URL is deleted, the Feed disappears and stored items for that feed are gone within one cleanup cycle; no further fetch attempts to that URL are observed.
- **SC-004**: Unreachable or malformed feeds show Ready=False with a non-empty explanatory message, and successive retry gaps increase (exponential backoff) rather than remaining at the minimum interval.
- **SC-005**: On an unchanged feed that supports conditional requests, a follow-up reconcile completes without adding duplicate items and without marking the Feed failed solely due to not-modified.
- **SC-006**: Corpus tests demonstrate successful parse coverage for RSS 2.0, Atom, and JSON Feed samples; duplicate-ingest tests show zero duplicate rows for the same item identity after repeated fetches.
- **SC-007**: Feed status payloads remain summary-sized (conditions and counts only); spot checks confirm article bodies are absent from custom-resource status.
- **SC-008**: Oversized or slow responses fail closed (error condition) rather than hanging the reconcile indefinitely or storing truncated hostile payloads unsanitized.
- **SC-009**: A Subscription whose URL resolves to a blocked private/loopback/metadata address does not successfully fetch; Ready stays False with a blocked-target explanation unless an allow-list override explicitly permits that target.

## Assumptions

- At least one Subscription is required for a Feed to remain; zero-Subscription Feeds are garbage-collected per project constitution. Story 1’s “apply a Feed” outcome is achieved by applying a Subscription that materializes/ensures the Feed (operators may still apply a Feed manifest whose name matches the URL-hash identity, but retention depends on Subscriptions).
- Default fetch interval is 15 minutes unless overridden on the Feed; exponential backoff starts at a short initial delay and caps at 1 hour unless overridden by documented configuration.
- Feed URL identity uses moderate normalization (scheme/host case, default ports, trailing slash); query strings remain significant; http and https are not collapsed into one identity.
- Per-item retention/TTL policies are deferred past 001; storage growth is accepted until Feed-level GC.
- “Minimal install package” means enough to run operator + database lifecycle in-cluster per constitution (database managed by the mandated cluster database operator, secrets via External Secrets Operator—not committed to git). Full chart feature-completeness (every production knob, examples, and polish) may land in later features, but install MUST still be zero manual kubectl apply beyond the package itself.
- Subscription.owner remains a plain string until a later feature introduces real user identity; no uniqueness beyond (owner, URL) is required for this feature’s acceptance.
- Out of scope for 001: any HTTP interface, authentication/OIDC, per-user read/unread state, and web UI.
- NetworkPolicy and process isolation between operator and a future API remain constitutionally required for the overall product; this feature ships the operator path that performs egress fetches.
- Redirect following is enabled with a small fixed maximum (assumed 5) unless product configuration says otherwise.
