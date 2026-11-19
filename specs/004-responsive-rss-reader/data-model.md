# Data Model: Responsive RSS Reader

**Feature**: `004-responsive-rss-reader` | **Date**: 2026-11-19

No new tables, columns, or control-plane objects. The reader uses the account
data that already exists and adds two optional limits to the article list.
Field names below match the JSON the API already returns unless noted.

## Account entities (unchanged)

### User

Returned by `GET /v1/me`.

| Field | Meaning |
|-------|---------|
| id | Account id |
| sub | Identity subject |
| email | Present or null |

Workspace counts `subscriptionCount` and `folderCount` are informational.

### Folder

One level. Unique name per user. Deleting a folder nulls `folderId` on its feeds.

| Field | Meaning |
|-------|---------|
| id | UUID |
| name | Non-empty, unique for this user |
| createdAt, updatedAt | Timestamps |

### Feed (subscription)

| Field | Meaning |
|-------|---------|
| id | UUID. This is what the reader sends as `subscriptionId` |
| url | Address the person entered |
| normalizedUrl | Identity used for one-feed-per-address |
| feedName | Shared feed identity. Articles reference this, sometimes prefixed |
| folderId | Folder UUID or null (unfiled) |
| title | Optional display name. Often empty for feeds added here |
| website | Optional site address. Shown only when present. Not an icon |
| createdAt | Timestamp |

Display name, not stored: `title` when non-empty, otherwise the host of `url`.
If two of the person’s feeds share that host, append the first path segment
so the labels differ.

### Article

Shared item plus this person’s flags. `id` is a decimal string.

| Field | Meaning |
|-------|---------|
| id | Item id |
| feedId | Matches the subscription `feedName`, or a prefixed form of it |
| title | Nullable. UI shows “Untitled” when missing |
| link | Nullable original URL |
| publishedAt | Nullable |
| contentHtml | Nullable saved body |
| read | This person’s flag. Default false |
| starred | This person’s flag. Default false |

List envelope: `items`, `nextCursor` (string or null). Order is
`publishedAt` descending, then id descending. Page size default 50, maximum
100. The reader asks for 30.

### Personal state transition

`PATCH /v1/articles/{id}/state` with `read` and/or `starred` set to a boolean.

| Event | Result |
|-------|--------|
| Person opens an article that is unread | Client sends `read: true`. Failure leaves it unread |
| Person marks the open article unread | `read: false` |
| Star / unstar | `starred: true` or `false` |
| Open while already read | No state request |
| Successful read while the Unread filter is on | Article leaves the list and stays open |
| Successful unstar while the Starred filter is on | Article leaves the list and stays open |
| Failed patch | List and reader show the last confirmed flags |

No other personal flag exists. There is no read-later transition.

## Article list limits (new query behavior, same rows)

`GET /v1/articles` gains optional `subscriptionId` and `folderId`. Existing
`unread`, `starred`, `limit`, and `cursor` stay, and they AND with the new
limits. The query joins only subscriptions whose `user_id` is the caller.
There is no path that lists another account's articles.

| Parameter | Rule |
|-----------|------|
| `subscriptionId` | UUID of the caller's feed. List contains only that feed's articles |
| `folderId` | UUID of the caller's folder. List contains only articles from feeds in that folder |
| Both set | 400 `invalid filter`. The reader never sends both |
| Malformed id | 400 |
| Id missing or not the caller's | 404. The body does not say which of those two it was |
| Owned source with no articles | 200 and an empty `items` array |
| Neither id | Today's whole-library list, unchanged |

Unfiled feeds have no folder id. The reader selects those feeds one by one.
It does not ask for "folder is null" as a list.

Order stays `published_at DESC NULLS LAST, id DESC` on the filtered set.
`limit` default 50, maximum 100. The reader asks for 30. The cursor is the
same opaque `publishedAt|id` position, applied inside the filtered query, so
page two of a feed cannot include another feed. The client drops the cursor
when `view`, `feed`, `folder`, or `filter` changes and loads page one again.

### Integration cases (`test/api/articles_test.go`)

1. `subscriptionId` of the caller's feed returns only that feed's articles, newest first.
2. `folderId` of the caller's folder returns only articles from feeds in that folder, newest first.
3. Both parameters → 400.
4. A malformed uuid → 400.
5. Another person's `subscriptionId` → 404, and none of their articles.
6. Another person's `folderId` → 404, and none of their articles.
7. The caller's feed with no saved articles → 200 and `items: []`.
8. `subscriptionId` plus `unread=true` excludes articles that person has marked read, and the remaining rows stay newest first.
9. A `cursor` on a `subscriptionId` query returns older rows of that same feed only, still in `published_at DESC, id DESC` order.
10. A request with neither id still returns the caller's whole library, as it does today.

## Device presentation (not account data)

Stored only in the browser. Absent or unreadable storage uses the defaults.

| Key | Values | Default |
|-----|--------|---------|
| `weir.reader.density` | `card` or `compact`. The helper still accepts it. The reader does not read it; the list is always cards | `card` |
| `weir.reader.expandedFolders` | JSON array of folder ids | all expanded |
| `weir.reader.lastQuery` | Last reader query string | empty, which means All articles and no open article |

Selection itself is the page query, so reload does not depend on storage:

| Query | Meaning |
|-------|---------|
| `view=all\|unread\|starred` | Library-wide smart view. Default `all` |
| `feed=<subscription uuid>` | That feed. Mutually exclusive with `view` and `folder` |
| `folder=<folder uuid>` | That folder. Mutually exclusive with `view` and `feed` |
| `filter=all\|unread\|starred` | Used with `feed` or `folder`. Default `all` |
| `article=<id>` | Open article. Absent means the prompt (wide/medium) or the list (narrow) |

Signing out leaves these keys in place so the same person, signing in again
on this device, returns to the same presentation. A feed or folder the
account does not have falls back to All articles.

## What is not modeled

Unread totals, read later, today-windows, search documents, server-side
theme, nested folders, and per-feed rename from this reader. Feed icons are
not modeled: the subscription JSON has no icon or favicon field, so the
reader cannot show one. Unread totals are a deliberate omission: the
original desired layout showed them beside feeds and folders, and this
reader does not, because no signed-in query returns them. Sync credentials
are untouched.
