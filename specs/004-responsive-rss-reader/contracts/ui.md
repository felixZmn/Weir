# UI Contract: Responsive RSS Reader

**Feature**: `004-responsive-rss-reader` | **Date**: 2026-11-19

Behavioral contract for the page. HTTP details are in
[openapi-reader.yaml](./openapi-reader.yaml). Account fields are in
[data-model.md](../data-model.md).

The page is one reading application named Weir. It is not a dashboard.
Controls that the account cannot perform are absent, not disabled decoys.

## Sign-in

- Before a session, the page offers sign-in through the deployment's identity
  provider and shows no library.
- The OIDC user record is stored in `localStorage` on purpose. Reload and a
  new browser start keep the person signed in while the access token is
  valid, and longer when the issuer actually returned a refresh token.
- If renewal fails, or the access token is expired and there is no usable
  refresh token, the page drops that record and shows sign-in. It does not
  keep the library on screen.
- Sign-out removes the access token and any refresh token from
  `localStorage`. The library is not shown again until the next sign-in.
- The account control is a person icon with the accessible name Account.
  The menu aligns to that button's end. It shows the signed-in username,
  a divider, and Sign out. The username is the sign-in profile's preferred
  username, then the profile name, then the profile email, and otherwise
  the label Account. It is not a new field on `/v1/me`. Sign out is the
  only account action.

## Layout

Breakpoints are 1280px and 768px. The page itself does not scroll at any
width. From 320px up, nothing requires horizontal scrolling. The header,
navigation, and article list share ivory `#f6f1e7`. The reading region is
the only white column. Chrome is sans-serif. The article headline and body
are serif.

| Width | What is visible | Navigation |
|-------|-----------------|------------|
| ≥1280px | Navigation (280px), list (400px), reader (the rest) | Tree is the left column |
| 768px–1279px | Icon rail (64px), list (360px), reader (the rest; about 344px at 768px) | Rail shows All, Unread, Starred. The header button named Navigation opens the folder and feed tree in a drawer. Opening or closing the drawer does not change selection |
| <768px | One view, full width, no horizontal scroll | The same header button, Navigation, opens the tree in a drawer. The list is the primary view. An article replaces it. Back removes the article and restores list scroll, filter, and selection |

The navigation, rail, and list columns are fixed at those widths and do not
shrink. The reader is `minmax(0, 1fr)`, so it takes the remainder and the
page does not grow wider than the viewport. The narrow column is `width:
100%` with `min-width: 0`.

Crossing a breakpoint keeps the selection, filter, and open article.
Choosing another smart view, folder, or feed starts that list at the top.

## Navigation

Order:

1. Smart views: All articles, Unread, Starred.
2. Folders, alphabetical, each expandable. Feeds inside are alphabetical by
   display name.
3. When the person has no folders, a Feeds group lists their feeds.
4. When they have folders, feeds with no folder sit under Unfiled. Hide
   Unfiled when every feed is in a folder.

The current smart view, folder, or feed is marked. Icons are Phosphor,
Regular weight. Every feed uses the same generic icon. The subscription JSON
has no icon or favicon field, and `website` is not fetched as an image.
Folder and feed names use one line. A truncated name shows the full text on
hover or focus.

The folder icon expands or collapses that folder and does not change the
selection. The folder name selects the folder. A feed name selects the feed.
There is no "Open folder" control.

Create folder and Add feed are icon buttons pinned under the scrolling tree,
in the column and in the drawer. Their accessible names stay "Create folder"
and "Add feed". Folder menu: Add feed, Rename, Delete. Feed menu: Move, and
Unsubscribe. A feed menu does not offer Add feed. Delete and unsubscribe
ask for confirmation first. Cancel changes nothing. Delete explains that
feeds remain and become unfiled.

There is no Today, Read later, refresh, mark-all-as-read, rename-feed,
search, or sort control.

Unread counts beside feeds and folders were part of the original desired
layout and are omitted on purpose. The signed-in API does not return those
totals. This page must not invent them by paging the library, and it must
not call the sync unread-count route. A later feature can add one
caller-scoped aggregate. Until then the navigation shows names only. The
list does not print a count.

## Article list

The header is the source name only. There is no count, no All / Unread /
Starred control, and no card/compact switch. Unread and Starred are the
navigation smart views. Choosing a feed or folder lists that source with
`filter` left at `all`.

The list is always cards. A stored `weir.reader.density` value does not
change it. Older articles append when a sentinel at the end of the list
comes within 240px of the list scroller, while another page of 30 exists
and the next fetch is not already in flight or in error. There is no
"Load older articles" button and no "N articles loaded" sentence. Appending
does not jump to the top.

Card: source, generic icon, title that wraps to at most three lines, relative
time, calendar date on hover or focus, excerpt when the body has text,
thumbnail only when the body has an http(s) image, unread treatment, a
visible hover state, a visible selected state, and a last line of icon-only
actions. No empty image frame and no overflow menu.

Those icons, with accessible names: a circle is Mark unread, a check is
Mark read, then Star or Unstar, and, when `link` is set, Open original,
Copy link, and Share when the browser provides `navigator.share`. A long
title does not widen the page. The full title is available on hover or
focus.

## Reader

- No article selected, wide or medium: a short prompt to choose an article.
  Nothing is marked read.
- No article selected, narrow: the list only.
- Chosen article: headline at 1.75rem / 1.25, source, date when present,
  saved body after DOMPurify. The body is at most 66ch, 1.125rem, line
  height 1.6. An empty body says there is no saved text and still offers
  the original link when `link` is set. A broken image leaves the text in
  place. Every `http` or `https` link in the body has `target="_blank"` and
  `rel="noopener noreferrer"`, and that click opens a new tab. Every other
  activation in the body does not navigate the reader. `script`, `iframe`,
  `form`, and `javascript:` URLs do not run.
- Opening an unread article marks it read. Failure keeps it unread and says
  the change was not saved.
- Toolbar: the same actions as the card, with the words as well as the
  icons. Mark unread uses a circle. Mark read uses a check. Open original
  and copy link appear when `link` is present. Share appears only when the
  browser offers it. There is no second Article actions menu and no
  read-later control.
- Open original leaves the reader in place.
- Missing link: those actions are not shown.
- Copy success and star success each show a short confirmation. Copy failure
  is explained, and the link text stays on screen. Folder and feed success
  confirmations do not say a feed was fetched or that an unread total changed.

## Empty, loading, and error

Each region has its own state. None of them is a blank panel or a sample
article.

| Situation | Message intent |
|-----------|----------------|
| No feeds | Invite the person to add a feed |
| Feed or folder has no saved articles yet | Articles appear after the next scheduled update. No fetch button |
| Unread or Starred matches nothing | Say so, and point at another smart view |
| List loading | Loading state in the list |
| List failed | Error in the list and Try again |
| Article has no body | Say there is no saved text. Offer the original link when it exists |

Successful add, move, rename, delete, unsubscribe, star, and copy show a
brief confirmation. The confirmation does not claim a feed was fetched or
that an unread total changed.

## Query string

See [data-model.md](../data-model.md). The page reads and writes that query.
Browser Back on a narrow screen returns to the list because Back removes
`article`.
