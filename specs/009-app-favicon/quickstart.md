# Quickstart: Application Favicon

**Feature**: `009-app-favicon` | **Date**: 2026-11-27

Prove the reader ships one application mark and that a browser shows it.
Nothing here needs a cluster, a database, or a signed-in session.

Contracts: [ui.md](./contracts/ui.md). The files are
[data-model.md](./data-model.md).

## Prerequisites

- `npm test` in `web/`

## 1. File contract

`web/src/app-icon.test.ts` reads the source files and expects:

| Check | Expect |
|-------|--------|
| `web/index.html` title | Weir |
| Icon links | `/favicon.svg`, `/favicon-32.png`, `/apple-touch-icon.png`, `/site.webmanifest` |
| SVG colors | `#f6f1e7`, `#2c2a26`, and `#c4654a` are present |
| SVG contents | No `script`, no `foreignObject`, no `http:` or `https:` reference |
| Manifest | `name` and `short_name` are Weir, `display` is `browser`, both colors are `#f6f1e7`, and the 192 and 512 icons are listed with the 512 also maskable |
| PNG headers | 32, 180, 192, and 512 for the four PNG files |
| `favicon.ico` | Byte-for-byte equal to `favicon-32.png` |

`npm test` runs this with the rest of the reader tests.

## 2. The built reader serves the mark

From `web/`, `npm run build`. Then, with the API built so that it embeds
`internal/api/webui/dist` (`GOFLAGS=-tags=weirweb`), request:

| Path | Expect |
|------|--------|
| `/` | HTML whose title is Weir and whose head links the four files above |
| `/favicon.svg` | The SVG, not the HTML document |
| `/favicon.ico` | The same bytes as the 32-pixel PNG |
| `/site.webmanifest` | The manifest JSON |

A request for `/v1/articles` is still JSON `401`, not the HTML document.

## 3. Browser

Open the sign-in page, the library, and one article as three tabs beside
other sites.

- Each Weir tab shows the article mark on warm paper, and the title Weir.
- The open article's tab does not show that feed's picture.
- A bookmark saved from the sign-in page and one saved from the article
  show that same icon and the name Weir.
- Adding the site to a home screen or pinning it shows the same mark, and
  a rounded crop still contains the headline, the rule, and the lines.
- The header still reads Weir, and the library control is still the books
  picture.

A bookmark saved before this change may keep its old icon until the
browser refreshes it.
