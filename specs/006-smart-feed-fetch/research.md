# Research: Smart Feed Fetching

**Feature**: `006-smart-feed-fetch` | **Date**: 2026-11-20

Decisions for [plan.md](./plan.md). The spec left no `[NEEDS CLARIFICATION]`
markers. These resolve how the existing Feed reconciler grows.

## 1. The next check is a pure function of Feed status

**Decision**: `internal/schedule` computes the next time and the schedule
phrase from the last completed check, the stored streaks and hints, the
Feed name, and the installation limits. The reconciler writes that result
onto the Feed. Before the time arrives it returns `RequeueAfter` and does
not open a connection. The same inputs always produce the same time, anchored
to `status.lastFetchTime`, not to "now".

**Rationale**: The spec requires that looking at a feed early does not fetch,
that a restart keeps the decision, and that the wait can be checked without
sleeping it out. A pure function makes the 15-minute, 60-minute, and 24-hour
cases ordinary tests. Recomputing on each reconcile also applies a limit
change from the last completed check, which the spec requires, and it does
not move the time when the inputs are unchanged.

**Alternatives considered**: Keep today's pattern of fetching on every
reconcile and only sleeping afterwards. Rejected because an extra reconcile
would contact the server early. A stored next time that is never recomputed.
Rejected because a floor or ceiling change would not take effect until the
following check. A wall-clock timer per feed. Rejected because constitution
V requires one reconciler and `RequeueAfter`.

## 2. Schedule state stays on the Feed status

**Decision**: Add the fields in [data-model.md](./data-model.md) to
`FeedStatus`. Do not add a table or a column. `spec.intervalSeconds` stays
in the schema, with its minimum of 60, and the reconciler does not read it.

**Rationale**: Constitution III puts schedule and conditions on the CR and
articles in Postgres. The new fields are a few integers, two timestamps, and
short strings. Existing Feed objects remain valid. Removing
`intervalSeconds` would be a breaking schema change for a value the spec
says must not affect the wait.

**Alternatives considered**: A Postgres `feed_schedule` table. Rejected
because the operator would then need the database to know when to fetch,
and `kubectl get feeds` would not show the reason. Deleting
`intervalSeconds`. Rejected for compatibility.

## 3. Publisher hints are read from the capped body

**Decision**: Item parsing stays on `mmcdole/gofeed`. A second pass with
`encoding/xml` reads only `ttl`, `updatePeriod`, `updateFrequency`,
`skipHours`/`hour`, and `skipDays`/`day`, including the syndication
namespace `http://purl.org/rss/1.0/modules/syndication/`. Invalid tokens are
ignored. The HTTP client returns the status code, `Retry-After`,
`Cache-Control`, and `Expires` instead of collapsing every non-2xx into one
error string.

**Rationale**: gofeed is already the item parser and does not reliably
surface skip lists and the syndication module. The body is already limited
to 5 MiB. Classifying 404, 410, 429, and 503 requires the status and
headers that the client currently throws away.

**Alternatives considered**: A second feed-parser library. Rejected because
the hint grammar is a handful of elements. Treating every non-2xx as the
same backoff. Rejected because the spec splits not-found, rate-limit, and
other failures.

## 4. Two remembered intervals, one base

**Decision**: Store `documentIntervalSeconds` (ttl or syndication, whichever
is longer) and `cacheIntervalSeconds` (valid `max-age` or future `Expires`).
A response that carries a new valid signal replaces that one field. A
response that omits it leaves the field as it was. The base gap is the
longer of the two, then clamped to the floor and the ceiling. Zero means
"no signal yet". `max-age=0`, `no-cache`, `no-store`, and a past `Expires`
are not signals.

**Rationale**: The spec says a missing hint keeps the last signal, and that
the longest valid signal wins. One stored number cannot tell a document hint
from a cache hint, so a 304 with no cache header would be unable to keep
the document rhythm.

**Alternatives considered**: Re-parse a saved copy of the document. Rejected
because article bodies must not move onto the CR, and the database is not
the schedule store.

## 5. Quiet means nothing stored changed

**Decision**: `UpsertItems` returns whether any item was inserted or whether
`title`, `link`, `published_at`, or `content_html` differed. Comparison uses
the sanitized HTML that will be stored, and published times truncated to the
second in UTC. A 304 does not call upsert and counts as quiet. A failure
does not change the quiet streak. A changed success sets the streak to 0.

**Rationale**: The current upsert writes every row and cannot tell a quiet
document from a new article. The spec's stretch (2× after three quiet
successes, 4× after six, then stop) depends on that distinction. No new
column is required.

**Alternatives considered**: Treating every HTTP 200 as "changed". Rejected
because a full unchanged document would never stretch. Hashing the raw body.
Rejected because a reordered feed or a fresh `lastBuildDate` would look like
news when no article changed.

## 6. Failures use the floor, with two extra counters' worth of memory

**Decision**: `consecutiveFails` stays. The wait after failure n is
`floor × 2^(n-1)`, capped at the ceiling. A new `consecutiveNotFound`
counts consecutive 404 and 410 only; any other outcome clears it. The third
consecutive not-found uses the ceiling and Ready reason `Unavailable`.
`Retry-After` is honored only on 429 and 503, as delta-seconds or an HTTP
date, capped at 7 days, and the wait is the longer of that and the failure
curve. A blocked target waits the ceiling and uses the failed-check phrase.
A success clears `consecutiveFails`, `consecutiveNotFound`, and any server
wait.

**Rationale**: Today's curve starts at one minute, which the spec retires.
Not-found has to be counted separately because a timeout between two 404s
breaks the unavailable run, while `consecutiveFails` still counts every
failure. The client must surface the status for this split.

**Alternatives considered**: Reuse `consecutiveFails` for unavailable.
Rejected because a single timeout would either reset the not-found run or
be indistinguishable from it. Keep the one-minute initial backoff for the
first retry. Rejected by the spec's 15-minute first failure wait.

## 7. Jitter is a stable fraction of the decided wait

**Decision**: After the un-jittered wait is chosen, add
`SHA-256(feed name)` mapped onto 0% through 10% of that wait. The fraction
is computed in integers so two calls match to the nanosecond. It is not
applied to an immediate first check. Different Feed names therefore land on
different instants for the same wait.

**Rationale**: The spec requires a stable spread of at most 10% so hourly
feeds that finish together do not share one instant, and a later reconcile
must not move that instant.

**Alternatives considered**: `math/rand` on each decision. Rejected because
a restart or an extra reconcile would move the next time. Spreading feeds
evenly across the hour. Rejected because the spec's spread is 10% of the
wait, not a full-period shuffle.

## 8. The pace gate is in the operator process and does not block a worker

**Decision**: Raise the Feed controller's `MaxConcurrentReconciles` to the
simultaneous-check limit (default 8). A process-wide semaphore of that size
and a per-host lock (one in flight, next start no earlier than the last
start plus the host gap) are tried without waiting. If the feed is due and
the gate refuses, the reconciler sets the schedule phrase to "Waiting for
this site's turn", leaves `nextCheckTime` at the already-decided instant,
and requeues until the next legal start. It does not raise the cap to drain
a backlog.

**Rationale**: The current host limiter spaces acquisitions by 10 seconds
but allows a second request to start while the first is still reading the
body, and it blocks the caller. With one reconcile worker, a blocked wait
also stalls every other site. Try-and-requeue keeps the spec's "one at a
time" rule and leaves other hosts free. Not rewriting `nextCheckTime` means
a restart still sees the feed as due instead of inheriting a queue estimate.
The chart's `operator.replicaCount` stays 1. The limits are per process;
this feature does not add lease RBAC.

**Alternatives considered**: Block inside `rate.Limiter.Wait`. Rejected
because in-flight requests would overlap and workers would sit idle.
Oldest-due-first across the process. Rejected because the spec accepts any
order and a dispatcher would be a second scheduler. Leader election so two
replicas share one gate. Rejected for this feature because the Role has no
lease permission and the chart already runs one replica.

## 9. Invalid limits keep the compiled defaults

**Decision**: Chart values `operator.fetch.floor`, `ceiling`, `default`,
`perHost`, and `maxConcurrent` map to environment variables read in
`cmd/main.go`. Defaults are 15m, 24h, 15m, 10s, and 8. A value outside the
spec's bounds, or a default outside the floor and ceiling, is logged and
replaced by `fetch.Defaults()`. The process does not hot-reload.

**Rationale**: There is no previous process to ask. The compiled defaults
are the last accepted limits. Crashing on a bad value would stop fetching
entirely, which is a worse miss than ignoring one bad setting.

**Alternatives considered**: Exit on invalid config so the old pod remains.
Rejected because a fresh install with a typo would crash-loop with no old
pod. A validating webhook. Rejected as extra machinery for five numbers.

## 10. Outcome counters replace the old result labels

**Decision**: `weir_feed_fetch_outcomes_total` uses `result` values
`changed`, `unchanged`, `failed`, and `retry_after`. A 429 always
increments `retry_after`. A 503 increments `retry_after` only when
Retry-After is usable; otherwise `failed`. Duration and
`weir_feed_errors_total` stay. Counters reset when the process starts.

**Rationale**: The spec's four totals are the operator-visible run counts.
The old `success` / `not_modified` / `parse_error` labels cannot express
"server asked to wait" without overloading `error`.

**Alternatives considered**: A second metric family next to the old one.
Rejected because two counters for one check would let a dashboard double-count.
