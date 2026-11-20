# Contract: OPML Subscription List

**Feature**: `005-edit-library-opml` | **Date**: 2026-11-19

The file other readers exchange with Weir. HTTP wrapping is
[openapi-library.yaml](./openapi-library.yaml). Column rules are
[data-model.md](../data-model.md).

## Export document

`GET /v1/opml` returns `text/x-opml; charset=utf-8` and
`Content-Disposition: attachment; filename="weir-subscriptions.opml"`.

```xml
<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0">
  <head>
    <title>Weir subscriptions</title>
  </head>
  <body>
    <outline text="News" title="News">
      <outline text="Example" title="Example" type="rss"
        xmlUrl="https://example.com/feed.xml" htmlUrl="https://example.com/"/>
    </outline>
    <outline text="Empty" title="Empty"/>
    <outline text="example.com/unfiled" title="example.com/unfiled" type="rss"
      xmlUrl="https://example.com/unfiled.xml"/>
  </body>
</opml>
```

Rules the bytes must satisfy:

- Root element `opml`, attribute `version` equal to `2.0`.
- `head/title` is `Weir subscriptions`.
- Each of the caller's folders is one `outline` with `text` and `title`
  set to the folder name and with no `xmlUrl`. Empty folders are included.
  Folder outlines are ordered by Go string order of the name.
- Each feed is an `outline` nested in its folder. Unfiled feeds are direct
  children of `body`, after the folder outlines. Feeds inside a folder, and
  unfiled feeds, are ordered by Go string order of the label written in
  `text`.
- A feed outline sets `text` and `title` to the same reader label
  ([research.md](../research.md) decision 6), `type` to `rss`, and `xmlUrl`
  to the stored feed address. `htmlUrl` is present only when `website` is
  stored, and then equals that site address.
- `&`, `<`, and quotes in names are escaped by the XML encoder. The
  document contains no article titles, no read marks, and no stars.
- An empty library is this skeleton with an empty `body`.

## Import outline rules

Preview accepts a document whose root element is `opml`. The `version`
attribute may be absent, `1.0`, `2.0`, or some other value. It is not a
reason to reject the file.

Walk outlines from the root body. Depth starts at 1. Past depth 32, count
the outline as skipped and do not turn it into a folder or a feed. Still
count a non-empty `xmlUrl` toward the 2,000 cap.

An outline with a non-empty `xmlUrl` is a feed:

| Condition | Result |
|-----------|--------|
| This is the 2,001st outline in the file with a non-empty `xmlUrl` | Reject the whole file. `file has more than 2000 feeds`. No plan |
| `xmlUrl` is not an absolute http(s) URL | Skip |
| `htmlUrl` is non-empty and is not an absolute http(s) URL | Add the feed and omit the site address. This is not a skip |
| Display name is longer than 200 Unicode code points | Skip |
| The folder path joined for this feed is longer than 200 Unicode code points | Skip |
| The same normalized `xmlUrl` already appeared earlier in this file | Skip |
| This person already follows that normalized URL | Count as already followed. Do not put it in the plan |
| Otherwise | Add it to `plan.feeds` |

Display name: trimmed `title` if that is not empty, otherwise trimmed
`text`, otherwise omit `title` on the plan entry. Child outlines of a feed
are skipped individually. They are not folders and they are not feeds in
the plan. A child that itself has `xmlUrl` still counts toward the 2,000
cap.

An outline with no `xmlUrl` is a folder boundary:

- The segment is trimmed `title`, otherwise trimmed `text`. An empty
  segment is not added to the path. Children keep the parent path.
- A non-empty segment is appended. The folder name is the segments joined
  by ` / `.
- An outline with a name and with no child outlines is an empty folder.
  If the joined name is within 200 code points and this person does not
  already have that exact name, add it to `plan.folders`.
- A parent that has children is not itself a folder in the plan. Only the
  joined name used by a feed, or an empty leaf, is.

`category` on a feed is used as the folder name only when the feed's path
is empty. The trimmed attribute is one folder name. Commas stay inside
that name. When the path is not empty, `category` is ignored.

A file whose walk produces no plan feeds and no plan folders, including a
file whose every outline was skipped, is `file contains no feeds and no folders`.
A file of only empty folders is a plan with `feeds` empty and those names
in `folders`.

## Plan applied by confirm

```json
{
  "folders": ["Empty", "News / World"],
  "feeds": [
    {
      "url": "https://example.com/world.xml",
      "title": "World",
      "website": "https://example.com/",
      "folder": "News / World"
    }
  ]
}
```

`folder`, `title`, and `website` may be omitted. Import behavior is the
transaction in [data-model.md](../data-model.md). Preview does not write
subscriptions, folders, or Feed CRs.
