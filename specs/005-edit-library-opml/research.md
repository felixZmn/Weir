# Research: Edit Library and OPML

**Feature**: `005-edit-library-opml` | **Date**: 2026-11-19

Decisions for [plan.md](./plan.md). The spec left no `[NEEDS CLARIFICATION]`
markers. These resolve how the existing account should grow.

## 1. Folder edit uses the rename route

**Decision**: Keep `PATCH /v1/folders/{id}` with `{ "name" }`. Change the
reader menu label from Rename to Edit. Do not add folder fields.

**Rationale**: A folder row is an id, a user, and a name. The spec's only
editable property is that name. The route, the unique `(user_id, name)`
constraint, and the dialog already exist. A second "edit" resource would
only rename the same column.

**Alternatives considered**: A new `PUT` that accepts a property bag. Rejected
because the bag would be a single string. Keeping the label Rename. Rejected
because the spec replaces that action with Edit so the folder and the feed
have one edit action each.

## 2. Feed edit is a partial patch in one transaction

**Decision**: Extend `PATCH /v1/subscriptions/{id}`. Each of `title`, `url`,
`website`, and `folderId` is applied only when the JSON includes it. The
Edit dialog sends all four. Move keeps sending only `folderId`. The store
updates the sent columns in one transaction.

**Rationale**: Move is already shipped and covered by
`TestFoldersCRUDAndAssign`, which posts `{"folderId":"..."}`. Requiring
every field would unfile or blank a feed whenever that test, or an older
client, omitted one. Pointer fields preserve "omitted means unchanged".
One transaction is what makes an invalid address leave the name and folder
untouched.

**Alternatives considered**: A new `POST /v1/subscriptions/{id}/edit` that
always replaces all four. Rejected because Move would have to read the feed
first and send it back, and a failed URL check could not share the
subscription handler. Four separate requests from the dialog. Rejected
because the spec requires all-or-nothing.

## 3. Address change follows the existing Feed lifecycle

**Decision**: Normalize with `internal/urlhash`. If the normalized URL is
the one this row already has, leave `feed_name` and the articles in place
and still store the submitted spelling in `url` when `url` was sent. If
another row of this user has that normalized URL, return `409` with
`already followed` and write nothing. Otherwise call `EnsureFeed` on the
new address, then update this row's `url`, `normalized_url`, and
`feed_name`. If that update fails, `DeleteFeed` only when this call created
the Feed and both `CountSubscriptionsByNormalizedURL` and
`CountCRSubscriptions` are zero. After a committed change, `DeleteFeed` the
previous name only when both counts for the old normalized URL are zero.

**Rationale**: Principle VI names a Feed from the normalized URL and
collects it when no subscription remains. `EnsureFeed` and `DeleteFeed`
are the same calls subscribe and unsubscribe already make. The article
list joins `items.feed_id` to `subscriptions.feed_name`, so this person's
old articles disappear as soon as the row points at the new name, while
another person's row still points at the old name. Ensuring the Feed
before the commit, and deleting it again if the commit fails, keeps a
rejected save from leaving a Feed that has no followers and keeps the
library unchanged when validation fails. The fake client in `test/api`
can see that create and delete.

**Alternatives considered**: Insert a new subscription and delete the old
one. Rejected because the subscription id would change, the open selection
would break, and a failure between the two calls would drop or duplicate
the feed. Updating the row and ensuring the Feed afterward, which is what
create does today. Rejected for this feature because a failed ensure would
leave the new address saved, and the spec says a failed save leaves the
library unchanged. Deleting `article_states` on address change. Rejected
because the spec does not promise that read or star marks return, and it
also does not ask this feature to erase them. The finalizer already
removes items when the last follower leaves.

## 4. OPML is parsed and rendered on the API

**Decision**: Put parse and render in `internal/opml`. The reader downloads
`GET /v1/opml` and uploads the file to `POST /v1/opml/preview`. Confirm
posts the preview's JSON plan to `POST /v1/opml/import`. No OPML method is
added under the sync API.

**Rationale**: Normalized-URL identity, the folder unique constraint, and
Feed ensure live in Go. A browser loop of `POST /v1/subscriptions` cannot
roll back a later failure, and it would reimplement `urlhash` in
TypeScript. The spec also says this feature does not add a subscription-file
command for sync clients. Those clients already list the same subscription
rows, so an imported feed shows up there without a new protocol method.

**Alternatives considered**: Build the file in the browser from the
subscription query. Rejected because the export label has to stay aligned
with one implementation that the API test can lock, and the import still
needs the server. A stored preview token. Rejected because it needs a new
table for a payload the browser can hold until Confirm or Cancel.

## 5. Confirm applies the preview plan

**Decision**: Preview returns counts plus a plan of folder names to create
and feeds to add. Import validates that plan and applies it. It does not
read the OPML file again. A feed in the plan whose normalized URL this
person already follows aborts the transaction with `409` and
`import did not complete`. `EnsureFeed` for every plan address runs
before that transaction. A failure there, or a rollback after it,
writes no folder and no subscription and deletes a Feed this attempt
created when nobody follows it. A folder name that already exists is reused. A
folder name that does not exist yet is created, including one that
disappeared after the preview.

**Rationale**: The spec tells the person what will be added and then adds
that set. Re-parsing on confirm would quietly change the set if they had
subscribed in another client. Reuse of an existing folder is the spec's
rule for a name they already have. Creating a missing folder is the only
way to file the feed they confirmed. An already-followed feed cannot be
both "added" and "left unchanged", so the whole confirm is rejected and
the first import's rows stay as they were.

**Alternatives considered**: Always re-parse and recompute counts. Rejected
because Cancel's partner is Confirm of the summary on screen. Overwrite
the existing subscription from the plan. Rejected by the spec.

## 6. Export labels match the reader, not the sync title

**Decision**: The `text` and `title` written for a feed are the label
`web/src/lib/feed-label.ts` already shows:

1. Trimmed `title` when it is not empty.
2. Otherwise the URL's host, lowercase, with a non-default port kept
   (`https` port 443 and `http` port 80 omitted).
3. When more than one subscription in this library has that same host,
   and the path has a first segment, `host/first-segment`. The first
   segment is the first non-empty piece of the escaped path. A titled
   feed still counts as sharing the host.
4. If the URL cannot be parsed, the stored URL string.

Go's export copies that algorithm. Tests on both sides use one shared
table: a stored title wins; a blank title becomes the host; two untitled
feeds on `example.com` with paths `/a/x` and `/b` become `example.com/a`
and `example.com/b`; a single feed on that host stays `example.com`;
`https://Example.com:443/feed` is host `example.com`; an unparseable
value is returned unchanged.

**Rationale**: The spec says the file carries the label the reader shows.
`subscriptionDisplayTitle` in the sync API returns only the host when no
title is stored. Using it would make an exported name disagree with the
navigation whenever two feeds share a host.

**Alternatives considered**: Change the sync title to the reader label.
Rejected because that is a protocol change this feature does not need.
Sort the file with `localeCompare`. Rejected because the API does not
know the browser locale. FR-012 requires Unicode code point order.
Go string comparison is that order, because it compares UTF-8 bytes.
The reader navigation can keep `localeCompare`.

## 7. Hostile OPML

**Decision**:

- Reject a body larger than 1,048,576 bytes with `file is larger than 1 MB`.
  That is the spec's "1 MB". Check `Content-Length` when it is present, and
  also `http.MaxBytesReader` at that size so a missing length cannot stream
  more.
- Count every outline that has a non-empty `xmlUrl`, at any depth. More
  than 2,000 rejects the file with `file has more than 2000 feeds` and
  does not return a plan.
- Parse with `encoding/xml` in an iterative token walk. Do not install a
  charset converter and do not resolve external entities. A root element
  other than `opml`, or XML that does not parse, is `file is not an OPML
  subscription list`.
- Ignore the `version` attribute. Missing, `1.0`, and `2.0` all parse.
- Stop treating structure as folders and feeds past 32 nested outlines.
  Deeper outline elements are skipped, counted, and still scanned for the
  2,000 cap. Real category lists are a few levels deep; the cap stops a
  small file of nested elements from recursing without a bound.
- The import JSON body is limited to 2,097,152 bytes so a plan built from
  a maximum-size OPML file still fits.

**Rationale**: Principle VIII treats the file as hostile. The standard
library parser does not fetch DTDs. The size and count caps make entity
expansion and outline floods fail closed. Depth is an implementation bound
the spec did not need to state.

**Alternatives considered**: A third-party OPML package. Rejected because
the outline rules are short and a dependency would still need the same
caps. Fetching each `xmlUrl` during import to learn a title. Rejected
because the API has no feed egress and the spec forbids a fetch.

## 8. How an outline becomes a folder or a feed

**Decision**: Recorded in full in [contracts/opml.md](./contracts/opml.md).
The choices that have more than one reasonable reading:

- An outline with a non-empty `xmlUrl` is a feed. Its child outlines are
  skipped one by one and are not folders. Their `xmlUrl` values still
  count toward the 2,000 cap.
- A folder segment is the trimmed `title`, otherwise the trimmed `text`.
  An empty segment is ignored and its children stay on the parent path.
- The folder name is the remaining segments joined by ` / ` (space, slash,
  space). Intermediate segments are not separate folders. `News` containing
  `World` containing a feed creates `News / World` only.
- An outline with no `xmlUrl` and no child outlines, and with a non-empty
  name, is an empty folder. A file of only those folders is valid. A file
  that produces no feeds and no folders is `file contains no feeds and no folders`.
- A feed's `category` attribute is the folder name only when the feed is
  not already inside a folder path. The attribute is one name. It is not
  split on commas.
- The display name is the trimmed `title`, otherwise the trimmed `text`,
  otherwise no custom name. A folder name or display name over 200 Unicode
  code points skips that outline. A non-http(s) `xmlUrl` skips it. A
  non-empty `htmlUrl` that is not http(s) is omitted and the feed is still
  added, because the spec skips an outline only when the feed address
  itself is missing.
- The first outline for a normalized URL in the file is the one that can
  be added. A later copy is skipped. "Already followed" is a match against
  this person's subscriptions, not against other users.
- Length uses Unicode code points (`utf8.RuneCountInString`). The reader
  uses the same count, not JavaScript's UTF-16 `string.length`, so an
  accented letter counts as one on both sides.

**Rationale**: These match the spec's nesting, skip, and uniqueness rules
and keep one code path for "what is a folder name".

**Alternatives considered**: Split `category` on commas into several
folders. Rejected because this product has one folder per feed and the
spec calls `category` a single folder. Skip the whole feed when `htmlUrl`
is not http(s). Rejected because FR-017 skips an outline only when it has
no http(s) feed address, and a bad site address would otherwise hide a
feed the person can still read. Create a folder per path segment (`News` and
`News / World`). Rejected because the spec's example creates `News / World`
for the nested feed and `News` only when a feed sits directly in `News`.

## 9. No migration and no new name limit on other writers

**Decision**: Do not add a `CHECK` on name length. Enforce 200 code points
in folder rename, in the feed patch when `title` is sent, and in OPML
preview and import. Creating a folder from the reader and creating a
folder from a sync label stay as they are. Saving a folder's current name
skips the length check so a longer name that already exists can be saved
unchanged.

**Rationale**: A database check would reject a sync client that already
stores a long label, and the spec's length rule is about Edit and import.
The current-name exception is explicit in the spec. A sent feed title over
200 code points is always `400` `title is too long`, with no write, because
the feed rule has no such exception. The person shortens it in the same
dialog before anything else on that feed can be saved.

**Alternatives considered**: A migration that truncates existing names.
Rejected because it would change names the person did not edit. Applying
the 200 limit inside `EnsureFolderByName`. Rejected for the same sync
reason.

## 10. Reader surface

**Decision**: Mantine `Modal` for Edit folder, Edit feed, and the import
summary. The account menu order is the username, a divider, Import OPML,
Export OPML, a divider, and Sign out. Import opens a file input from the
menu item. The summary shows the four counts from the preview and posts
the plan only after Confirm. Export saves the response body as
`weir-subscriptions.opml`. Toasts are "Folder updated", "Feed updated",
"Subscriptions exported", and "Imported N feeds". None of them mention a
fetch. When the patch response `feedName` differs from the value the
dialog opened with, clear the open article and keep the subscription
selected.

**Rationale**: The page already uses Mantine modals, focus traps, and
Escape to dismiss. New overlay code would violate the reader's component
rule. The menu order and the toast wording are the spec's account and
confirmation rules.

**Alternatives considered**: A dedicated import page. Rejected because the
action is one file and one summary. Rendering OPML names with
`dangerouslySetInnerHTML`. Rejected because a name is text; React text
nodes are enough.
