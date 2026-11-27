# Data Model: Application Favicon

**Feature**: `009-app-favicon` | **Date**: 2026-11-27

There is no stored record. The application mark is a build artifact. It is
not a feed icon, not a row, and not a custom resource.

## Application mark

One square picture shared by every visitor.

| Field | Value |
|-------|--------|
| Letter | W, filled, ink `#2c2a26` |
| Ground | Paper `#f6f1e7`, full bleed to the canvas edge |
| Accent | Terracotta `#c4654a` bar under the letter, about the letter's width |
| Edge | Ink stroke, one unit on a 32-unit canvas, on the outer edge |
| Safe area | The letter and the bar lie inside the centered 60% of the square |
| Identity | The same drawing at every size. No per-person and no per-feed variant |

The colors are the ones already used by the reader page: the paper
background, the header ink, and the terracotta emphasis.

## Files

| Path | Role |
|------|------|
| `web/public/favicon.svg` | The drawing. Source for the rasters |
| `web/public/favicon-32.png` | 32×32 raster |
| `web/public/favicon.ico` | Those same 32×32 PNG bytes at the conventional name |
| `web/public/apple-touch-icon.png` | 180×180 raster |
| `web/public/icon-192.png` | 192×192 raster |
| `web/public/icon-512.png` | 512×512 raster |
| `web/public/site.webmanifest` | Site name Weir and the two manifest icons |

`web/index.html` links the SVG, the 32-pixel PNG, the apple-touch image,
and the manifest. The title stays Weir.

## Validation

- The SVG contains paper, ink, and terracotta, and contains no `script`,
  `foreignObject`, or external URL.
- Each PNG's header reports the width and height in the table above.
- `favicon.ico` is byte-for-byte the 32-pixel PNG.
- The manifest `name` and `short_name` are Weir. `display` is `browser`.
  `theme_color` and `background_color` are `#f6f1e7`. The 512 icon is
  listed for both ordinary and maskable use.

## State

No lifecycle inside the product. A browser may keep a previous generic
icon on a bookmark or shortcut it saved before these files existed, until
that browser refreshes the saved icon. A newly opened tab and a newly
created bookmark use the files above.

Removing the mark means removing these files and the links. Nothing in
Postgres or the control plane has to be cleaned up.
