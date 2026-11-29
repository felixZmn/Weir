---
description: "Task list for the identity provider portrait in the account menu"
---

# Tasks: Identity Provider Portrait in the Account Menu

**Input**: Design documents from `/specs/010-idp-user-avatar/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/ui.md, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md sections 1 and 2, and constitution XIII require them. Write each story's assertions before the code that makes them pass. No Go test is needed: the API never receives the ID token's `picture` claim.

**Organization**: Tasks are grouped by user story. US1 and US3 are both P1, so US3 follows US1 and extends the same portrait component. US2 is P2 and US4 is P3, so they follow the P1 stories. All stories share `web/src/reader/account-portrait.tsx` and `web/src/reader/account-portrait.test.tsx`; do not edit those files in parallel. `web/e2e/account-avatar.spec.ts` is extended in story order and must not be edited in parallel either.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1–US4 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- Reader: `web/src/reader/`
- Browser tests: `web/e2e/`
- Contract: `specs/010-idp-user-avatar/contracts/ui.md`
- No backend, chart, migration, or new package path

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Confirm the portrait source already exists and keep the change inside the reader.

- [x] T001 Read `web/src/auth/provider.tsx` and confirm the existing `openid profile email offline_access` scope and the `auth.user.profile` source used by `web/src/reader/account-menu.tsx`. Confirm `web/package.json`, `web/index.html`, `web/src/auth/`, `internal/`, `db/migrations/`, and `charts/weir/` need no change. Do not add a dependency. The production files for this feature are `web/src/reader/account-portrait.tsx`, `web/src/reader/account-menu.tsx`, and `web/src/reader/shell.css`

**Checkpoint**: The feature is scoped to the reader; no backend or chart task exists

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The URL rule, the browser-test profile override, and the portrait styles that every story uses.

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [x] T002 [P] Extend `web/e2e/session-setup.ts`. Change `issueToken()` to take a `username = 'reader'` argument and send it in the login form. Change `storeAcceptedUser(page, options?)` to accept `{ username?: string; profile?: Record<string, unknown> }`; default `sub` to the username, keep `iss`, `aud`, `exp`, and `iat`, and merge `options.profile` last. Cast the merged profile to `IdTokenClaims` if TypeScript requires it. Existing callers keep the current behavior. This is the only test fixture needed for the provider portrait

- [x] T003 [P] Create `web/src/reader/account-portrait.test.tsx` with `portraitSrc` cases: no profile, no `picture`, non-string, empty and whitespace; `https:`, `http:`, root-relative, path-relative with an issuer with and without a trailing slash, relative with no issuer using the page origin, `data:image/`; and rejection of `javascript:`, `data:text/html`, `blob:`, `file:`, malformed locations, and a relative picture with a malformed issuer. Expect the resolved absolute location for http(s) and the original trimmed string for `data:image/`. Expected to fail before T004, because `portraitSrc` does not exist

- [x] T004 Implement `PortraitProfile` and `portraitSrc(profile)` in `web/src/reader/account-portrait.tsx` to the location rule in `specs/010-idp-user-avatar/data-model.md`: return `undefined` for a non-string or empty picture; try an absolute URL first; resolve a relative picture against the issuer treated as a directory, or against the page origin when the issuer is absent; accept only `http:`, `https:`, and `data:image/`; return the resolved absolute location for http(s) and the original trimmed string for `data:image/`; reject every other scheme and malformed value. Do not render the component yet

- [x] T005 [P] Add `.account-portrait`, `.account-portrait[data-portrait-state='fallback']`, `.account-portrait::after`, and `.account-portrait-image` to `web/src/reader/shell.css`. The wrapper is 24×24, `border-radius: 50%`, warm `#e4dccf` backing, `overflow: hidden`, and a subtle inset ring drawn by `::after` so the ring stays above the picture; give the pseudo-element `content: ''`, `position: absolute`, `inset: 0`, `border-radius: inherit`, `box-shadow: inset 0 0 0 1px` in a low-contrast ink, and `pointer-events: none`. The fallback state removes the backing and ring. The image is `position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; border-radius: 50%`. `.account-portrait-image` is `visibility: hidden`. `.account-portrait[data-portrait-state='image'] .account-portrait-image` is `visibility: visible`. The image remains in the DOM during `loading` so the browser can fire `load` and `error`. Do not use `display: none`. Keep `.icon-button` at 32×32 and `.account-button` in place

**Checkpoint**: `portraitSrc` tests pass; `storeAcceptedUser` accepts a profile override; the portrait classes exist

---

## Phase 3: User Story 1 — Recognize the signed-in account at a glance (Priority: P1) 🎯 MVP

**Goal**: A signed-in account with a provider portrait sees that portrait in the header account button, with the existing menu and layout unchanged.

**Independent Test**: Sign in with an account whose profile has a `picture`. The header account button shows that picture, not the generic symbol, on the library, in an open article, and after a reload that restores the session. The button still opens the menu with the account name, Import OPML, Export OPML, and Sign out. At 1280 and 320 pixels the button stays 32×32 and the header does not overflow. No `securitypolicyviolation` is recorded.

### Tests for User Story 1

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T006 [P] [US1] Extend `web/src/reader/account-portrait.test.tsx` with the portrait happy path. Render `<AccountPortrait profile={{ sub: 'a', picture: 'https://idp.example/a.png' }} />`. Expect `data-portrait-state="loading"`, an `img.account-portrait-image` with that `src`, `alt=""`, `aria-hidden="true"`, and `referrerpolicy="no-referrer"`, and a generic `svg` while loading. While the state is `loading`, the image's computed visibility is `hidden`. Fire `load` on the image; expect `data-portrait-state="image"`, no `svg`, and computed visibility `visible`. Expected to fail before T008, because `AccountPortrait` does not exist

- [x] T007 [P] [US1] Create `web/src/reader/account-menu.test.tsx`. Mock `react-oidc-context` `useAuth` to return a user with `profile: { sub: 'a', picture: 'https://idp.example/a.png' }`, and mock `../auth/provider` `useUserManager` with a stub manager (`metadataService.getMetadata`, `signoutRedirect`, `removeUser`). Render `AccountMenu` inside `MantineProvider` and `QueryClientProvider`; stub `matchMedia` as in `web/src/reader/icon-surfaces.test.tsx` and `ResizeObserver` if Mantine requires it. Expect the button named `Account` to contain the `img.account-portrait-image` with that `src`, and expect the button's generic `svg` to disappear after `load`. Leave the dropdown interaction to the Playwright test. Expected to fail before T009

- [x] T010 [P] [US1] Create `web/e2e/account-avatar.spec.ts` with the US1 browser checks. Add the `securitypolicyviolation` collector with `page.addInitScript` before the first navigation. Use `storeAcceptedUser(page, { username: 'reader-a', profile: { preferred_username: 'reader-a', picture: portraitA } })`, where `portraitA` is a small `data:image/svg+xml;base64` image built in the spec file. With All articles visible, expect `img.account-portrait-image` with `src` `portraitA` and `data-portrait-state="image"`; the wrapper is 24×24; the image has computed `object-fit: cover` and a circular radius (50% or 12px); the wrapper background is `rgb(228, 220, 207)`. Open the account menu and expect `reader-a`, `Import OPML`, `Export OPML`, and `Sign out`. Focus the account button with Tab and press Enter; the menu opens and shows the account name, and the button's accessible name is still `Account`. Reload and expect the portrait again. Then create a feed and seed one item the same way as `web/e2e/actions.spec.ts` (`seedItem`), reload, and open that item. Expect the URL to match `article=` and the header image `src` to still be `portraitA`. At 1280 and 320 pixels, expect the account button 32×32 and no horizontal overflow. Confirm the document icon link still names `/favicon.svg` and that no `.account-portrait` appears outside `.account-button`. Expect no recorded violations. Add a second case whose `picture` is `https://idp.example/a.png`. Before the first navigation, `page.route` that URL and fulfill it with a 1×1 PNG (`image/png`). Expect `img.account-portrait-image` with that `src`, `data-portrait-state="image"`, and no `securitypolicyviolation`. Keep the `data:image/` case for the crop, backing, menu, keyboard, article, and viewport checks. Expected to fail before T008 and T009

### Implementation for User Story 1

- [x] T008 [US1] Implement `AccountPortrait` in `web/src/reader/account-portrait.tsx`. Compute `src = portraitSrc(profile)`; return a `.account-portrait` wrapper with `data-portrait-state` of `fallback` when there is no source, `loading` while the image has not loaded, and `image` after `onLoad`. Render the existing `UserIcon` (weight `regular`, `aria-hidden`) while the state is not `image`, and an `img.account-portrait-image` with `src`, `alt=""`, `aria-hidden="true"`, and `referrerPolicy="no-referrer"` when a source exists and the state is not `fallback`. Leave the `img` mounted for `loading` so `onLoad` and `onError` can run, and leave it hidden until the state is `image`. Removing it on `fallback` stays with T016. Do not add error handling or account-key reset yet; T013 and T016 add them. Keep the no-picture fallback so the account button never becomes empty

- [x] T009 [US1] In `web/src/reader/account-menu.tsx`, replace the `<UserIcon ... />` inside the `button` with `<AccountPortrait profile={auth.user?.profile} />`; remove the now-unused `UserIcon` import and add the `AccountPortrait` import. Keep `className="icon-button account-button"`, `aria-label="Account"`, and every menu entry and handler unchanged

**Checkpoint**: US1 works on its own. Accounts without a picture still show the existing person symbol

---

## Phase 4: User Story 3 — Never show the wrong account's portrait (Priority: P1)

**Goal**: A change of account or picture resets the portrait; a previous account's picture never appears for the current account, and the sign-in page has no portrait.

**Independent Test**: Sign in as A with a portrait, then B with a different portrait. The account button shows B's portrait immediately, never A's. Repeat at least 10 times. Clear the session; the sign-in page shows no account button or portrait.

### Tests for User Story 3

- [x] T011 [P] [US3] Extend `web/src/reader/account-portrait.test.tsx` with the state-reset cases. Render A, fire `load`, then rerender with B (different `sub` and `picture`). Expect B's `src`, `data-portrait-state="loading"` (not the old `image`), no A `src`, and no A image. Rerender from B to a profile with no picture; expect `fallback`, a generic `svg`, and no `img`. Also extend `web/src/reader/account-menu.test.tsx`. Rerender the mocked `useAuth` user from subject A and picture A to subject B and picture B without unmounting `AccountMenu`. Expect B's `src` and no A `src`. Do not add a storage listener. Expected to fail before T013, because the portrait state is not keyed

- [x] T012 [P] [US3] Extend `web/e2e/account-avatar.spec.ts` with the account-switch flow. Loop at least 10 times with `storeAcceptedUser`, alternating two usernames, subjects, and `portraitA`/`portraitB` (both small `data:image/svg+xml;base64` images). After each store and reload, expect exactly one `img.account-portrait-image` with the current `src` and no earlier `src` in the DOM. Give this test enough time for the repeated reloads (for example `test.setTimeout(120_000)`). Then clear localStorage, reload, and expect the `Sign in` button and no account button or portrait. Expected to fail before T013 for the switch assertions; the no-user check may already pass

### Implementation for User Story 3

- [x] T013 [US3] In `web/src/reader/account-portrait.tsx`, key the inner portrait view by `` `${profile?.sub ?? ''}\0${src ?? ''}` ``. A change of subject or resolved picture remounts the view and resets `loading`/`image`/`fallback`; the old state and image are discarded. Do not store the portrait or key in localStorage. The existing `Gate` already unmounts `AccountMenu` on sign-out; do not render a portrait anywhere outside the account button

**Checkpoint**: The 10-switch browser loop and the rerender unit test pass; no stale portrait remains

---

## Phase 5: User Story 2 — Stay recognizable when no portrait is available (Priority: P2)

**Goal**: Missing, slow, or broken portraits show the existing generic person symbol, never a broken image or an empty control, and the menu stays usable.

**Independent Test**: Sign in without a picture and with an invalid picture. Both show the generic symbol, no broken-image indicator, and the menu opens with its existing entries. A slow picture leaves the button usable while it loads.

### Tests for User Story 2

- [x] T014 [P] [US2] Extend `web/src/reader/account-portrait.test.tsx` with the fallback cases. No picture, empty, and whitespace show `data-portrait-state="fallback"`, a generic `svg`, and no `img`. Fire `error` on a loading image; expect `fallback`, the `img` removed, and the `svg` present. Keep the `svg` while the image is loading. Treat a cached image as loaded by stubbing `HTMLImageElement.prototype.complete` to `true` and `naturalWidth` to a positive number before render; expect `image` without a `load` event, then restore the prototype. Expected to fail before T016 for the error and cached cases

- [x] T015 [P] [US2] Extend `web/e2e/account-avatar.spec.ts` with the no-picture and invalid-picture profiles. Use `storeAcceptedUser` with `preferred_username: 'reader-none'` and no `picture`, then with `preferred_username: 'reader-broken'` and `picture: 'data:image/png;base64,AAAA'`. For both, expect a generic `svg` in `.account-button`, no `img.account-portrait-image`, no broken image, and the account menu still opens with `reader-none`/`reader-broken`, `Import OPML`, `Export OPML`, and `Sign out`. Expected to fail before T016 for the invalid picture; the no-picture case may already pass

### Implementation for User Story 2

- [x] T016 [US2] In `web/src/reader/account-portrait.tsx`, add the fallback handling. `onError` sets `fallback` and removes the `img`; a missing source starts in `fallback`. In an effect with a ref, treat `img.complete && img.naturalWidth > 0` as `image` and `img.complete && img.naturalWidth === 0` as `fallback`, so a cached image or a cached failure settles without waiting for an event. Keep the `UserIcon` visible while loading and keep the menu usable. Never leave a broken image in the DOM

**Checkpoint**: Missing and invalid pictures show the generic symbol; the menu works in every state

---

## Phase 6: User Story 4 — Reflect a changed provider portrait (Priority: P3)

**Goal**: A portrait whose location changed, or a portrait removed at the provider, is shown after the next sign-in or session refresh. A session refresh is a new sign-in or a reload that restores the stored profile. No live update is added. An unchanged location follows the browser cache.

**Independent Test**: Store a profile with picture A, then the same subject with a different picture string B; the account button shows B's portrait. Store the same subject without a picture; the account button shows the generic symbol.

### Tests for User Story 4

- [x] T017 [P] [US4] Extend `web/src/reader/account-portrait.test.tsx` with the changed-profile cases. Keep the same `sub`; rerender from picture A to picture B and expect B's `src`, `loading` then `image`, and no A image. Rerender from picture B to no picture and expect `fallback`, the generic `svg`, and no `img`. These are regression checks for the key in T013 and the fallback in T016; they may pass immediately. If they fail, T019 fixes the state logic

- [x] T018 [P] [US4] Extend `web/e2e/account-avatar.spec.ts` with the same-subject change. `storeAcceptedUser` with subject `reader-a` and `portraitA`, then with the same subject and `portraitB`; expect B and no A. Use a different picture string for B. Do not assert that new bytes at the same URL replace a cached image. Then store the same subject without `picture`; expect the generic `svg` and no image. Do not wait for a live update while the page stays open; the next sign-in or session refresh is the contract. A session refresh is a new sign-in or a reload that restores the stored profile. These checks may pass after T013 and T016; if not, T019 fixes them

### Implementation for User Story 4

- [x] T019 [US4] Confirm `AccountPortrait` derives `src` from the current `profile` on every render and does not memoize an earlier picture. The key in T013 is the only reset. Do not add polling, a timer, a fetch, a cache-busting query parameter, or a new storage key. If T017 or T018 fails, adjust only `web/src/reader/account-portrait.tsx` so the current profile wins

**Checkpoint**: A changed or removed picture is reflected on the next sign-in or session refresh; no live-update machinery exists

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Confirm the reader build, the browser suite, and the scope. T023 is a later manual release check and is not part of this gate.

- [x] T020 Run `npm test` in `web/` and confirm `account-portrait.test.tsx` and `account-menu.test.tsx` pass with the rest of the reader tests

- [ ] T021 Run `npm run build` in `web/` and confirm the reader build succeeds. No new asset, route, CSP entry, or chart value is needed; the existing `img-src 'self' data: blob: http: https:` policy covers the portrait

- [ ] T022 Run `make web-e2e` from the repository root and confirm `web/e2e/account-avatar.spec.ts` and the existing browser specs pass. If the full stack is already running, `npx playwright test e2e/account-avatar.spec.ts` in `web/` is the focused check

- [ ] T023 Manual release check, after the feature is implemented. Perform section 3 of `specs/010-idp-user-avatar/quickstart.md`. This task does not block T020, T021, T022, or T024

- [x] T024 Review the final diff against the scope: no changes to `internal/`, `db/migrations/`, `charts/weir/`, `web/package.json`, `web/index.html`, `web/src/auth/`, or the CSP; no portrait upload, choose, edit, proxy, or storage; no cache-busting parameter; the menu entries, application icon, feed icons, and article images are unchanged. The only production files are `web/src/reader/account-portrait.tsx`, `web/src/reader/account-menu.tsx`, and `web/src/reader/shell.css`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup. Blocks every user story
- **User Story 1 (Phase 3)**: Depends on Foundational. No dependency on US2, US3, or US4
- **User Story 3 (Phase 4)**: Depends on US1 for the portrait component and its test file
- **User Story 2 (Phase 5)**: Depends on US1 and US3 for the component state and test file
- **User Story 4 (Phase 6)**: Depends on US2 and US3 for the fallback and key behavior
- **Polish (Phase 7)**: Depends on all desired stories. The implementation gate is T020, T021, T022, and T024. T023 is a manual release check and does not block them

### User Story Dependencies

- **User Story 1 (P1)**: First increment. Adds the portrait, the button wiring, and the US1 browser checks
- **User Story 3 (P1)**: Adds the account/picture key so a previous portrait cannot survive a switch. Also P1, so treat it as part of the safe MVP
- **User Story 2 (P2)**: Adds error and cached-image handling. The no-picture fallback already exists from US1; this story hardens the broken and slow cases
- **User Story 4 (P3)**: Verifies the same-subject change and removal through the key from US3 and the fallback from US2. No new production behavior is expected

### Within Each User Story

- Tests are written first and fail for the reason named in the task
- US1: T006, T007, and T010 before T008; T008 before T009
- US3: T011 and T012 before T013
- US2: T014 and T015 before T016
- US4: T017 and T018 before T019
- Do not edit `web/src/reader/account-portrait.tsx`, `web/src/reader/account-portrait.test.tsx`, or `web/e2e/account-avatar.spec.ts` in parallel

### Parallel Opportunities

- T002, T003, and T005 are different files and can run together
- T006, T007, and T010 are different test files and can run together after T002, T003, and T005
- T011 and T012 can run together after US1. T011 also extends `account-menu.test.tsx`; T012 is the only editor of the browser spec in that phase
- T014 and T015 are different test files and can run together after US3
- T017 and T018 are different test files and can run together after US2
- T004 depends on T003; T008 depends on T004, T005, T006, T007, and T010; T009 depends on T008; T013 depends on T008 and T011; T016 depends on T013 and T014; T019 depends on T017 and T018

---

## Parallel Example: User Story 1

```bash
# After T002, T003, and T005 are complete, write the three tests together:
Task: "T006 Extend web/src/reader/account-portrait.test.tsx with the portrait happy path"
Task: "T007 Create web/src/reader/account-menu.test.tsx with the button integration"
Task: "T010 Create web/e2e/account-avatar.spec.ts with the US1 browser checks"

# Then implement in order:
Task: "T008 Implement AccountPortrait in web/src/reader/account-portrait.tsx"
Task: "T009 Wire AccountPortrait into web/src/reader/account-menu.tsx"
```

## Parallel Example: User Story 3

```bash
# After US1 is complete, write the two tests together:
Task: "T011 Extend the portrait and account-menu tests with the state-reset cases"
Task: "T012 Extend web/e2e/account-avatar.spec.ts with the 10-switch flow"

# Then add the key:
Task: "T013 Key the portrait view by subject and picture in web/src/reader/account-portrait.tsx"
```

## Parallel Example: User Story 2

```bash
# After US3 is complete, write the two tests together:
Task: "T014 Extend web/src/reader/account-portrait.test.tsx with the fallback cases"
Task: "T015 Extend web/e2e/account-avatar.spec.ts with the no-picture and invalid-picture profiles"

# Then add error and cached-image handling:
Task: "T016 Add fallback handling in web/src/reader/account-portrait.tsx"
```

## Parallel Example: User Story 4

```bash
# After US2 is complete, write the two tests together:
Task: "T017 Extend web/src/reader/account-portrait.test.tsx with the changed-profile cases"
Task: "T018 Extend web/e2e/account-avatar.spec.ts with the same-subject change"

# Then confirm no live-update code is needed:
Task: "T019 Confirm the current profile wins and no polling or cache-busting was added"
```

---

## Implementation Strategy

### MVP First (User Story 1, with User Story 3 before multi-user rollout)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1
4. Complete Phase 4: User Story 3
5. **STOP and VALIDATE**: Use the quickstart to check the portrait, the menu, the layout, and at least 10 account switches. US1 and US3 are both P1; a stale portrait is worse than no portrait, so treat both as the safe MVP

### Incremental Delivery

1. Setup + Foundational → the URL rule, the profile fixture, and the portrait styles
2. User Story 1 → the portrait appears (smallest demo)
3. User Story 3 → account switches cannot show a stale portrait (safe MVP)
4. User Story 2 → missing and broken pictures show the generic symbol
5. User Story 4 → changed and removed pictures are reflected on the next sign-in or session refresh
6. Polish → unit tests, build, browser suite, and scope review. The usability check is a later manual release check

### Parallel Team Strategy

One implementer should own `web/src/reader/account-portrait.tsx`, `web/src/reader/account-portrait.test.tsx`, and `web/e2e/account-avatar.spec.ts` because every story edits them. A second implementer can prepare T002 and T005 while the first writes T003. After US1, one implementer can write the US3 unit test while another extends the browser spec, but the component edit in T013 stays single-owner.

---

## Notes

- [P] tasks = different files, no unfinished dependency
- [US1], [US3], [US2], and [US4] map to spec.md; US3 precedes US2 because it is P1
- Do not add a Go handler, API field, database column, CRD field, chart value, or package
- The browser loads the provider image directly; the API does not fetch, proxy, or store it
- The portrait is decorative; the account button keeps `aria-label="Account"` and the menu keeps the account name
- No cache-busting parameter; signed image locations must remain valid
- Commit after each task or logical group
