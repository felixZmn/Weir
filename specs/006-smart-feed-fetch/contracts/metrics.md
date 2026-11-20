# Contract: Fetch outcome totals

**Feature**: `006-smart-feed-fetch`

The operator keeps the existing registry and metric names. A process restart
sets the counters back to zero. Each completed check increments exactly one
outcome.

## `weir_feed_fetch_outcomes_total`

Label: `result`.

| `result` | Check |
|----------|-------|
| `changed` | Success that stored a new article or updated a stored article |
| `unchanged` | Success that stored nothing new, including HTTP 304 |
| `failed` | Any failed attempt that is not counted below |
| `retry_after` | HTTP 429, or HTTP 503 that carried a usable Retry-After |

A 503 without a usable Retry-After is `failed`. A blocked address, a parse
failure, a timeout, and a not-found are `failed`.

The previous `result` values `success`, `not_modified`, `error`, and
`parse_error` are no longer incremented.

## Unchanged metrics

| Metric | Labels | Role |
|--------|--------|------|
| `weir_feed_fetch_duration_seconds` | `feed` | Duration of the attempt |
| `weir_feed_errors_total` | `reason` | Failure class, matching the Ready reason (`Timeout`, `SizeLimit`, `ParseFailed`, `NotFound`, `Unavailable`, `AccessRefused`, `ServerError`, `BlockedTarget`, `RedirectLimit`, `FetchFailed`) |

`Unavailable` increments `weir_feed_errors_total` on the third or later
consecutive not-found, in addition to the outcome `failed`. A 429 or a 503
with Retry-After does not increment `weir_feed_errors_total`.
