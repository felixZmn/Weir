# UI Contract: Account Portrait

**Feature**: `010-idp-user-avatar`

The source, display states, and location rule are in
[data-model.md](../data-model.md).

## Where the portrait appears

| Place | With a usable provider picture | Without one, while loading, or on error |
|-------|-------------------------------|------------------------------------------|
| Header account button, wide/medium/narrow | The provider portrait, 24-pixel circular crop | The existing generic person symbol |
| Account menu contents | Unchanged: name, Import OPML, Export OPML, Sign out | Unchanged |

The portrait is only in the account button. The application icon, feed icons,
article images, and the sign-in page are unchanged.

## Display

- The account button stays 32×32 pixels, in the same header position, with the
  same hover, focus, and `aria-label="Account"`.
- The portrait sits in a 24-pixel circle, centered in the button, with a warm
  `#e4dccf` backing and a subtle inset ring.
- The picture is center-cropped with `object-fit: cover`; it is not stretched
  or squashed.
- A transparent or light picture shows the warm backing, not the generic
  person symbol.
- The image is decorative: `alt=""` and `aria-hidden="true"`.
- The account name in the opened menu is unchanged.

## States

| `data-portrait-state` | Condition | DOM |
|-----------------------|-----------|-----|
| `fallback` | No usable picture, or the image failed | Generic `svg`; no `img` |
| `loading` | Usable picture, not loaded | Generic `svg`; `img.account-portrait-image` present and not visible |
| `image` | Picture loaded | `img.account-portrait-image`; generic `svg` removed |

The `img` has `referrerpolicy="no-referrer"`.

## Source and update

The portrait comes from the standard `picture` claim in the signed-in profile
already used for the account name. It is not uploaded, chosen, proxied, or
stored by Weir. The browser loads it directly from the provider.

The next sign-in or session refresh uses the current profile. A session refresh
is a new sign-in or a reload that restores the stored profile. A changed
location is reflected then; a changed image at the same location is governed by
the provider's cache headers.

## Page policy

The existing `img-src 'self' data: blob: http: https:` policy is unchanged.
The portrait does not require a new host or directive. A data URL is allowed
for tests and for providers that embed small pictures.

## Accessibility

The account button's accessible name stays `Account`; the portrait is
decorative and never becomes the label. The opened menu still shows the
account name. The control remains reachable and operable by keyboard with the
same focus ring.
