# Quickstart: Identity Provider Portrait in the Account Menu

**Feature**: `010-idp-user-avatar` | **Date**: 2026-11-29

Prove the account button shows the provider portrait, falls back safely, and
never keeps a previous account's picture. The display contract is
[contracts/ui.md](./contracts/ui.md). The states and location rule are
[data-model.md](./data-model.md).

## Prerequisites

- Node 22 and the existing `web/` dependencies (`npm ci`).
- For the browser check: Docker and the existing `make web-e2e` stack
  (mock OIDC, Postgres, API, Playwright).

## 1. Unit checks

From `web/`:

```sh
npm test
```

The portrait tests expect:

| Check | Expect |
|-------|--------|
| No picture, empty, or whitespace | No image; generic person symbol |
| `https:`, `http:`, relative with issuer, `data:image/` | A usable location |
| `javascript:`, `data:text/html`, `blob:`, malformed | No image; generic symbol |
| Load event | `data-portrait-state="image"`; fallback removed |
| Error event | `data-portrait-state="fallback"`; image removed |
| New account or picture | New `src`; state resets; the old `src` is gone |
| Account button | `aria-label="Account"`; the image is decorative |

## 2. Browser check

From the repository root:

```sh
make web-e2e
```

The `account-avatar.spec.ts` test uses `storeAcceptedUser` with a profile
override to simulate the provider claim. It expects:

1. A stored user with a `picture` shows `img.account-portrait-image` with that
   location and `data-portrait-state="image"`.
2. A user without a picture shows the generic person symbol and no image.
3. A picture with invalid bytes shows the generic symbol and no broken image.
4. At least 10 consecutive account switches, alternating pictures, always show
   only the current picture; no earlier picture remains.
5. The account menu opens and shows the name, Import OPML, Export OPML, and
   Sign out with a portrait, without a picture, and with an invalid picture.
6. At 1280 and 320 pixels wide, the account button stays 32×32 and the header
   does not overflow or shift.
7. The page policy records no `securitypolicyviolation` events.

The mock issuer's default login does not include a portrait; the test's
profile override is the same shape the browser stores after sign-in. For a
manual check, use an IdP account whose `picture` claim is populated, or run the
Playwright test with `--headed`.

## 3. Manual release check

This check is not part of implementation and does not gate the unit, build, or
browser tasks.

With at least 10 signed-in people whose ID token includes a portrait, ask each
to identify the signed-in account from the account button alone. At least 9
should do so without opening the menu or reading the account name.

## 4. No backend check

There is no new API route, database table, migration, CRD field, chart value,
or RBAC rule. `go test ./...` and the existing API tests are unchanged.
