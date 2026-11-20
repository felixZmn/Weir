# Feature Specification: Smart Feed Fetching

**Feature Branch**: `006-smart-feed-fetch`

**Created**: 2026-11-20

**Status**: Draft

**Input**: User description: "please improve the feed fetching. instead of the current mechanism, please implement a smart fetching strategy. respect advertised change frequency of the feed, recent failures and so on, so that there is a healthy balance between most recent news and not overwhelming the news server."

## Clarifications

### Session 2026-11-20

- Q: After fetching has been stopped long enough that many feeds are already due, how soon must each of those feeds be checked once fetching starts again? → A: Keep the normal pace only. Overdue feeds wait their turn, even when that wait is longer than their normal gap.

## User Scenarios & Testing *(mandatory)*

Feeds are checked on one shared schedule per feed address. The schedule replaces the fixed gap used today (15 minutes for a feed nobody has pinned, and a failure retry that starts at about one minute). The next check waits for the publisher's own update rhythm when the feed states one, slows down when recent checks found nothing new or the server is failing, and still picks up a feed that keeps publishing within a bounded time. Readers do not choose a schedule. Many readers of one address still cause one check.

### User Story 1 - Follow the publisher's rhythm (Priority: P1)

A reader follows a feed and sees new articles on a rhythm that matches how often that feed says it changes. A feed that names no rhythm stays on the default gap. A feed that goes quiet is checked a little less often, and a feed that publishes again returns to its normal gap. The first check of a feed that has never succeeded happens promptly, so a newly followed feed does not sit empty until a long timer ends.

**Why this priority**: Freshness for people reading the news, and restraint toward publishers who already say how often they update, is the change this feature exists to make.

**Independent Test**: Serve three feeds from a free site: one that advertises a 60-minute rhythm and keeps adding articles, one with no rhythm that keeps adding articles, and one with no rhythm whose document never changes. Confirm the gaps below, then add an article to the quiet feed and confirm the gap returns to the default.

**Acceptance Scenarios**:

1. **Given** a feed whose document advertises a 60-minute update rhythm and whose latest check stored new or updated articles, **When** the site is free, **Then** the next check starts between 60 and 66 minutes later and the schedule reason is "Following the publisher's schedule".
2. **Given** a feed with no usable publisher rhythm whose latest check stored new or updated articles, **When** the site is free, **Then** the next check starts between 15 and 16.5 minutes later and the schedule reason is "On the default schedule".
3. **Given** a feed that advertises a 5-minute rhythm, **When** the latest check stored new or updated articles, **Then** the next check waits the shortest steady gap (15 minutes, plus at most 10%) because a publisher hint cannot make checks more frequent than that floor.
4. **Given** a feed that advertises a 7-day rhythm, **When** the latest check stored new or updated articles, **Then** the next check waits the longest ordinary gap (24 hours, plus at most 10%).
5. **Given** a default feed with six consecutive successful checks that stored nothing new, **When** the site is free, **Then** the next check starts between 60 and 66 minutes later and the schedule reason is "Waiting longer because nothing new was published". A seventh quiet check stays inside that same range.
6. **Given** a feed whose gap has stretched because nothing new was published, **When** a check stores a new or updated article, **Then** the quiet streak is cleared and the following gap is the feed's base gap again (15 to 16.5 minutes when the feed has no publisher rhythm).
7. **Given** a feed address that has never been checked and whose site is free, **When** it is followed for the first time, **Then** the first check starts within 60 seconds.
8. **Given** a completed check that falls in an hour the publisher listed as a skip hour, with at least 30 minutes left in that hour, and the feed would otherwise wait 15 minutes, **When** the next check is chosen, **Then** it waits until that hour has ended and the schedule reason is "Waiting because the publisher asked not to be checked now".
9. **Given** two people follow the same feed address, **When** a check is due, **Then** the news server is contacted once for that address.
10. **Given** a feed that has a stored fixed gap of 5 minutes or of 2 hours, and no publisher rhythm, **When** a check stores new or updated articles and the site is free, **Then** the next check still starts between 15 and 16.5 minutes later.

---

### User Story 2 - Back off when checks are failing (Priority: P1)

A news server that times out, errors, or asks the reader to slow down is contacted less and less often until a check succeeds. An address that is repeatedly missing is treated as unavailable and left alone for the longest ordinary gap. A single failure does not mark the feed gone, and a later success restores the normal rhythm.

**Why this priority**: The retired retry starts again after about a minute, which hammers a server that is already failing. Recent failures have to lengthen the wait for the balance in this feature to hold.

**Independent Test**: Point a feed with no publisher rhythm at a server that fails on request, then at a server that returns "wait 2 hours", then at a missing address. Measure the gap after each failure and after the first success. No other feed is using that site.

**Acceptance Scenarios**:

1. **Given** a feed whose check just failed because the server timed out, errored, or returned a document that could not be read, **When** that was the first, second, and third consecutive failure, **Then** the next checks wait 15 to 16.5 minutes, then 30 to 33 minutes, then 60 to 66 minutes, and the schedule reason is "Waiting after a failed check".
2. **Given** those growing waits, **When** one hour is measured from the first failure, **Then** the server has been contacted at most 3 times in that hour, including the failing check that started the hour.
3. **Given** a run of failures, **When** a later check succeeds and stores articles, **Then** the failure streak is cleared and the following gap is the feed's base gap again.
4. **Given** a server responds with a request to wait 2 hours, **When** the next check is chosen, **Then** it starts between 2 hours and 2 hours 12 minutes later and the schedule reason is "Waiting because the server asked".
5. **Given** a feed address returns "not found" once or twice, **When** the next check is chosen, **Then** the wait follows the same growth as other failures and the feed is not yet described as unavailable.
6. **Given** a feed address returns "not found" on three consecutive checks, **When** the next check is chosen, **Then** the wait is 24 to 26.4 hours and the schedule reason is "Waiting because the feed address is unavailable". Further consecutive "not found" results keep that same wait.
7. **Given** an unchanged response from a server that supports conditional checks, **When** the check finishes, **Then** it counts as a successful quiet check, articles are not duplicated, and it does not increase the failure streak.

---

### User Story 3 - Leave each news site room (Priority: P2)

A site that hosts many followed feeds receives one check at a time, with a gap between them. A restart, a pause, or any other moment when many feeds are due together does not open a burst of connections and does not raise the pace to clear the line. A feed may wait longer than its normal gap. Feeds that are not yet due stay untouched across a restart.

**Why this priority**: Per-feed timing still overwhelms a site if every feed on that site becomes due together. Spacing is what keeps the strategy polite at library scale.

**Independent Test**: Make 20 feeds on one host due at the same moment, and 8 feeds on eight other hosts due at the same moment. Observe start times and how many checks run at once. Restart after recording a future next-check time and confirm that feed is not contacted early.

**Acceptance Scenarios**:

1. **Given** 20 feeds on one host are all due and each check completes in under a second, **When** they are fetched, **Then** only one of those checks is in flight at a time and consecutive starts on that host are between 10 and 20 seconds apart.
2. **Given** feeds on different hosts are due together, **When** checks run, **Then** at most 8 checks are in flight at once in the whole installation.
3. **Given** a feed whose next check is still in the future, **When** the fetcher restarts, **Then** that feed is not contacted until that recorded time, and its failure streak, quiet streak, and last publisher rhythm are unchanged.
4. **Given** a feed that was successfully checked one minute before these rules first apply and that has no stored publisher rhythm and no failure streak, **When** the new schedule is first computed, **Then** the next check falls 14 to 15.5 minutes after that computation, not immediately.
5. **Given** fetching was stopped until 100 feeds on one host are already due, and each check completes in under a second, **When** fetching starts again, **Then** those feeds still start one at a time with 10 to 20 seconds between starts, and the last starts at least 15 minutes after the first.

---

### User Story 4 - See why the next check waits (Priority: P2)

An operator can look at any feed and read when it will be checked next and why, together with whether the last check was healthy. Across the installation they can see how checks are ending: new articles, nothing new, failure, or a server that asked to wait. A reader never has to manage this schedule.

**Why this priority**: A smarter wait is only operable if a person running the installation can tell a slow feed from a broken one without reading internal logs. It is second to the rhythm itself because the rhythm already protects readers and publishers before the explanation is shown.

**Independent Test**: Run one changing feed, one quiet feed, and one failing feed. Read each feed's next check time, schedule reason, and health. Confirm the installation totals move. Open the reader and confirm there is still no control that fetches a feed on demand.

**Acceptance Scenarios**:

1. **Given** a feed that has completed at least one check, **When** an operator inspects that feed, **Then** they can see the last check time, the last successful check time, the next check time, exactly one schedule reason from the list in FR-014, the consecutive failure count, and whether the feed is healthy, without reading logs.
2. **Given** a check finishes, **When** an operator views the current run's totals, **Then** exactly one of these totals has increased by one: new or updated articles, nothing new, failed, or server asked to wait.
3. **Given** a reader is looking at a feed that has no saved articles yet, **When** they read the empty list, **Then** it still explains that articles appear after the next update, and the reader offers no control that fetches a feed immediately.
4. **Given** the fetcher restarts, **When** an operator inspects a feed that already had a next check time, **Then** that time and its reason are still there. Run-wide totals may start again at zero.

---

### Edge Cases

- A publisher time-to-live of 0, a negative value, a value above 30 days, or a non-numeric value is ignored. The same is true for a syndication frequency of 0, a negative frequency, or an update period outside hourly, daily, weekly, monthly, and yearly.
- When several publisher signals are valid, the longest one sets the base gap, and that base is then clamped between the floor and the ceiling. A 60-minute time-to-live together with a daily syndication rhythm produces a one-day signal, which the ceiling clamps to 24 hours.
- A syndication rhythm is the period divided by the frequency. Hourly with frequency 2 means 30 minutes. A missing frequency means 1. Monthly means 30 days and yearly means 365 days.
- HTTP cache lifetime (`max-age`, or `Expires` still in the future) is a publisher signal only when it falls between 1 minute and 30 days. `max-age` of 0, `no-cache`, `no-store`, and an `Expires` time already in the past do not pull the next check earlier than the floor.
- A later check that does not repeat the publisher signal keeps the last valid signal. A check that fails before a document is read also keeps the last valid signal. A not-modified response that carries a new cache lifetime updates the signal.
- Skip hours are UTC hours 0 through 23. Skip days are English weekday names, matched without case sensitivity. Unknown tokens are ignored. If the remaining allowed time is under one hour per week, the skip lists are ignored entirely. A valid skip list may push the next check past the 24-hour ceiling, as when weekends are skipped.
- The first attempt on a feed that has never been checked does not wait for the floor, the ceiling, a publisher rhythm, or jitter. It still waits for site turn-taking. Skip hours and server wait instructions cannot apply yet, because they are learned from a response. If that first attempt fails, the follow-up uses the failure rules; it is not immediate again.
- Jitter adds a stable extra delay of at most 10% after the wait is chosen. It never makes the wait shorter. The same inputs produce the same next instant. Two different feeds that earn the same wait do not share that instant. Jitter may extend a wait up to 10% past the ceiling. It is not added to an immediate first check.
- Re-deciding before the next check, with the same inputs, does not move the next check earlier and does not contact the server.
- A quiet streak counts consecutive successes that stored no new or updated article, including not-modified responses and a full document of the same articles. A failure does not increase or clear the quiet streak, and the quiet stretch is not a candidate for the wait that follows a failure. The next success uses the preserved streak. A success that stores a new article, or updates the title, link, published time, or body of a stored article, clears the streak. The quiet multiplier is 2 after three such successes and 4 after six or more, and the stretched gap is still clamped to the ceiling.
- After a success, the wait candidates are the content wait and any remaining skip window. After a failure, the wait candidates are the failure wait, a server wait instruction, a remaining skip window already known, and the ceiling wait used for an unavailable or blocked target. A success clears the failure streak and any server wait instruction. When a skip window is longer than a failure wait, the skip reason is shown and health still records the failure.
- Failure waits, measured from the failed check, are the floor doubled for each extra consecutive failure: 15 minutes, 30 minutes, 60 minutes, and so on, clamped to the ceiling. Parse failures, timeouts, size-limit stops, connection failures, too many redirects, access refusals (401 and 403), server errors (500, 502, 504), and 408 and 425 use this curve. 429 and 503 use this curve as well, and also honor a usable "please wait" instruction when that is longer.
- A "please wait" value is accepted as a number of seconds or as a timestamp, and only on a 429 or a 503. The same header on any other response is ignored. An unreadable value is ignored. A value above 7 days is treated as 7 days. A wait instruction may extend past the 24-hour ceiling up to that 7-day bound. 404 and 410 count toward "unavailable" only when they are consecutive; any other outcome breaks that run. The third consecutive 404 or 410 uses the ceiling rather than the shorter doubled wait.
- A blocked private, loopback, link-local, or metadata target is a failed check. Its next wait is the ceiling, its schedule reason is "Waiting after a failed check", and it stays unhealthy for as long as the target stays blocked. It does not use the unavailable reason, and it does not use the one-minute retry this feature retires.
- A feed that is already due and is held for its site's turn keeps the decided next-check time. The displayed reason is "Waiting for this site's turn" until the check starts. The feed is still checked. It is not skipped. The extra wait is not clamped to the ceiling, and a restart still treats the feed as due.
- A stop in fetching, including a restart or a pause, leaves already-due feeds due. They are worked through at the normal pace: one at a time per site, at least the per-site gap, and at most the simultaneous-check limit. A feed may wait longer than its normal gap. Nothing raises the pace so that the line finishes within that gap or within any other fixed catch-up time.
- Host identity for turn-taking is the host name of the feed address. `www` and a bare domain are different sites. Two readers, and two spellings that already mean the same feed address, still share one feed and one schedule.
- An empty but valid document is a successful check. With nothing new to store, it counts as quiet. Health stays good.
- Changing installation limits recomputes the next check from the last completed check. A feed whose recomputed time is still in the future is not contacted early. A feed whose recomputed time is already past is due, subject to site turn-taking.
- A fixed per-feed gap stored before this feature, or written onto a feed afterward, does not change the schedule.
- The last reader to unfollow an address stops checks for that address. Unfollowing by one reader while another remains does not change the shared schedule and does not add a check.
- Edit, import, and export of the library do not fetch feeds.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Each followed feed address MUST have a single next-check time once an attempt has completed. The server MUST be contacted only when that time has arrived. Looking at a feed before that time MUST NOT contact the server. A feed that has never been checked has no next-check time yet and MUST be due for its first attempt.
- **FR-002**: The first attempt on a feed that has never been checked MUST be due immediately and MUST start within 60 seconds when its site has a free turn and the installation is under the simultaneous-check limit. After that attempt completes, including when it fails, the recorded next-check time MUST govern every later attempt.
- **FR-003**: After a successful check, the base gap MUST be the longest valid publisher signal, clamped to the floor and the ceiling. With no valid publisher signal, the base gap MUST be the default gap. The default gap is 15 minutes, the floor is 15 minutes, and the ceiling is 24 hours, unless an installation has changed those limits inside the bounds in FR-016.
- **FR-004**: A publisher signal MUST be taken from a valid RSS time-to-live in minutes, a valid syndication update period and frequency, and a valid HTTP cache lifetime on a successful response, including a not-modified response that carries one. Signals outside the validity rules in Edge Cases MUST be ignored. The last valid signal MUST be kept when a later response does not replace it.
- **FR-005**: After a successful check, a quiet streak below 3 MUST leave the content wait equal to the base gap. Three consecutive quiet successes MUST double that wait. Six or more MUST use four times the base gap. The stretched wait MUST be clamped to the ceiling. A success that stores a new or updated article MUST clear the streak.
- **FR-006**: A failed check MUST set a failure wait from the curve in Edge Cases, capped at the ceiling, except where a server wait instruction, an unavailable address, or a blocked target sets a longer allowed wait. The quiet stretch MUST NOT be a candidate on that failure. A success MUST clear the consecutive failure count and any server wait instruction.
- **FR-007**: The third consecutive "not found" (404 or 410) MUST set a candidate wait of the ceiling, and health MUST describe the feed address as unavailable. Earlier misses in that run MUST use the ordinary failure curve and MUST NOT be described as unavailable. The schedule reason follows FR-014 when another candidate is longer.
- **FR-008**: A usable server wait instruction on a 429 or 503 MUST be honored up to 7 days, even when that is longer than the ceiling. The next check MUST wait at least the longer of that instruction and the ordinary failure wait.
- **FR-009**: A valid publisher skip window MUST delay the next check until the window has passed, even when that is later than the ceiling. An invalid or near-total skip list MUST be ignored as defined in Edge Cases.
- **FR-010**: The un-jittered wait MUST be the longest candidate for that outcome, using the success candidates or the failure candidates from Edge Cases. That result MUST then be raised to the floor when it is shorter, except for an immediate first attempt. It MUST be lowered to the ceiling except for a skip window, a server wait instruction, or a blocked-target wait, under the bounds already stated for each of those. A stable jitter of at most 10% MUST then be added. The recorded next time MUST NOT move earlier on a later decision that sees the same inputs. A site-turn hold MUST NOT rewrite that recorded time.
- **FR-011**: Checks to one host name MUST run one at a time, with at least the configured per-site gap between starts. That host name is the host of the feed address. `www` and the bare domain are different hosts. That gap is 10 seconds unless an installation has changed it inside the bounds in FR-016. The whole installation MUST run at most 8 checks at once unless that limit has been changed inside those bounds. A due feed held by this rule MUST show the site-turn reason, MUST keep its decided next-check time, and MUST still be checked in turn. When many feeds are already due, including after fetching was stopped, those same limits are the only pace. A feed MAY wait longer than its normal gap. There MUST be no separate deadline that starts a check sooner by raising the pace.
- **FR-012**: Every subscriber to one feed address MUST share one schedule. Removing one subscriber while another remains MUST leave that schedule unchanged. Removing the last subscriber MUST stop checks for that address.
- **FR-013**: A restart MUST keep each feed's next check time, schedule reason, consecutive failures, quiet streak, last publisher signal, and skip window. A feed that is not yet due MUST NOT be contacted because of the restart. Run-wide totals MAY reset when the fetcher starts.
- **FR-014**: An operator MUST be able to see, without logs, the next check time, consecutive failures, health, and exactly one schedule reason. After a check has completed, the last check time MUST be visible, and the last success time MUST be visible once a check has succeeded. The schedule reason MUST be exactly one of: "Waiting for the first check", "Following the publisher's schedule", "On the default schedule", "Waiting longer because nothing new was published", "Waiting after a failed check", "Waiting because the server asked", "Waiting because the feed address is unavailable", "Waiting because the publisher asked not to be checked now", "Waiting for this site's turn". When several inputs call for the same delay, the reason MUST be the earliest match in this list: server asked, publisher skip window, address unavailable, failed check, site turn, nothing new, publisher schedule, default schedule. A valid publisher signal that the floor or ceiling clamps MUST still use "Following the publisher's schedule". Before any attempt has completed, health MUST NOT be shown as good, and the reason MUST be "Waiting for the first check" unless site turn is what is holding the check. A blocked target MUST use "Waiting after a failed check".
- **FR-015**: During a fetcher run, an operator MUST be able to see separate totals for checks that stored new or updated articles, checks that found nothing new, checks that failed, and checks where the server asked to wait. Each completed check MUST increase exactly one total. A 429 MUST count as server asked to wait. A 503 MUST count as server asked to wait when it carries a usable wait instruction, and as failed otherwise. Every other failed attempt MUST count as failed.
- **FR-016**: An installation MAY change the floor, ceiling, default gap, per-site start gap, and simultaneous-check limit. The floor MUST be at least 1 minute. The ceiling MUST be longer than the floor and at most 7 days. The default gap MUST lie between the floor and the ceiling. The per-site gap MUST be from 1 second to 1 hour. Simultaneous checks MUST be from 1 to 64. Values outside those bounds MUST be rejected and the last accepted limits kept. There MUST be no per-feed and no per-reader schedule control. A previously stored fixed per-feed interval MUST NOT affect the wait.
- **FR-017**: The first time these rules apply to a feed that already has a last check time, the next check MUST be that time plus the wait computed from the failure count already recorded and from a default base gap (no publisher signal is known yet). A feed with no last check time MUST be due immediately.
- **FR-018**: The reader MUST keep today's empty-feed explanation and MUST NOT gain a control that fetches a feed on demand. Edit, import, and export MUST NOT fetch feeds.
- **FR-019**: Not-modified responses MUST stay successful quiet checks and MUST NOT create duplicate articles. Size limits, timeouts, content sanitization, and refusal of private, loopback, link-local, and metadata targets MUST stay in force. A blocked target MUST wait the ceiling before another attempt.
- **FR-020**: The decided next check time and reason MUST be recorded when the check completes, so the wait can be verified without waiting out the full delay.

### Key Entities

- **Feed check plan**: The schedule for one feed address, shared by every subscriber. It records the last check time, last success time, next check time, schedule reason, health, consecutive failures, consecutive quiet checks, the last valid publisher signal, and any skip window learned from the document.
- **Site turn**: The host name's place in line: whether a check is already running and when the last check started, so feeds on that site do not run together.
- **Installation fetch limits**: The floor, ceiling, default gap, per-site gap, and simultaneous-check limit for the whole installation.
- **Check outcome totals**: Counts for the current fetcher run of new-or-updated, nothing-new, failed, and server-asked-to-wait.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a free site, a feed with no publisher rhythm that is still publishing is checked again between 15 and 16.5 minutes after the previous check.
- **SC-002**: On a free site, a feed that advertises 60 minutes and is still publishing is checked again between 60 and 66 minutes after the previous check, and a feed that advertises 5 minutes is still held to the 15-minute floor.
- **SC-003**: After six consecutive quiet successes, a default feed waits 60 to 66 minutes, and further quiet successes stay in that range instead of growing toward 24 hours.
- **SC-004**: In the hour after a first timeout, that feed's server is contacted at most 3 times. After a later success, the following gap returns to the feed's base range.
- **SC-005**: A server that asks for a 2-hour wait is not contacted again before 2 hours have passed, and is contacted again by 2 hours 12 minutes when nothing else lengthens the wait.
- **SC-006**: After the third consecutive "not found", the next check is 24 to 26.4 hours later and the operator-visible reason says the address is unavailable.
- **SC-007**: Twenty due feeds on one host, each completing in under a second, start one at a time with 10 to 20 seconds between starts. The installation never has more than 8 checks in flight.
- **SC-011**: When fetching resumes with 100 feeds on one host already due, and each check finishes in under a second, those feeds still start one at a time with 10 to 20 seconds between starts, and the last starts at least 15 minutes after the first.
- **SC-008**: Two people following one address produce one contact per due check. An address followed for the first time is first contacted within 60 seconds when its site is free.
- **SC-009**: For any feed that has completed a check, an operator can read the next check time and one schedule reason from FR-014 without logs. Those values are still present after a restart, and a feed that is not yet due is not contacted early.
- **SC-010**: When the site is free and the installation is under the simultaneous-check limit, a reader of a healthy changing default feed sees a new article within 17 minutes of that article appearing in the feed document. A backlog of other due feeds may delay that check past 17 minutes. A reader has no on-demand fetch control.

## Assumptions

- The retired behavior is a fixed gap, normally 15 minutes, with failure retries that start at about one minute and cap at about one hour. This feature replaces that decision. Conditional requests, article storage, sanitization, size limits, timeouts, private-network refusal, and one shared feed per address stay as they already are.
- Fifteen minutes is fresh enough for the shortest steady pace, matching the product's historical default, and it is the politeness floor. Quiet feeds stretch to at most four times their base gap so an unannounced article is still seen within about an hour on a default feed. Longer gaps come from the publisher's own rhythm, a skip window, a server wait instruction, a blocked target, or repeated failures.
- Publisher rhythms use the common feed conventions: RSS time-to-live in minutes, the syndication update period and frequency, skip hours in UTC, skip days by English weekday name, and HTTP cache lifetime and wait instructions. Atom and JSON Feed documents often carry none of the document hints; cache lifetime, wait instructions, quiet streaks, and failures still apply. JSON Feed has no time-to-live convention of its own.
- A server wait instruction and skip window are allowed to exceed the 24-hour ceiling because the publisher or server asked for that pause. A blocked target uses the ceiling so a refused address is not retried quickly.
- Installation limits are the only tuning. Readers do not get a per-feed refresh or a per-feed schedule, consistent with the existing reader. Operators do not get a separate fixed interval per feed.
- After fetching has been stopped, overdue feeds keep the normal pace. There is no catch-up deadline, so a long backlog can outlast a feed's normal gap.
- On-demand refresh, push subscription from publishers (including WebSub), and any change to how articles are parsed, identified, retained, or deleted are out of scope.
- Health for a feed is good when the last completed check succeeded, and bad when it failed. The schedule reason explains the wait; it is separate from the health explanation (timeout, too large, unreadable document, not found, unavailable, access refused, server error, blocked address, too many redirects, or could not connect).
- The 14 to 15.5 minutes in Story 3 are the remainder of a 15-minute default gap after one minute already elapsed, with at most 10% jitter measured on that full 15-minute wait, and they assume the failure streak is zero.
