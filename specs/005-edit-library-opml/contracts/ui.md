# Contract: Reader Edit and OPML

**Feature**: `005-edit-library-opml` | **Date**: 2026-11-19

What the signed-in reader shows. HTTP is
[openapi-library.yaml](./openapi-library.yaml). The file is
[opml.md](./opml.md). Layout, theme, and the rest of the menus stay as in
the responsive reader. This page does not add a component kit.

## Folder menu

Items, in order: Add feed, Edit, Delete. There is no Rename item.

Edit opens a Mantine modal titled `Edit folder`. The name field contains
the current name. Save sends `PATCH /v1/folders/{id}` with the trimmed
name. Cancel, Escape, and the modal dismiss send nothing.

| Result | What the person sees |
|--------|----------------------|
| 200 | Modal closes. Navigation and, when that folder is selected, the list header show the returned name. Toast `Folder updated`. |
| 400 or 404 | Modal stays open. The `error` string is shown on the field. The typed name stays. |

A 200 that returns the same name still closes and toasts. Feeds stay in
the folder. The selected folder id stays selected.

## Feed menu

Items, in order: Edit, Move, Unsubscribe.

Move is unchanged: it still sends only `folderId`.

Edit opens a Mantine modal titled `Edit feed` with:

| Field | Initial value |
|-------|----------------|
| Name | Stored `title`, or empty when there is none. Hint: leave empty to use the address. |
| Feed address | Stored `url` |
| Site address | Stored `website`, or empty |
| Folder | The feed's folder, or Unfiled |

Save sends all four fields. Empty name and empty site address are sent as
empty strings. Unfiled is `folderId: null`. Cancel, Escape, and dismiss
send nothing.

| Result | What the person sees |
|--------|----------------------|
| 200 | Modal closes. Toast `Feed updated`. Navigation uses the reader label for the returned subscription. Reopening Edit shows the saved values. |
| 400, 404, or 409 | Modal stays open. The `error` string is on the form. Nothing in the library list changes. |

When the returned `feedName` differs from the `feedName` the modal opened
with, close the open article. The subscription id stays selected. The list
reloads. If it is empty, the existing copy that articles appear after the
next update is the empty state. The toast does not say the feed was fetched.

## Account menu

Order: the username, a divider, `Import OPML`, `Export OPML`, a divider,
`Sign out`. The two new items use those accessible names.

### Export

`GET /v1/opml` with the signed-in bearer token. Save the body as a file
named `weir-subscriptions.opml`. Toast `Subscriptions exported`. The toast
does not say a feed was fetched. An empty library still downloads the
empty document.

### Import

`Import OPML` opens a file picker that accepts `.opml` and `.xml`. A file
larger than 1,048,576 bytes shows `file is larger than 1 MB` and does not
call the API.

Otherwise `POST /v1/opml/preview` with the raw bytes. A 400 shows the
`error` string and does not open a confirm button that writes. A 200 opens
a Mantine modal that states:

- feeds to add (`feedsToAdd`)
- feeds already in the library (`feedsAlreadyFollowed`)
- folders to create (`foldersToCreate`)
- outlines to skip (`outlinesSkipped`)

Cancel, Escape, and dismiss close the modal and do not call import.
Confirm posts the returned `plan` to `POST /v1/opml/import` once. The
button does not submit a second time while the request is in flight.

| Result | What the person sees |
|--------|----------------------|
| 200 | Modal closes. Toast `Imported N feeds`, where N is `feedsAdded`. Navigation shows the new folders and feeds. The toast does not say they were fetched. |
| 400 or 409 | The `error` string is shown. The library is refreshed from the server. |
| 500 | The `error` string is shown. The library is refreshed from the server. |

A new feed with no saved articles uses the existing empty-feed explanation
when it is selected. Import does not mark articles read.

## Keyboard and width

Edit folder, Edit feed, and the import summary use the modal focus trap.
Each can be completed and dismissed from the keyboard. Focus is visible.
At a 320px viewport the page does not scroll sideways while any of the
three is open. Names are React text, not HTML.

## Out of scope on this page

No replace-library control, no nested folder tree, no article import, no
per-feed refresh, and no OPML action on a sync-client screen.
