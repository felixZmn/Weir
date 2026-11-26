# Quickstart: Show Feed Icons

**Feature**: `007-show-feed-icons` | **Date**: 2026-11-26

Prove the picture is collected with the feed, stored once, and shown only
to a follower. The publisher is an httptest server. Nothing here waits for
a 15-minute schedule.

## Prerequisites

- `go test ./internal/icon/ ./internal/fetch/ ./internal/controller/ ./internal/store/ ./test/api/`
- `npm test` in `web/` for the reader fallback
- Apply migration `000005_create_feed_icons` before the store and API tests,
  the same way the earlier migrations are applied
- A cluster is only needed for the manual check at the end

Contracts: [collection.md](./contracts/collection.md),
[openapi-icon.yaml](./contracts/openapi-icon.yaml),
[ui.md](./contracts/ui.md). The row is
[data-model.md](./data-model.md).

## 1. Document order

Fixtures in `internal/icon`:

| Document | Expect |
|----------|--------|
| Atom `icon` and `logo` with different pictures | The icon wins |
| JSON Feed `favicon` and `icon` | The favicon wins |
| RSS channel `image` only | That image is the candidate |
| Feed picture plus a different website favicon | The feed picture wins and the website is not requested |
| No feed picture, website `link` with a 32-pixel icon and a 180-pixel icon | The 32-pixel icon |
| No feed picture and no website icon | `/favicon.ico` on the website origin |
| No website, favicon only on the feed host | The feed host's favicon |
| Relative icon URL | Resolved against the feed address |
| `data:` image inside the feed field | Accepted with no second request |
| Icon address that redirects to a loopback host that is not allow-listed | That candidate is skipped |
| SVG with a script, SVG over 1,000,000 bytes, PNG whose side is 1025 | Skipped |
| Plain PNG, GIF, JPEG, WebP, and ICO at or under the caps | Stored with the media type in the collection contract |

## 2. The article check still succeeds

Point a feed at a document whose icon URL returns 404, and at a document
whose icon URL does not answer before the 5-second budget.

- Articles from that document are stored.
- Ready and the schedule phrase match a normal success.
- `weir_feed_fetch_outcomes_total` does not gain a failure from the icon.
- The icon result counter is `absent` or `kept`, not a fetch error.
- A second check whose icon URL now returns a PNG stores it. A later
  not-modified feed response that serves a different PNG replaces the hash.
  If that icon URL then fails, the previous PNG remains.

## 3. One row, deleted with the feed

With ephemeral Postgres:

- Two subscriptions for one address share one `feed_icons` row.
- `GET /v1/feeds/{feedName}/icon` as a follower returns the bytes, the
  sniffed type, `nosniff`, `private, max-age=86400`, and a quoted ETag.
- The other account, which does not follow it, gets `404` `not found`.
- The follower gets `404` `not found` when the row has no bytes.
- `If-None-Match` of the current hash returns `304`.
- Subscription and article JSON include `iconHash` only when bytes exist.
- Deleting the feed removes the row. Following the address again does not
  see the old hash before the next successful check.

## 4. Reader

Vitest covers a feed with a hash and a feed without one.

- The hashed feed renders an image with empty alternative text in the
  library row, the card, and the open article.
- The image request carries the bearer token and uses this API's icon path.
- The unhashed feed, and a failed icon read, render the generic feed mark.
- All, Unread, Starred, and a folder do not render a feed picture.

## 5. Manual check

After `000005` is applied on a cluster, follow two feeds that publish
different icons and one feed that publishes none. Reload the reader after
the first successful check of each.

- The first two show different pictures in the library, on a card, and on
  the open article.
- The third still shows the generic mark and its name.
- The browser does not request those publishers while the library is painted.
