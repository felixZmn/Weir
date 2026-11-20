# Contract: Feed schedule status

**Feature**: `006-smart-feed-fetch`

The operator-visible schedule is the Feed status. `kubectl get feeds` shows
it without logs. Article bodies are not part of this contract.

## Printer columns

Keep Ready, Items, Errors, LastFetch, and Age. Add:

| Column | Path |
|--------|------|
| Next | `.status.nextCheckTime` |
| Schedule | `.status.scheduleReason` |

## `status.scheduleReason`

Exactly one of these phrases:

| Phrase | When it is the one shown |
|--------|--------------------------|
| `Waiting for the first check` | No attempt has completed, and the host gate is not holding the feed |
| `Following the publisher's schedule` | A valid publisher signal set the wait, including when the floor or ceiling clamped it |
| `On the default schedule` | No publisher signal, and the feed is not in a quiet stretch |
| `Waiting longer because nothing new was published` | The quiet stretch set the wait |
| `Waiting after a failed check` | The failure curve or a blocked target set the wait |
| `Waiting because the server asked` | A usable Retry-After on 429 or 503 set the wait |
| `Waiting because the feed address is unavailable` | The third or later consecutive 404 or 410 set the wait |
| `Waiting because the publisher asked not to be checked now` | A valid skip window set the wait |
| `Waiting for this site's turn` | The feed is due and the in-process gate is holding it. `nextCheckTime` stays the decided instant |

When two candidates produce the same instant, use the first matching phrase
in this order: server asked, skip window, address unavailable, failed check,
nothing new, publisher schedule, default schedule. The site-turn phrase
replaces the decided phrase only while the gate holds the feed.

## Ready condition

`Ready=True` only after a successful check (new or updated articles,
unchanged document, or not-modified). Before the first attempt completes,
Ready is not True.

The condition message is the health explanation. It is not the schedule
phrase. Use these messages, and a CamelCase reason beside each:

| Reason | Message contains |
|--------|------------------|
| `Fetched` | stored articles from this check |
| `Unchanged` | nothing new |
| `NotModified` | not modified |
| `Timeout` | timed out |
| `SizeLimit` | too large |
| `ParseFailed` | unreadable document |
| `NotFound` | not found |
| `Unavailable` | feed address is unavailable |
| `AccessRefused` | access refused |
| `ServerError` | server error |
| `BlockedTarget` | blocked address |
| `RedirectLimit` | too many redirects |
| `FetchFailed` | could not connect |

`Unavailable` is only for the third or later consecutive 404 or 410. Earlier
404 and 410 use `NotFound`.

## Ignored field

`spec.intervalSeconds` may be present. The reconciler does not read it.
Minimum remains 60 so an existing object still validates.

## Hint elements

Read from the fetched document, after the body-size cap:

| Signal | Element | Unit |
|--------|---------|------|
| Time to live | `ttl` | minutes, integer 1 through 43200 |
| Syndication | `updatePeriod` and `updateFrequency` in `http://purl.org/rss/1.0/modules/syndication/` | hourly, daily, weekly, monthly (30 days), yearly (365 days), divided by frequency (default 1) |
| Skip hours | `skipHours` / `hour` | UTC hour 0–23 |
| Skip days | `skipDays` / `day` | English weekday, any case |

A signal outside those bounds is ignored. Cache lifetime and Retry-After
come from the response headers, as described in [data-model.md](../data-model.md).
