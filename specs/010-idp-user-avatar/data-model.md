# Data Model: Identity Provider Portrait in the Account Menu

**Feature**: `010-idp-user-avatar` | **Date**: 2026-11-29

There is no stored record. The portrait is a display of the standard profile
already in the signed-in browser session. No table, CRD, chart value, or new
localStorage key is added.

## Account portrait

| Field | Value |
|-------|-------|
| Source | The `picture` claim in the signed-in profile (`auth.user.profile`) |
| Type | Optional string; a location for an image file |
| Owner | Exactly one signed-in account (`sub`) |
| Stored by Weir | No. The OIDC user store already keeps the profile in localStorage |
| Displayed | A 24-pixel circular crop inside the 32-pixel account button |
| Fallback | The existing generic `UserIcon` |
| Update | The next sign-in or reload of the stored profile. An unchanged location follows the browser cache |

The portrait is never uploaded, chosen, or edited in Weir. The browser loads
it directly from the provider; the API does not fetch, proxy, or store it.

## Display state

| State | Condition | What the control shows |
|-------|-----------|------------------------|
| `fallback` | No usable `picture` claim, or the image failed | The generic person symbol; no image element |
| `loading` | A usable location exists and the image has not loaded | The generic person symbol. The `img` is in the DOM and is not visible |
| `image` | The image loaded | The portrait, center-cropped, over the warm backing; the generic symbol is removed |

The state is keyed by the account subject and the resolved picture location.
A change to either remounts the portrait and resets the state; a previous
account's picture is never shown for the current account.

## Location rule

`portraitSrc(profile)`:

- Returns `undefined` when `picture` is not a non-empty string.
- Resolves a relative location against the issuer (`iss`), treating the issuer
  as a directory; uses the page origin when `iss` is absent.
- Accepts `http:`, `https:`, and `data:image/` locations.
- Rejects every other scheme and malformed locations.
- Returns the resolved absolute location for http(s); returns the original
  `data:image/` string.

## Lifecycle

1. **Sign-in**: the provider's profile is stored with the user. The button
   renders `loading` when a usable picture exists, otherwise `fallback`.
2. **Image load**: the state becomes `image`. The fallback is removed, so a
   transparent portrait shows the warm backing rather than the person symbol.
3. **Image error**: the state becomes `fallback`. The broken image is removed
   and never shown.
4. **Account switch or picture change**: the key changes. The new portrait
   starts in `loading` or `fallback`; the old portrait is gone.
5. **Sign-out**: the reader's `Gate` unmounts the shell and the account button.
   No portrait remains on the sign-in page.

## Validation

- The picture location is only assigned to an `<img src>`; it is never used as
  HTML, a link target, or a CSS `url()`.
- The image is decorative (`alt=""`, `aria-hidden="true"`). The button keeps
  `aria-label="Account"` and the menu keeps the account name.
- The browser loads the image; the API does not fetch, proxy, or store it.
- No new database column, CRD field, chart value, or localStorage key.
