# Contract: Icon collection

**Feature**: `007-show-feed-icons`

The operator collects the picture. The API does not. A failed collection
does not change Ready, the schedule phrase, or
`weir_feed_fetch_outcomes_total`.

## When it runs

- After articles from a full document are upserted.
- After a not-modified response is recorded as a successful quiet check.
- Not after a connection failure, a non-success status, a blocked feed
  address, or a document that could not be parsed.

The work uses a 5-second context. When that context ends, collection stops
and the previous picture is kept. The per-host gate stays held until this
returns, as it already stays held for the rest of the check.

## Candidates from a full document

Build the list from the body, then try it in order. Skip a candidate that
is missing, not http or https (unless it is an embedded `data:` image),
fails the address check, redirects more than the client's existing cap,
does not answer in the remaining budget, or is not a usable picture.

| Order | Kind | Where it is read |
|-------|------|------------------|
| 1 | `feed-icon` | Atom `icon`, otherwise JSON Feed `favicon` |
| 2 | `feed-logo` | Atom `logo`, otherwise JSON Feed `icon`, otherwise RSS `channel/image/url` |
| 3 | `site-favicon` | Favicon of the document website |
| 4 | `host-favicon` | Favicon of the feed address origin, only when that origin is not the website origin |

The website is the RSS channel `link`, the Atom alternate HTML `link`, or
JSON Feed `home_page_url`. A relative feed icon or logo is resolved against
the feed's stored address. An embedded `data:` image is validated as the
bytes of that candidate and is not fetched.

Store the ordered list, including candidates that failed, so the next
not-modified check can replay the URLs. Store the website URL even when no
picture is usable.

## Favicon of one origin

Used for kinds 3 and 4.

1. GET the website or the feed origin. Read at most 1,000,000 bytes.
2. From `link` elements in `head` with `rel` containing `icon` or
   `apple-touch-icon`, choose a square whose size is closest to 32.
   `sizes="any"` wins that comparison. If none declare a size, choose the
   first `rel="icon"` in document order.
3. If the page names no icon, GET `/favicon.ico` on that origin.

Resolve those link URLs against the page address. Then apply the same
usability rules as a feed icon.

## Usable picture

The publisher's content type is ignored.

| Bytes | Stored media type |
|-------|-------------------|
| PNG | `image/png` |
| JPEG | `image/jpeg` |
| GIF | `image/gif` |
| WebP | `image/webp` |
| ICO | `image/x-icon` |
| SVG that passes below | `image/svg+xml` |

Unusable:

- Larger than 1,000,000 bytes.
- Raster longer side greater than 1024. An ICO dimension of 0 means 256.
  Any ICO directory entry over 1024 rejects the file.
- SVG with a doctype or an entity declaration.
- SVG with `script`, `foreignObject`, `iframe`, `embed`, `object`, `image`,
  `use`, `animate`, `animateTransform`, `animateMotion`, or `set`.
- SVG with an `on…` attribute, a style containing `url(` or `expression(`,
  or an `href` or `src` other than empty or a `#` fragment.
- SVG whose pixel width or height is greater than 1024.
- Anything that does not match the table.

Address checks are `fetch.Client` checks: private, loopback, link-local,
and metadata targets are refused, on the first hop and on each redirect.
The client's existing redirect cap applies.

## Not-modified replay

Walk the stored candidate list. Do not fetch an embedded candidate. If the
stored picture came from an embedded candidate, keep it and stop. Fetch URL
candidates in order under the same 5-second budget. Replace the stored
picture only when a usable body has a different SHA-256. If none succeed,
keep the stored picture.

## Result counter

`weir_feed_icon_results_total{result}`:

| `result` | When |
|----------|------|
| `stored` | Bytes were written and the hash is new or replaced |
| `kept` | A recollection failed or matched the stored hash, and bytes remain |
| `absent` | The check finished with no stored bytes |

Do not increment this counter when the article check itself failed.
