# UI Contract: Application icon

**Feature**: `009-app-favicon`

The drawing and the file list are [data-model.md](../data-model.md).

## What the browser shows

| Place | Icon |
|-------|------|
| Tab, including a tab too narrow to show the title | The application mark. The title is Weir |
| Sign-in page, library, and an open article | The same mark. An article does not switch the tab to a feed picture |
| Bookmark created from any reader page | The same mark and the name Weir |
| History and the tab switcher | The same mark |
| Home-screen shortcut or pinned site | The same mark at a larger size. A circular or rounded crop still contains the headline, the rule, and the lines |
| Bookmark or shortcut saved before this mark existed | Unchanged until the browser refreshes the icon it stored |

## What the page does not change

The header still shows the word Weir. The library control still uses its
books picture. Feed rows, article cards, and the open article still use
the feed picture from the feed-icon feature, or the generic feed mark when
that picture is absent.

The icon is not a control inside the page. People cannot upload or choose
a different one.

## Document links

`web/index.html` keeps `<title>Weir</title>` and gains, in the document
head:

- `rel="icon"` for `/favicon.svg` with type `image/svg+xml`
- `rel="icon"` for `/favicon-32.png` with type `image/png` and size `32x32`
- `rel="apple-touch-icon"` for `/apple-touch-icon.png` with size `180x180`
- `rel="manifest"` for `/site.webmanifest`

The manifest's `name` and `short_name` are Weir. `display` is `browser`.
`theme_color` and `background_color` are `#f6f1e7`. Icons:

- `/icon-192.png`, `192x192`, `image/png`, purpose `any`
- `/icon-512.png`, `512x512`, `image/png`, purpose `any`
- `/icon-512.png`, `512x512`, `image/png`, purpose `maskable`

`/favicon.ico` is present and is the 32-pixel PNG bytes, for clients that
request that path directly.

## Drawing

On a square canvas the ground is `#f6f1e7` to the edge. The headline is a
short `#2c2a26` bar. The rule under it is a shorter `#c4654a` bar. The body
is four `#5c564e` lines, and the last line is shorter. There is no frame.
The SVG is shapes and fills only.

## How it is served

The files are copied to the root of the embedded reader. The existing
static handler serves them on their paths. They are not under `/assets/`,
so they do not receive the one-year immutable cache. The HTML document
stays `no-cache`. No new API route is added.
