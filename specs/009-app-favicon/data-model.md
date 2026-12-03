# Data Model: Application Favicon

**Feature**: `009-app-favicon` | **Date**: 2026-11-27

There is no stored record. The application mark is a build artifact. It is
not a feed icon, not a row, and not a custom resource.

## Application mark

One square picture shared by every visitor.

| Field | Value |
|-------|--------|
| Ground | Paper `#f6f1e7`, full bleed to the canvas edge |
| Headline | Short ink `#2c2a26` bar at the top of the page |
| Accent | Short terracotta `#c4654a` rule under the headline |
| Body | Four lines in `#5c564e`, the last one shorter |
| Edge | No frame |
| Identity | The same drawing at every size. No per-person and no per-feed variant |

The colors are the ones already used by the reader page: the paper
background, the header ink, the quieter body text, and the terracotta
emphasis. The terracotta is a short rule, the way the reader uses it as
an accent.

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
