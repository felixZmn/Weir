# Research: Application Favicon

**Feature**: `009-app-favicon` | **Date**: 2026-11-27

Decisions for [plan.md](./plan.md). The spec left no `[NEEDS CLARIFICATION]`
markers. Clarification deferred only the drawing of the terracotta accent.
These resolve that drawing and how the existing reader serves the mark.

## 1. Static files on the reader, not a new route

**Decision**: Put the icon files in `web/public` and point at them from
`web/index.html`. Do not add a Go handler, a database row, or a chart
change.

**Rationale**: Vite copies `public/` to the root of
`internal/api/webui/dist`. The API serves that root for any non-API path,
and the page policy already allows same-origin images
(`default-src 'self'`). The sign-in page, the library, and an article URL
all return that `index.html`, so one set of link tags covers every page.
Files outside `/assets/` are not marked immutable for a year, so a later
edit of the mark is not stuck behind the hashed-asset cache. `index.html`
stays `no-cache`.

**Alternatives considered**: A Go handler that draws the icon. Rejected
because the picture does not depend on the user or the feed. Putting the
files under `/assets/` with a content hash. Rejected because bookmark and
shortcut clients look up stable names, and a hashed name would change every
build. Editing the untagged placeholder page. Rejected because that page
is the stub used when the reader was not embedded, not the application
people open.

## 2. One SVG drawing, raster copies for the clients that ignore SVG

**Decision**: `favicon.svg` is the drawing. Raster copies of that same
drawing are committed beside it:

| File | Pixels | Used for |
|------|--------|----------|
| `favicon.svg` | scales | The tab, via `rel="icon"` |
| `favicon-32.png` | 32 | Browsers that ignore an SVG icon |
| `favicon.ico` | 32 | The conventional `/favicon.ico` request. The bytes are the PNG |
| `apple-touch-icon.png` | 180 | Home-screen shortcuts that look for this name |
| `icon-192.png` | 192 | The manifest |
| `icon-512.png` | 512 | The manifest, including a maskable use of the same file |

`site.webmanifest` names the site Weir, sets `display` to `browser`, and
sets `theme_color` and `background_color` to the paper color. `index.html`
links the SVG, the 32-pixel PNG, the apple-touch image, and the manifest.
The document title stays Weir.

**Rationale**: A vector stays sharp in a narrow tab and in a large
shortcut, which is the "same mark, not a second logo" rule. Safari's
home-screen icon and several desktop bookmark paths still want a PNG, and
some browsers request `/favicon.ico` even when a link is present. Serving
the PNG bytes at that name answers the request with the mark instead of a
404. `display: browser` keeps a home-screen shortcut on the same reader
pages. A standalone app shell would change how the site opens, which the
spec does not ask for. The paper theme color is the background the reader
already uses, so the chrome around a shortcut matches the page.

**Alternatives considered**: SVG only. Rejected because the apple-touch
icon and `/favicon.ico` would stay generic, so bookmarks and home-screen
shortcuts would miss the spec. A separate maskable picture with extra
padding and a different crop. Rejected because the one drawing already
keeps the letter and the bar inside the center 60%, which is inside the
circle a mask keeps. A real ICO container. Rejected because the clients
that request `/favicon.ico` accept the PNG bytes.

## 3. The accent is a bar under the W

**Decision**: On a 32-unit square, the ground is paper `#f6f1e7` full
bleed. The W is ink `#2c2a26`, drawn as filled shapes, centered. A
terracotta `#c4654a` bar sits under the letter, about as wide as the
letter. The letter and the bar both lie inside the centered 60% of the
square. An ink stroke one unit wide sits on the outer edge so the paper
square is visible on a light tab strip.

**Rationale**: The spec requires the letter in the header's ink, the
page's paper as the ground, and the existing terracotta accent as part of
the mark. A bar under the letter is that accent without recoloring the W
or introducing a symbol. The center 60% is inside both a circular crop and
the maskable safe circle (a centered circle of 80% diameter), so the whole
letter survives. The edge stroke is what makes the paper square readable
against a light tab strip; a dark strip already contrasts with the paper.
The stroke is cropped away by a circle, and the letter remains.

**Alternatives considered**: A terracotta W on paper. Rejected because the
spec requires the letter in the dark ink. The books picture from the
library button. Rejected by the spec. A terracotta square with an ink W.
Rejected because the ground would no longer be the paper. No edge stroke.
Rejected because paper `#f6f1e7` disappears into a white tab strip, which
fails the light-strip requirement.

## 4. The SVG is a picture, not a document

**Decision**: The SVG uses shapes and fills only. No `script`, no
`foreignObject`, no external image, no stylesheet, and no webfont. The W
is outlined in the file so the tab does not depend on a font being
installed.

**Rationale**: A favicon is fetched as an image. External fonts and scripts
do not belong in it, and the page policy would not help a font reference
inside the file. Outlines look the same in the SVG and in the rasters.

**Alternatives considered**: An SVG `<text>` element using the reader's
font. Rejected because favicon rendering often has no page font, so the
letter would not match the raster copies.

## 5. Prove the files, then look at the tab

**Decision**: `web/src/app-icon.test.ts` reads `index.html` and `public/`
from disk. It checks the title, the four links, the manifest name and
colors, the SVG colors and the absence of script, and the PNG width and
height in each file's header. The browser check in the quickstart is the
tab, a new bookmark, and a shortcut. No API test and no cluster test are
required to accept the files.

**Rationale**: The contract is the bytes the browser will request. The
API tests embed the placeholder page unless the release tag is set, so a
Go test would not see these files in the ordinary suite. Vitest already
runs for the reader. PNG width and height sit at a fixed place in the file
header, so the size check needs no image library.

**Alternatives considered**: A Playwright shot of the tab strip. Rejected
because the tab icon is browser chrome, outside the page Playwright
screenshots. Extending the API static-route test. Rejected because that
harness serves the placeholder unless the image was built with the reader
embedded.
