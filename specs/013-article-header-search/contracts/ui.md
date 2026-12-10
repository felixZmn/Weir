# UI Contract: Article Header Search

**Feature**: `013-article-header-search` | **Date**: 2026-12-10

Behavior the signed-in reader must present. Styling stays on the existing
ivory header and muted chrome colors unless noted.

## Header search field

- One text field lives in `.shell-header`, visually centered in the
  48px bar at every breakpoint (wide, medium, narrow).
- Left controls (library button when present, “Weir”) and the account
  menu stay usable; the field must not push them off-screen.
- Empty field shows muted placeholder text (`#7a7268`) that names the
  current scope using the same labels as today’s list source name, for
  example:
  - folder selected → includes the folder name
  - feed selected → includes the feed label
  - All / Unread / Starred → includes that view name
- Placeholder updates when selection changes without a full reload.
- `aria-label` (or visible label equivalent) identifies the control as
  article search; placeholder alone is not the accessible name.

## Live filtering

- Typing updates the article list after a short settle (~250ms). Enter
  is not required.
- Whitespace-only input behaves like an empty query (unfiltered scoped
  list).
- Changing folder, feed, or All/Unread/Starred keeps the typed string
  and re-queries that scope.
- Deleting all characters in the field restores the unfiltered list for
  the current selection (no separate clear button in this feature).
- Zero matches show an honest empty list state (no invented articles).
- While results are loading, the list region shows its normal loading
  affordance; the field stays editable.

## Open article

- Changing the query never clears `?article=` by itself.
- If the open article is absent from the filtered list, the reading pane
  keeps showing it until the user opens another article or clears
  search and picks from the restored list.

## Keyboard

| Key | When | Behavior |
|-----|------|----------|
| `/` | Focus not in input, textarea, select, or contenteditable | Focus the header search field; do not insert `/` |
| `/` | Focus already in an editable control | Normal character; do not steal focus |
| Escape | Header search field focused | Blur the field; leave query text and filtered list unchanged; leave selection and open article unchanged |

## Non-goals for the UI

- Separate results overlay or results page
- Search history dropdown
- Highlighting match spans inside cards (optional later; not required)
- Searching navigation labels (folder/feed names) from this field
