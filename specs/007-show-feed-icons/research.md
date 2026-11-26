# Research: Show Feed Icons

**Feature**: `007-show-feed-icons` | **Date**: 2026-11-26

Decisions for [plan.md](./plan.md). The spec left no `[NEEDS CLARIFICATION]`
markers. These resolve how the existing Feed check and reader grow.

## 1. The picture is a Postgres row, not Feed status

**Decision**: Add `feed_icons`, keyed by the same `feed_id` as `items`
(`namespace/name`). Store the bytes, the sniffed media type, the source
kind, the source URL when the picture was fetched, the SHA-256 hex of the
bytes, the website URL from the last full document, and the candidate list.
Leave the Feed CRD unchanged.

**Rationale**: Constitution III keeps article-scale content out of etcd. A
picture may be up to 1,000,000 bytes, which is feed content, not a schedule.
The feed id already identifies one address across followers, and the feed
finalizer already deletes `items` for that id, so the icon row can leave
with it. Two people who follow one address then share one picture, and a
later follow of a removed address collects again.

**Alternatives considered**: A status field or annotation on the Feed.
Rejected because the bytes do not belong in etcd. A per-subscription column.
Rejected because the picture is not personal and would be fetched once per
follower. Inlining the bytes in the subscription JSON. Rejected because a
library of large icons would make every library load carry the pictures.

## 2. The operator collects; the API only reads

**Decision**: After a successful article upsert, or after a not-modified
check, the reconciler runs icon collection and then returns the check's
existing success or quiet result. The API exposes
`GET /v1/feeds/{feedName}/icon` behind the current bearer middleware. The
handler returns the bytes only when that caller has a subscription whose
`feed_name` is `{feedName}`. Anyone else, and a follower whose feed has no
bytes, gets `404` `not found`.

**Rationale**: Principle VII allows internet egress only on the operator.
The reader shows a stored copy, which is what the spec requires. Gating the
read on the caller's subscription keeps another person's library from being
probed. The same `404` for a stranger and for a missing picture avoids a
signal that the feed exists.

**Alternatives considered**: The browser loads the publisher URL directly.
Rejected because that contacts the news site at read time and the current
page policy would allow it. An unauthenticated image URL. Rejected because
the API has no cookie session, only the bearer token. A Google Reader
visual URL. Rejected because sync clients are out of scope.

## 3. Read icon fields ourselves, in the spec's order

**Decision**: Do not use gofeed's single image field. Scan the same capped
body. Order, first usable wins:

1. Small feed icon: Atom `icon`, else JSON Feed `favicon`.
2. Larger feed picture: Atom `logo`, else JSON Feed `icon`, else the RSS
   channel `image/url`.
3. Favicon of the website the document names (RSS `channel/link`, Atom
   alternate HTML link, JSON Feed `home_page_url`).
4. Favicon of the feed address's origin, when that origin differs.

A `data:` image in a feed field is the embedded picture for that candidate
and is not fetched. A relative URL is resolved against the feed's stored
address (`spec.url`). iTunes images and the subscription's editable website
are ignored.

**Rationale**: gofeed keeps one image, so it cannot prefer Atom `icon` over
`logo` or JSON Feed `favicon` over `icon`. The spec's order is the product
rule. The document's site address is the one the spec names; the person's
OPML website is a separate editable field.

**Alternatives considered**: Trust `gofeed.Feed.Image` only. Rejected
because the small icon and the logo collapse. Prefer the favicon over the
feed picture. Rejected because the spec uses the feed picture when the
document names one.

## 4. Accept a sniffed picture, and nothing that can act

**Decision**: Ignore the server's content type. Accept the body only when
the bytes match PNG, JPEG, GIF, WebP, or ICO, or when they are an SVG that
passes the denylist below. Reject a body larger than 1,000,000 bytes before
decoding. Reject a raster whose longer side is greater than 1024. In an
ICO, a zero dimension means 256, and any directory entry over 1024 rejects
the file. Use `image.DecodeConfig` for PNG, JPEG, and GIF, and
`golang.org/x/image` for WebP and ICO headers, so the pixel buffer is not
allocated. Store the original bytes so an animated GIF stays animated.

SVG is accepted only when it is UTF-8 XML with an `svg` root, no doctype,
no entity declaration, and no `script`, `foreignObject`, `iframe`, `embed`,
`object`, `image`, `use`, `animate`, `animateTransform`, `animateMotion`,
or `set` element. Reject attributes that start with `on`, a `style` that
contains `url(` or `expression(`, and any `href` or `src` that is not an
empty value or a same-document `#` fragment. Missing SVG width and height
are allowed. A pixel width or height above 1024 is rejected. A `viewBox`
alone is not a pixel size.

**Rationale**: Favicons are commonly ICO, PNG, and SVG. Sniffing rejects an
HTML error page served as an image. The size caps are the spec's usability
bounds. Decoding only the header avoids a small file that claims a huge
bitmap. Serving the original bytes keeps animation, which the spec allows
when the file is only a picture. The SVG denylist is what makes "no
instructions and no other resources" testable without a browser.

**Alternatives considered**: Reject SVG. Rejected because many sites publish
an SVG favicon and the spec includes ordinary tab icons. Rasterize
everything to PNG. Rejected because it drops animation and adds an encoder
the display slot does not need. Trust `Content-Type`. Rejected because a
publisher can label HTML as `image/png`.

## 5. Pick the favicon closest to a 32-pixel square

**Decision**: Fetch the website only when no feed candidate was usable.
Read at most 1,000,000 bytes of HTML and take `link` tags in `head` whose
`rel` contains `icon` or `apple-touch-icon`. Prefer a square. Among squares,
prefer `sizes="any"` and otherwise the size closest to 32. A missing
`sizes` does not outrank a sized square. If nothing declares a size, use
the first `rel=icon` in document order. If the page names none, GET
`/favicon.ico` on that origin. The feed-host fallback uses the same rules
on the feed address's origin.

**Rationale**: The on-screen slot is `1em`. A 32-pixel source is the
device-pixel size of that slot on a typical screen, so "closest to the
slot" has a number. `any` is the scalable icon and matches the slot without
a guess.

**Alternatives considered**: Always use `/favicon.ico`. Rejected because
the page's chosen icon is the one people recognize. Prefer the largest
apple-touch icon. Rejected because it is the wrong size for this slot.

## 6. A short budget after the articles are safe

**Decision**: Icon collection uses a 5-second context created after the
article upsert has succeeded, or after a not-modified check has been
recorded as success. It runs before the reconciler releases the per-host
gate, so extra requests to that host stay inside the check that already
owns the turn. `Client.Get` uses that context, so a hung icon host cannot
outlive the budget and cannot add the feed's 30-second timeout on top.
Errors are logged. The check's Ready condition, schedule, and fetch outcome
stay whatever the article check already decided. A new counter
`weir_feed_icon_results_total` counts `stored`, `kept`, and `absent`. It is
not labeled by feed.

**Rationale**: The spec says a slow or failed icon lookup must not fail the
check or drop articles. Doing the work after the upsert makes that order
obvious. Holding the existing gate avoids a second burst at the same host.
Five seconds is enough for a few small GETs and is not a new chart setting.
Keeping icon results off the fetch outcome counters means a missing favicon
does not look like a broken feed. A per-feed label would grow cardinality
for a display detail.

**Alternatives considered**: Fetch the icon before the upsert. Rejected
because a hang would delay articles. A Helm timeout. Rejected because the
spec does not ask operators to tune it. Reuse `weir_feed_fetch_outcomes_total`.
Rejected because icon failure is not a feed failure.

## 7. On a 304, replay the stored URL candidates

**Decision**: A full document replaces `candidates` and `website_url`. Each
candidate is `{kind, url}` or `{kind, embedded: true}`. A not-modified
check has no body, so it walks the stored list. An embedded candidate is
not fetched again; if the stored picture came from that embedded candidate,
it is kept. URL candidates are fetched in order. The first usable picture
replaces the stored bytes when the hash differs. If every candidate fails,
the previous bytes, media type, source, and hash stay, and the candidate
list from the last full document stays. A failed article check does not
write the icon row.

**Rationale**: A 304 means the document is unchanged, not that the icon
file at a URL is unchanged. Replaying the URLs meets "collect again on
each successful check" without inventing a body. Keeping the last picture
when recollection fails is the spec's rule.

**Alternatives considered**: Skip icons on 304. Rejected because a hotlinked
icon can change while the feed document does not. Conditional GET of the
icon. Rejected as extra state for a file that is already capped at
1,000,000 bytes.

## 8. The reader learns a hash, then fetches with the bearer token

**Decision**: Subscription JSON and article JSON gain `iconHash`, the
lowercase SHA-256 hex, omitted when no bytes are stored. The reader asks
`GET /v1/feeds/{feedName}/icon` with the same bearer header as the rest of
the API, then draws a blob URL. It does not put the publisher's address in
an image source. The response sends the stored media type,
`X-Content-Type-Options: nosniff`, `Cache-Control: private, max-age=86400`,
an ETag of the hash, and `Content-Security-Policy: default-src 'none'`.
`If-None-Match` returns `304`. The page's existing `img-src` policy stays,
because article pictures still load from the web; this feature simply does
not use that path for feed icons.

**Rationale**: An `img` element would not send the bearer token, so a plain
image address would be `401`. A hash lets the library list stay small and
tells the reader when to fetch again. Article JSON carries the same hash so
a card can show the picture on the load that first returns the articles,
even if the subscription list was cached earlier. Omitted-when-empty matches
the current subscription JSON.

**Alternatives considered**: A data URL on the subscription. Rejected in
decision 1. A public `/icon` path. Rejected in decision 2. Tightening
`img-src` to `'self'`. Rejected because saved article pictures are remote.

## 9. Redirect hops get the same address check as the first hop

**Decision**: Icon fetches use `fetch.Client.Get`. `CheckRedirect` also runs
`ResolveAndCheck` on the next host, with the same allow lists as the first
hop. The existing redirect cap stays (stop when five requests are already
in the chain). That is fewer than the spec's maximum of five redirects, so
it complies. A blocked or over-long hop makes that candidate unusable.

**Rationale**: The spec treats a private, loopback, link-local, or metadata
icon address as unusable, including after a redirect. The current client
checks only the first host. Tests already allow `127.0.0.1`, so httptest
redirects to that host still pass. Public feed redirects are unchanged.

**Alternatives considered**: A second HTTP client for icons. Rejected
because it would fork the SSRF rules. Raising the redirect cap to five
redirects. Rejected because the spec's cap is a maximum and the feed client
is already stricter.
