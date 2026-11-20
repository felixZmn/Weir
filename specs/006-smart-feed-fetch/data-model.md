# Data Model: Smart Feed Fetching

**Feature**: `006-smart-feed-fetch` | **Date**: 2026-11-20

Control plane = Feed status. Data plane = existing `items` rows. The pace
gate and the run totals are not stored.

## Feed status (additions)

One check plan per Feed. Existing identity, conditional-GET validators,
`itemCount`, `errorCount`, and the Ready condition stay.

| Field | Type | Rules |
|-------|------|-------|
| `spec.intervalSeconds` | int | Still accepted, minimum 60. Ignored by the reconciler |
| `status.lastFetchTime` | time | Last completed attempt. Anchor for the next time. Empty means never checked |
| `status.lastSuccessTime` | time | Last success, including not-modified and an unchanged document |
| `status.consecutiveFails` | int32 | Cleared on success. Incremented on every failed attempt |
| `status.consecutiveNotFound` | int32 | Consecutive 404 or 410 only. Any other outcome clears it. At 3 or more, health is unavailable and the failure candidate is the ceiling |
| `status.quietStreak` | int32 | Consecutive successes that stored nothing new. A failure leaves it unchanged. A changed success sets it to 0 |
| `status.documentIntervalSeconds` | int64 | Longest valid ttl or syndication period from a document. 0 means none. Replaced only when a later document carries a valid signal |
| `status.cacheIntervalSeconds` | int64 | Last valid cache lifetime (`max-age` or future `Expires`), from 1 minute through 30 days. 0 means none. A response with no valid cache lifetime leaves it unchanged |
| `status.serverWaitSeconds` | int64 | Retry-After honored on the last 429 or 503, capped at 7 days. 0 means none. Cleared on success and on a failure that is not a 429 or 503 |
| `status.skipHours` | int32 | Bit `h` set means UTC hour `h` (0–23) is skipped. 0 means none |
| `status.skipDays` | int32 | Bits 0–6 are Monday through Sunday. A set bit means that UTC weekday is skipped. Invalid names are dropped. Both skip fields are cleared when the allowed time would be under one hour per week |
| `status.nextCheckTime` | time | `lastFetchTime` plus the decided wait plus stable jitter. Empty only before the first attempt |
| `status.scheduleReason` | string | Exactly one phrase from [feed-status.md](./contracts/feed-status.md) |
| `status.conditions[Ready]` | condition | Good only after a successful check. Message is the health explanation, separate from `scheduleReason` |

`documentIntervalSeconds` and `cacheIntervalSeconds` are both kept so a
not-modified response can update the cache lifetime without erasing the
document rhythm. The base gap is the longer of the two, then clamped.

## Decision

Inputs: the status fields above, the installation limits, and the Feed name.
Output: `nextCheckTime` and `scheduleReason`.

1. No `lastFetchTime`: the feed is due now. Phrase "Waiting for the first check". No floor and no jitter. The host gate may still delay the start.
2. After a success, candidates are the content wait and any skip window.
   - Quiet streak below 3: content wait is the base gap.
   - Streak 3 or 4 or 5: twice the base, then clamped to the ceiling.
   - Streak 6 or more: four times the base, then clamped to the ceiling.
   - Content phrase is "Waiting longer because nothing new was published" when the streak is 3 or more, "Following the publisher's schedule" when a signal exists, otherwise "On the default schedule".
3. After a failure, candidates are the failure wait, a server wait, a known skip window, and the ceiling used for unavailable or blocked.
   - Failure wait is `floor × 2^(consecutiveFails-1)`, capped at the ceiling.
   - Third or later consecutive not-found replaces that curve with the ceiling. Phrase "Waiting because the feed address is unavailable".
   - A blocked target uses the ceiling and the phrase "Waiting after a failed check".
   - Other failures use "Waiting after a failed check".
   - The quiet streak is not a candidate.
4. The un-jittered instant is the latest candidate. If it is earlier than the floor after `lastFetchTime`, raise it to the floor, except for the first attempt. If it is later than the ceiling after `lastFetchTime`, lower it to the ceiling, except for a skip window, a server wait, or a blocked-target ceiling.
5. When several candidates share that instant, the phrase is the first match in: server asked, publisher skip window, address unavailable, failed check, nothing new, publisher schedule, default schedule.
6. Add the Feed-name jitter, from 0% through 10% of the un-jittered wait. Skip jitter on the first attempt.
7. "Waiting for this site's turn" is not part of this function. The reconciler uses it only while a due feed is refused by the gate, and it does not move `nextCheckTime`.

Skip windows and server waits may extend past the ceiling. Jitter may extend
any decided wait by at most another 10%, including past the ceiling.

## Article change

No schema change. For each parsed item, after sanitization, the row changed
when `item_key` is new or when `title`, `link`, `published_at` (UTC, to one
second), or `content_html` differs. A not-modified response is quiet and
does not read items.

## Site turn (memory)

Per operator process, not on the Feed and not in Postgres.

| Fact | Rule |
|------|------|
| Global slots | At most `maxConcurrent` fetches in flight (default 8) |
| Host | Host name of the feed address. `www` and the bare domain are different |
| Host slot | One in flight. The next start is at least `perHost` after the previous start (default 10s) |
| Refusal | Requeue until that start is legal. Do not rewrite `nextCheckTime` |

A restart clears the gate. Feeds whose `nextCheckTime` is still ahead are
not due. Feeds whose time has passed are due and take turns.

## Installation limits (process config)

Not a CR. Chart values, read once at start.

| Limit | Default | Accepted range |
|-------|---------|----------------|
| Floor | 15m | at least 1m |
| Ceiling | 24h | longer than the floor, at most 7d |
| Default gap | 15m | between floor and ceiling |
| Per-host gap | 10s | 1s through 1h |
| Simultaneous checks | 8 | 1 through 64 |

If any value is outside its range, or the default gap does not lie between
the floor and the ceiling, the whole set is invalid. The operator logs that
and uses the compiled defaults for every limit. It does not mix a bad value
with a kept one.

## Run totals (metrics)

Not stored. Reset when the process starts. One completed check increments
exactly one of `changed`, `unchanged`, `failed`, `retry_after`. See
[metrics.md](./contracts/metrics.md).

## State changes

| Event | Ready | Streaks | Next phrase, before the gate |
|-------|-------|---------|------------------------------|
| First attempt not yet started | not good | zeros | Waiting for the first check |
| Success, articles changed | True | fails 0, not-found 0, quiet 0 | publisher, or default |
| Success, nothing new (including 304) | True | fails 0, not-found 0, quiet + 1 | nothing new once quiet ≥ 3; otherwise publisher or default |
| Timeout, parse, size, connection, 401/403, 5xx without a usable wait, 408, 425 | False | fails + 1, not-found 0, quiet unchanged | Waiting after a failed check |
| 404 or 410, fewer than 3 in a row | False | fails + 1, not-found + 1 | Waiting after a failed check |
| 404 or 410, third or later in a row | False, unavailable | fails + 1, not-found + 1 | Waiting because the feed address is unavailable |
| 429, or 503 with a usable Retry-After | False | fails + 1, not-found 0 | Waiting because the server asked, when that wait is the longest |
| Blocked target | False | fails + 1, not-found 0 | Waiting after a failed check, wait = ceiling |
| Due, gate refuses | unchanged | unchanged | Waiting for this site's turn, time unchanged |
| Last subscriber removed | object deleted | — | fetching stops |
