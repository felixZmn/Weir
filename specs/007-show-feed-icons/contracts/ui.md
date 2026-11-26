# UI Contract: Feed icons

**Feature**: `007-show-feed-icons`

The reader draws a stored picture beside a feed name. HTTP is
[openapi-icon.yaml](./openapi-icon.yaml). Collection is
[collection.md](./collection.md).

## Where the picture appears

| Place | When a hash is present | When it is absent or the read fails |
|-------|------------------------|-------------------------------------|
| Library feed row, filed or unfiled | The stored picture | The current generic feed mark |
| Article card source line | The picture of that article's feed | The current generic feed mark |
| Open article source line | The same picture | The current generic feed mark |

All, Unread, Starred, and folders keep their current marks. Article
thumbnails and body pictures are unchanged. Wide, medium, and narrow
layouts use the same rule.

The picture sits in the control that already selects the feed or opens the
article. It is not a link. Its box is the same `1em` square as the generic
mark. The whole picture stays visible inside that square and is not
stretched. The feed name stays beside it.

The image is decorative: empty alternative text and hidden from assistive
technology, because the name is the label. A failed read or a non-picture
response shows the generic mark, never a broken-image marker.

## How the reader obtains it

`iconHash` on the subscription is the library row's source. `iconHash` on
the article is the card and the open article's source. When an article load
includes a hash the cached subscription does not yet have, the reader loads
the subscription list again so the library row matches the cards.

The reader calls `GET /v1/feeds/{feedName}/icon` with the bearer token and
turns the body into a blob URL. It does not assign the publisher's address
as an image source. It reuses the blob for the same feed name and hash
during the session, and fetches again when the hash changes. There is no
separate refresh control and no timer.

The page image policy is unchanged. Feed icons do not rely on the rule that
allows remote images, because article pictures still use that rule.
