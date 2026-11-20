# Data Model: Edit Library and OPML

**Feature**: `005-edit-library-opml` | **Date**: 2026-11-19

No new table and no new column. Rules below are the ones this feature adds
on top of [specs/002-multi-user-api/data-model.md](../../specs/002-multi-user-api/data-model.md).
OPML shape is [contracts/opml.md](./contracts/opml.md). HTTP is
[contracts/openapi-library.yaml](./contracts/openapi-library.yaml).

## Folder (PostgreSQL, existing)

| Column | Rules this feature adds |
|--------|-------------------------|
| `name` | Trim surrounding space on rename. Empty after trim is `400` `name required`. Longer than 200 Unicode code points is `400` `name is too long`, unless the trimmed value equals the stored name, in which case the save succeeds and the name stays. Another folder of the same user with the exact trimmed name is `400` `name already used`. `News` and `news` are both allowed. |

Feeds in the folder stay filed there. `updated_at` changes on a successful
rename. Another user's id is `404` `not found` and is not updated.

## Subscription (PostgreSQL, existing)

Editable columns, each only when the patch includes the field:

| Field | Column | Rules |
|-------|--------|-------|
| `title` | `title` | Trim. Empty or JSON `null` stores NULL. Longer than 200 Unicode code points is `400` `title is too long` and no column changes. Duplicate titles across feeds are allowed. |
| `website` | `website` | Trim. Empty or JSON `null` stores NULL. A non-empty value must pass the same http(s) check as a feed address (`urlhash.Normalize`) or the response is `400` `invalid website` and no column changes. |
| `url` | `url`, `normalized_url`, `feed_name` | See the address transition below. |
| `folderId` | `folder_id` | JSON `null` or `""` stores NULL (unfiled). A uuid must be a folder of this user. Anything else is `404` `not found` for a missing or foreign folder, or `400` `invalid folderId` for a malformed id. Omitted `folderId` does not change `folder_id`. |

`id` does not change. `user_id` does not change. A patch that fails
validation writes none of these columns.

### Address transition

`normalized` means `urlhash.Normalize` of the submitted address. `feed_name`
means `urlhash.Name` of that normalized value.

| Submitted address | Result |
|-------------------|--------|
| Normalizes to this row's `normalized_url` | Keep `normalized_url` and `feed_name`. Store the submitted spelling in `url` when `url` was sent. Articles and this person's read and star rows stay. |
| Normalizes to a different `normalized_url` already stored on another subscription of this user | `409` `already followed`. This row is unchanged. |
| Normalizes to a new `normalized_url` for this user | Ensure the Feed for the submitted address. Then set `url`, `normalized_url`, and `feed_name` on this row only. This person's article list stops joining the old `feed_name`. |
| Not an absolute http(s) URL | `400` `invalid url`. No column changes. EnsureFeed is not called. |

Feed CR side effects, only on a new normalized URL:

1. `EnsureFeed` before the subscription update commits.
2. If the update rolls back, `DeleteFeed` when this attempt created that
   Feed and no subscription row and no Subscription CR remain for the new
   normalized URL.
3. If the update commits, `DeleteFeed` on the previous feed name when no
   subscription row and no Subscription CR remain for the old normalized URL.

Other users' subscription rows are not updated. Their articles stay because
their `feed_name` stays. This feature does not delete `items` or
`article_states` itself.

## OPML plan (request body, not stored)

Preview builds this value. Import receives it. Nothing in Postgres remembers
it.

| JSON | Meaning |
|------|---------|
| `folders` | Folder names to create. Exact strings, after the OPML path join. Names the person already has are omitted from this list. |
| `feeds[].url` | Feed address to subscribe. |
| `feeds[].title` | Display name. Absent or empty means no custom title. |
| `feeds[].website` | Site address. Absent or empty means no site address. |
| `feeds[].folder` | Folder name. Absent or empty means unfiled. |

Import:

1. Reject the body when it is larger than 2,097,152 bytes, when `feeds` has
   more than 2,000 entries, when two feeds share a normalized URL, or when
   any name, title, URL, or site address fails the column rules above.
   That rejection writes nothing and does not call `EnsureFeed`.
2. `EnsureFeed` each feed address. If any call fails, write nothing, return
   `500` `feed ensure failed`, and `DeleteFeed` any Feed this attempt
   created whose subscription count and Subscription CR count are both zero.
3. In one transaction, reuse or insert each distinct non-empty folder name,
   then insert each feed with its title, website, and folder. Do not set
   read or star state. If this user already has a normalized URL, roll back
   and return `409` `import did not complete`.
4. If the transaction rolls back, apply the same `DeleteFeed` compensation.
   A committed import does not leave a new address without a Feed. Preview
   never calls `EnsureFeed`.

Counts returned by preview, and shown in the dialog:

| Count | Meaning |
|-------|---------|
| `feedsToAdd` | `len(feeds)` in the plan |
| `feedsAlreadyFollowed` | Outlines whose normalized URL is already this person's |
| `foldersToCreate` | `len(folders)` in the plan |
| `outlinesSkipped` | Outlines that were not added and were not "already followed" |

A file that yields no feeds and no folder names is not given a plan. It is
`400` `file contains no feeds and no folders`.

## Export document (not stored)

`GET /v1/opml` reads this user's folders and subscriptions only. Folder
order and feed order are Go string order of the folder name and of the
export label. The label algorithm is [research.md](./research.md) decision
6. An empty library is a valid OPML 2.0 document with an empty body. The
document does not include articles, read marks, or stars.

## State that must stay true

- Rename does not move feeds between folders.
- A folder-only patch does not change `title`, `website`, `url`, or `feed_name`.
- A failed patch or a cancelled import summary does not change row counts.
- Two people can follow one normalized URL. Editing one person's title,
  website, folder, or address does not change the other person's row.
- Import of an address the person already follows does not update that row
  on a successful confirm, because that address is not in the plan. If a
  confirm plan contains it anyway, the confirm writes nothing.
