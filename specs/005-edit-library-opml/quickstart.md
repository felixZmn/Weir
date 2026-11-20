# Quickstart Validation: Edit Library and OPML

**Feature**: `005-edit-library-opml` | **Date**: 2026-11-19

Checks that prove folder edit, feed edit, and OPML import and export.
HTTP: [contracts/openapi-library.yaml](./contracts/openapi-library.yaml).
File shape: [contracts/opml.md](./contracts/opml.md). Reader:
[contracts/ui.md](./contracts/ui.md). Fields:
[data-model.md](./data-model.md). Implementation steps belong in
`tasks.md` after `/speckit-tasks`.

## Prerequisites

- The API harness in `test/api` (ephemeral Postgres, the in-repo JWT
  issuer, and the fake Feed client). `go test ./...` is the automated run.
- For the page checks, a built reader (`make web-e2e`) signed in as two
  subjects, A and B. The page is the existing reader. No new chart values.

## Setup

1. From the repository root:

   ```bash
   go test ./internal/opml/... ./test/api/...
   ```

   **Expect**: the parser cases and the API cases below pass. `go test`
   does not need a cluster. The fake client records Feed creates and
   deletes.

2. For the browser checks:

   ```bash
   make web-e2e
   ```

   **Expect**: the existing reader suites still pass, and the new edit
   and OPML specs pass with them.

## Scenario A — Rename a folder (P1)

As A, create a folder `News`, subscribe a feed into it, and patch the
folder name to `World`.

**Expect**: `200`. A later list shows `World`. The feed's `folderId` is
unchanged. The reader menu shows Edit and does not show Rename. The list
header shows `World` while that folder is selected. Toast is `Folder updated`.

Patch `News` to a blank name, to a 201-code-point name, and to `World`
while `World` already exists.

**Expect**: `400` with `name required`, `name is too long`, and
`name already used`. The stored name is unchanged each time. Saving the
current name returns `200` and the same name.

As B, patch A's folder id.

**Expect**: `404` `not found`. A's name is unchanged.

## Scenario B — Edit a feed (P1)

As A, subscribe `https://example.com/feed.xml` with no title. Patch
`title` to `Example`, `website` to `https://example.com/`, and `folderId`
to a folder A owns.

**Expect**: `200`. Re-reading the subscription returns those values.
Clearing `title` and `website` with empty strings stores neither.
`GET` omits them or returns them empty, and the reader label falls back
to the address. Move still sends only `folderId` and does not clear the
title.

Patch `url` to `https://example.com/feed.xml/` (one trailing slash).

**Expect**: `200`. `feedName` is unchanged. An article stored for that
`feed_name` is still on A's list.

Patch `url` to an address A already follows on a second subscription.

**Expect**: `409` `already followed`. Title, website, folder, and URL on
the edited row are the values from before this request.

Patch `url` to `https://example.com/other.xml` while an article exists for
the old `feed_name`, and while B follows the old address.

**Expect**: `200`. A's `feedName` changes. A's article list no longer
includes the old article. The open article closes in the reader and the
same subscription stays selected. B's subscription, title, and article
list still use the old address. The fake client has a Feed for the new
name. The old Feed remains while B's row exists. After B is also moved
or removed so the old normalized URL has no subscriptions, the old Feed
is deleted. A failed patch (invalid `url` or `website`, or `title` over
200 code points) leaves A's row and the Feed list unchanged. The dialog
stays open with the error string.

Toast on success is `Feed updated` and does not mention a fetch.

## Scenario C — Export (P2)

As A, with one empty folder, one filed feed that has a title and a site
address, and one unfiled feed with no title, `GET /v1/opml`.

**Expect**: `200`, `text/x-opml`, filename `weir-subscriptions.opml`. The
body matches [contracts/opml.md](./contracts/opml.md): version `2.0`, the
empty folder, the filed feed nested with `xmlUrl` and `htmlUrl`, the
unfiled feed at the top level, and the reader label on both `text` and
`title`. Two untitled feeds that share a host use `host/first-segment`.
The document has no article titles. B's feeds are absent. An empty
library still returns a valid document with an empty body. The reader
toast is `Subscriptions exported`.

## Scenario D — Import preview and cancel (P2)

Post an OPML body that contains a new feed, a feed A already follows, a
nested `News` / `World` feed, a repeated address, and one outline whose
`xmlUrl` is not http(s).

**Expect**: `200`. `feedsToAdd`, `feedsAlreadyFollowed`, `foldersToCreate`,
and `outlinesSkipped` match the walk in [contracts/opml.md](./contracts/opml.md).
The nested feed's plan folder is `News / World`. A feed whose site address
is not http or https is still a feed to add, and the plan omits that site
address. A's folder and subscription counts are unchanged. Dismissing the
reader summary does not call `POST /v1/opml/import`.

Post a file that is not OPML, a file of 1,048,577 bytes, a file with
2,001 `xmlUrl` outlines, and a file with no feeds and no folders.

**Expect**: `400` and the four error strings from the OpenAPI description.
Counts are unchanged.

## Scenario E — Import confirm (P2)

Confirm the plan from a valid file into A's library. Include one empty
folder and one feed in a folder name A already has.

**Expect**: `200`. `feedsAdded` and `foldersCreated` match the inserts.
The existing subscription's title and folder are unchanged. The new feed
has the plan's title, site address, and folder. Selecting it before any
articles exist shows the reader's existing empty-feed explanation. The
toast is `Imported N feeds` and does not mention a fetch. B's library is
unchanged. A second person with an empty library who imports A's export
then has the same folder names, addresses, display names, and site
addresses, and none of A's read or star marks.

Subscribe A to one of the plan's addresses, then post that same plan.

**Expect**: `409` `import did not complete`. The transaction adds none of
the plan's other feeds, and a feed address that nobody followed before
this request has no Feed left behind. The reader refreshes and shows the
error. A plan of 100 new feeds finishes in under 2 minutes. An export of
500 feeds finishes in under 10 seconds.

## Scenario F — Keyboard at 320px (P2)

At a 320px viewport, open Edit folder, Edit feed, and the import summary
from the keyboard.

**Expect**: each dialog can be saved or confirmed and dismissed with
Escape, focus stays inside and is visible, and the page does not scroll
sideways.
