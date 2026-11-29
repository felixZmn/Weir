# Research: Identity Provider Portrait in the Account Menu

**Feature**: `010-idp-user-avatar` | **Date**: 2026-11-29

Decisions for [plan.md](./plan.md). The spec left no `[NEEDS CLARIFICATION]`
markers. The open implementation choices were where the portrait comes from,
how the browser loads it, how the control presents it, and how tests prove the
account-switch and failure behavior.

## 1. Read the portrait from the signed-in profile already in the browser

**Decision**: Use the standard `picture` claim on
`auth.user.profile` from `react-oidc-context` / `oidc-client-ts`. The reader
already requests the `profile` scope in `web/src/auth/provider.tsx` and already
uses the same profile for the account name. Do not add a UserInfo request, an
API field, a database column, or a second profile source.

**Rationale**: The ID token claims are already stored with the signed-in user
and restored on reload. The `profile` scope covers `picture`, so a provider
that supplies a portrait puts it in the same place as the name the menu already
shows. Keeping one source means the portrait cannot disagree with the name.
No backend request, egress, or storage is added. A provider that does not put
`picture` in the ID token is treated as having no portrait, and the existing
generic symbol is the fallback the spec requires.

**Alternatives considered**: Setting `loadUserInfo: true` (adds a request to
the provider on every sign-in and silent renew, with CORS and latency failure
modes, and changes existing auth behavior for one optional claim). Adding
`picture` to `GET /v1/me` (the API never receives the ID token; the access
token may not carry the claim, and a column would store a copy of the URL).
Proxying or caching the image in the API (the API must keep no general
internet egress; it would add storage and a new route for a display-only
value).

## 2. Load the provider's location directly, with a small URL rule

**Decision**: Render an `<img>` whose `src` is the provider's picture location.
Validate it with a small `portraitSrc` helper:

- Return `undefined` when `picture` is not a non-empty string.
- Resolve a relative location against the issuer (`iss`), treating the issuer
  as a directory; use the page origin when `iss` is absent.
- Accept `http:`, `https:`, and `data:image/` locations.
- Reject every other scheme and malformed locations.
- Return the resolved absolute location for http(s); return the original
  `data:image/` string.

The image is decorative (`alt=""`, `aria-hidden="true"`) and carries
`referrerPolicy="no-referrer"`.

**Rationale**: A plain `<img>` needs no CORS, works with the existing
`img-src 'self' data: blob: http: https:` policy, and lets the browser decode
untrusted image bytes in its image sandbox. The API never contacts the image
host, so the process-isolation gate stays intact. The URL rule keeps
`javascript:`, `data:text/html`, `blob:`, `file:`, and malformed values out of
the `src`, and makes the behavior testable. `no-referrer` avoids sending the
reader's URL to the image host.

**Alternatives considered**: `fetch` plus a blob URL (needs CORS, opaque
responses cannot be read, and it is more code for no user value). A backend
proxy (API egress, storage, a new route, and a copy of the image). Accepting
any string and relying on the browser (works for `javascript:` because an
`<img>` does not execute it, but leaves `data:text/html` and malformed values
in the DOM and makes the contract vague).

## 3. Present a 24-pixel circular portrait with a warm backing

**Decision**: Keep the 32×32 account button. Inside it, render a 24×24
circular wrapper with a `#e4dccf` backing and a subtle inset ring. The image
fills the wrapper with `object-fit: cover` and is clipped to the circle. The
existing 16-pixel `UserIcon` is shown only when there is no usable location,
while the image loads, or after an error. When the image loads, the fallback
is removed so a transparent portrait shows the warm backing, not the person
symbol.

**Rationale**: The control keeps its size, position, hover, focus, and
accessible name. The 24-pixel circle is recognizable but leaves the button's
hover area visible. `object-fit: cover` center-crops wide, tall, and
non-square pictures without stretching. The backing keeps a transparent or
very light picture visible against the header, which the spec requires.

**Alternatives considered**: Filling the whole 32-pixel button (loses the
hover background and makes the control visually heavier). A square crop
(less like an account portrait). An initials fallback (out of scope; the spec
keeps the generic person symbol). Keeping the person icon behind the image
(a transparent portrait would show the person through it).

## 4. Reset portrait state by account subject and picture location

**Decision**: Key the inner portrait state by
`` `${profile.sub ?? ''}\0${resolvedSrc ?? ''}` ``. The inner component holds
`failed` and `loaded`; a key change remounts it and resets both. Also treat an
already-complete cached image as loaded by checking
`img.complete && img.naturalWidth > 0` in a ref/effect, in addition to
`onLoad`.

**Rationale**: A stale `loaded` or `failed` flag from account A must not hide
account B's portrait or keep A's picture visible. A key change is the
simplest reset and avoids an effect that renders once with the old state. The
cached-image check prevents a portrait that loads from cache before React
attaches `onLoad` from being stuck in the loading state.

**Alternatives considered**: An effect that resets state when `src` changes
(extra render and a possible one-frame flash of the previous loaded state).
No reset (stale state across account switches). `onLoad` only (cached images
may not fire it in every browser).

## 5. Keep the provider's location as-is

**Decision**: Use the provider's location without appending a cache-busting
query parameter. The next sign-in or session refresh reads the current
profile; a changed location is used then and the portrait state resets. A
provider that keeps the same location and changes the bytes is governed by its
own cache headers.

**Rationale**: Many image locations are signed URLs; adding a query parameter
can invalidate them. Weir does not store or proxy the picture, so it has no
copy to refresh. The provider owns the image location and its cache contract.
Many providers change the location when the picture changes; a provider that
keeps the same location is responsible for its cache headers.

**Alternatives considered**: Appending the token's `iat` or the profile's
`updated_at` (breaks signed URLs and forces a fetch on every refresh). A
`fetch` with `cache: 'no-store'` (needs CORS and cannot be used for an opaque
response). A backend cache (storage, egress, and deletion work for a value
that is only displayed).

## 6. Prove the URL rule and the button in Vitest, the flow in Playwright

**Decision**: Add `account-portrait.test.tsx` for `portraitSrc` and the
portrait states, a small `account-menu.test.tsx` for the button integration,
and `web/e2e/account-avatar.spec.ts` for the real browser flow. Extend
`storeAcceptedUser` in `web/e2e/session-setup.ts` to accept a username and
profile claims, including `picture`, and use a small data URL as the test
portrait. The browser test loops at least 10 consecutive account switches and
opens the menu for the portrait, no-picture, and invalid-picture cases.

**Rationale**: The contract is the browser's rendering of the profile claim.
Vitest covers the URL edge cases, the loading/error states, and the state
reset quickly. Playwright covers the actual Mantine button, the real
`oidc-client-ts` user store, the menu, the header layout at 320 and 1280
pixels, and the page policy. No Go test is needed because no Go code changes
and the API never sees the ID token's `picture` claim.

**Alternatives considered**: Unit tests only (does not prove the button,
menu, layout, or CSP integration). Playwright only (slower and awkward for
URL-scheme edge cases). A Go test of the profile (the API verifier only reads
the access token's `sub` and `email`; the ID token is a browser value).

## 7. Keep the page policy and the accessible name

**Decision**: Do not change the CSP. Keep the button's `aria-label="Account"`
and the account name in the opened menu. The portrait is decorative with
`alt=""` and `aria-hidden="true"`. Do not add upload, choose, edit, or remove
controls.

**Rationale**: The existing `img-src` already permits the provider image and
data URLs, so no new host or directive is needed. The account name is the
control's label; adding alt text with the person's name would duplicate or
override the button's accessible name. The portrait is not a user-editable
profile feature in this spec.

**Alternatives considered**: Adding the issuer host to `img-src` (the issuer
is deployment-time and the policy is static; the existing http/https rule
already covers it). Alt text with the account name (the button already has a
label and the menu shows the name). Changing the policy to `img-src 'self'`
(would break article images).

## 8. No backend, database, or chart change

**Decision**: Change only the reader and its tests. Do not change
`internal/api`, `internal/store`, `db/migrations`, the Helm chart, the CRDs,
OPML, or GReader.

**Rationale**: The portrait is a display of a claim already in the browser.
The API never receives the ID token, the access token may not carry `picture`,
and storing the image or its location would add a copy, retention, and
deletion work for no product value. The constitution's simplicity and
process-isolation gates favor the browser-only path.

**Alternatives considered**: A new `/v1/me` field backed by a user column
(a copy of the provider URL; the API still cannot see the ID token). A
UserInfo call from the API (the API has no general egress and the ID token is
not sent to it). Storing the bytes (retention, deletion, and a new endpoint).
