# Quickstart: Smart Feed Fetching

**Feature**: `006-smart-feed-fetch` | **Date**: 2026-11-20

Validate the schedule without waiting out a real 15-minute or 24-hour gap.
The decision and the host gate take a clock. Tests pass the instants in.

## Prerequisites

- Go tests: `go test ./internal/schedule/ ./internal/fetch/ ./internal/parse/ ./internal/controller/ ./internal/store/`
- A cluster is only needed for the manual `kubectl` check below. The unit and
  envtest cases do not need one.
- Chart value `operator.replicaCount` stays 1.

## 1. Publisher rhythm, floor, and ceiling

Run the schedule tests. They feed a fixed `lastFetchTime` and read
`nextCheckTime` and `scheduleReason`.

| Fixture | Expect |
|---------|--------|
| ttl 60, articles changed, free site | next time is 60 to 66 minutes later, phrase `Following the publisher's schedule` |
| no hint, articles changed | 15 to 16.5 minutes, `On the default schedule` |
| ttl 5 | 15 to 16.5 minutes, still the publisher phrase |
| ttl of 7 days | 24 hours to 26.4 hours, publisher phrase |
| six quiet successes, then a seventh | 60 to 66 minutes both times, `Waiting longer because nothing new was published` |
| a changed article after that stretch | quiet streak 0, back to the 15-minute band |
| `spec.intervalSeconds` 300 or 7200 and no hint | still the 15-minute band |

Calling the decision twice with the same status returns the same
`nextCheckTime`. Two Feed names with the same wait do not share that instant.

## 2. Failures

| Fixture | Expect |
|---------|--------|
| first, second, third timeout | waits of 15–16.5m, 30–33m, 60–66m, phrase `Waiting after a failed check` |
| hour after the first timeout | at most three contacts, counted from the recorded times |
| success after those failures | failure streak 0, next wait is the base gap |
| 429 with Retry-After 2 hours | 2 hours to 2 hours 12 minutes, `Waiting because the server asked`, outcome `retry_after` |
| one or two 404s | failure curve, Ready reason `NotFound` |
| third consecutive 404 or 410 | 24 to 26.4 hours, phrase `Waiting because the feed address is unavailable`, Ready reason `Unavailable` |
| 304 | quiet success, no second insert, failure streak unchanged |

## 3. Host pace and a backlog

The gate test uses a fake clock and 100 due feeds on one host, each check
finishing in under a second.

- Only one check is in flight for that host.
- Consecutive starts are 10 to 20 seconds apart at the default gap.
- The 100th start is at least 15 minutes after the first.
- Eight feeds on eight other hosts never exceed 8 checks in flight.
- A feed whose `nextCheckTime` is in the future is not started when the gate
  is rebuilt, which is the restart case.

## 4. Hints and article changes

Parser fixtures cover a valid ttl, a daily syndication period, a ttl of 0,
skip hours that include the current UTC hour, and a skip list that leaves
less than one hour per week (ignored).

The store test, against ephemeral Postgres, upserts the same sanitized item
twice and expects "nothing new" the second time, then changes the title and
expects "changed".

## 5. Operator view

After the chart is installed and one feed has been followed, when the
controller has finished a check:

```bash
kubectl get feeds -o wide
kubectl get feed <name> -o jsonpath='{.status.nextCheckTime}{" "}{.status.scheduleReason}{"\n"}'
```

Expect a next time and one phrase from
[feed-status.md](./contracts/feed-status.md). Restart the operator pod.
The same next time and phrase are still there, and a feed that is not yet
due does not show a new `lastFetchTime` until that time.

The reader is unchanged: an empty feed still says articles appear after the
next update, and there is no control that fetches on demand.
