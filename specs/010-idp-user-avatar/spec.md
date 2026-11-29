# Feature Specification: Identity Provider Portrait in the Account Menu

**Feature Branch**: `010-idp-user-avatar`

**Created**: 2026-11-29

**Status**: Draft

**Input**: User description: "as a user when i log in i want to see the image my IDP provides as an icon for the user menu, so that i know with one quick look that i logged in with the correct account."

## User Scenarios & Testing *(mandatory)*

Today the account button in the reader's header always shows the same generic person symbol. Once signed in, a person has no visible cue in the header that they used the intended account—every account looks identical. This feature shows the portrait the identity provider already publishes for the signed-in account in place of that generic symbol, so the account can be recognized at a glance without opening the menu or reading a name.

The portrait is the account's own picture from the identity provider. Weir does not create, upload, or choose it. Accounts whose provider has no portrait keep the current generic symbol.

### User Story 1 - Recognize the signed-in account at a glance (Priority: P1)

A person signs in with their identity provider and lands in the reader. The account button in the header shows the portrait the provider holds for that account, cropped cleanly to the account button, instead of the generic person symbol. The person recognizes their own face or chosen image and knows immediately that they signed in with the right account.

**Why this priority**: This is the entire request. Without the portrait on the account button, there is no quick visual confirmation of the account.

**Independent Test**: Sign in with an account whose provider publishes a portrait. Confirm the header account button shows that portrait, not the generic symbol, on the library, in an open article, and after a page reload that restores the session. Confirm the account button still opens the account menu with the same name, import, export, and sign-out entries.

**Acceptance Scenarios**:

1. **Given** a signed-in account whose identity provider publishes a portrait, **When** the reader appears, **Then** the account button shows that portrait instead of the generic person symbol.
2. **Given** the account button is showing a portrait, **When** the person opens the account menu, **Then** the menu still shows the signed-in account name and the existing import, export, and sign-out entries, and still works as before.
3. **Given** a signed-in session restored after a page reload or a return to the reader later, **When** the reader appears, **Then** the account button shows the same account's portrait without the person signing in again.
4. **Given** the reader is shown on a narrow screen and separately on a wide screen, **When** the account button is visible, **Then** the portrait is fully contained in the account button at both sizes, the account button keeps its current size and position, and no other header content is pushed or overlapped.
5. **Given** a portrait that is much wider than it is tall, much taller than it is wide, or has a transparent or very light background, **When** the account button shows it, **Then** the picture fills the account button without stretching or distortion, and the account button remains visibly bounded against the header background.
6. **Given** a signed-in account showing a portrait, **When** the person looks at the browser tab, a feed's icon, or an article, **Then** the application icon and feed icons are unchanged; the portrait appears only in the account button.

---

### User Story 2 - Stay recognizable when no portrait is available (Priority: P2)

Some accounts have no portrait, and some portraits cannot be loaded. In either case the account button must remain usable and recognizable as the account menu. The person sees the existing generic person symbol rather than an empty box, a broken-image mark, or a flash of someone else's picture.

**Why this priority**: The feature must not make the account menu worse for people whose provider does not supply an image. A broken or missing image would undermine trust in the account indicator.

**Independent Test**: Sign in with an account whose provider publishes no portrait; confirm the account button shows the generic person symbol and opens the menu normally. Repeat with a portrait that cannot be loaded (for example, an unreachable image location) and confirm the same fallback, with no broken-image indicator and no delay in opening the menu.

**Acceptance Scenarios**:

1. **Given** a signed-in account with no portrait from the provider, **When** the reader appears, **Then** the account button shows the existing generic person symbol and the menu works normally.
2. **Given** a signed-in account whose portrait cannot be loaded, **When** the reader appears, **Then** the account button shows the generic person symbol, never a broken-image indicator or an empty account button.
3. **Given** a portrait that loads slowly, **When** the reader first appears, **Then** the account button is usable immediately and settles on the portrait or the generic symbol without changing the header layout.
4. **Given** an account with no portrait, **When** the person opens the account menu, **Then** the menu shows the same account name and entries as for an account with a portrait.

---

### User Story 3 - Never show the wrong account's portrait (Priority: P1)

More than one person may use the same browser. After one account signs out and another signs in, the account button must show only the new account's portrait. The previous account's portrait must not linger, and the sign-in page must not display an account portrait at all.

**Why this priority**: The feature exists to confirm identity. Showing a stale portrait would actively mislead the person about which account is signed in, which is worse than the generic symbol.

**Independent Test**: Sign in as account A with a portrait, sign out, then sign in as account B with a different portrait. Confirm the account button shows B's portrait immediately after B's session begins, never A's. Sign out and confirm the sign-in page shows no account portrait.

**Acceptance Scenarios**:

1. **Given** account A is signed in and showing A's portrait, **When** A signs out, **Then** the reader no longer shows A's portrait and the sign-in page shows no account portrait.
2. **Given** account A has signed out, **When** account B signs in on the same browser, **Then** the account button shows B's portrait, or the generic symbol if B has none, and never A's portrait.
3. **Given** a portrait was loaded for an earlier session, **When** a different account's session becomes current, **Then** the earlier portrait is not displayed as the current account's picture at any point.
4. **Given** the person is not signed in, **When** the sign-in page is shown, **Then** no account portrait appears.

---

### User Story 4 - Reflect a changed provider portrait (Priority: P3)

A person changes their picture at the identity provider. Weir should show the new picture the next time the person signs in or the session is refreshed, without the person doing anything in Weir.

**Why this priority**: Portraits change rarely, but a permanently stale picture weakens the confidence the feature is meant to provide.

**Independent Test**: Sign in and note the portrait. Change the portrait's location at the provider, sign out, and sign in again. Confirm the account button shows the portrait at the new location. Also confirm that removing the portrait at the provider results in the generic symbol after the next sign-in. A change that keeps the same location is left to the provider's cache headers; Weir does not add a cache-busting parameter.

**Acceptance Scenarios**:

1. **Given** the identity provider has changed the portrait's location, **When** the person signs in again, **Then** the account button shows the portrait at the new location.
2. **Given** a portrait removed at the identity provider, **When** the person signs in again, **Then** the account button shows the generic person symbol.
3. **Given** the person is already signed in and the provider portrait changes, **When** the person keeps using the reader without signing in again, **Then** the previously loaded portrait may remain until the next sign-in or session refresh.
4. **Given** the provider replaces the picture bytes at the same location, **When** the person signs in again, **Then** the account button requests that same location, and the browser cache decides which bytes appear.

---

### Edge Cases

- The provider publishes a portrait that is much wider than it is tall, much taller than it is wide, or not square: the portrait is center-cropped to fill the account button without stretching or distorting the face.
- The portrait has a transparent or very light background: it remains distinguishable inside the account button against the header's background.
- The portrait cannot be reached because the image host is unavailable, the image was deleted, or the image is not a displayable picture: the generic symbol is shown; the account button never shows a broken-image indicator.
- The portrait loads after the rest of the reader: the header does not move or resize when it arrives, and the account button is usable while it loads.
- The provider publishes no portrait for the account: the generic symbol is shown on every page and after every sign-in.
- The person signs out: no portrait remains visible, including on the sign-in page.
- Two accounts are used one after the other in the same browser: the second account's portrait replaces the first account's completely; the first account's picture is never shown as the second account's.
- A tab is left open while the session changes in another tab. This feature does not add a cross-tab listener, and `web/src/auth/` stays unchanged. The account button shows the portrait for the profile that tab is currently rendering. When that profile changes in place, the button shows the new account's portrait.
- The account menu is opened by keyboard or by assistive technology: it is still announced as the account menu, and the portrait does not replace the account button's accessible name or the account name in the menu.
- The identity provider changes the portrait while the person stays signed in: the old portrait may remain until the next sign-in or session refresh; this is acceptable.
- The identity provider does not support portraits at all: every account shows the generic symbol, and the account menu behaves exactly as before this feature.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: When a person is signed in and their identity provider publishes a portrait for that account, the account button in the reader header MUST show that portrait in place of the generic person symbol.
- **FR-002**: The portrait MUST be the standard `picture` claim on the signed-in ID token profile already used for the account name. Weir MUST NOT call the UserInfo endpoint for this feature, and MUST NOT ask people to upload, choose, or edit a portrait. A provider that returns `picture` only from UserInfo has no portrait here, and the account button shows the generic person symbol.
- **FR-003**: The portrait MUST be shown as a small, compact icon that fits the account button. It MUST be center-cropped to fill the icon without stretching, squashing, or distorting the picture.
- **FR-004**: The account button MUST keep its current size, placement, and behavior. Adding the portrait MUST NOT move, resize, overlap, or hide other header content on wide or narrow screens.
- **FR-005**: The account button MUST keep an accessible name that identifies it as the account menu. The portrait MUST NOT replace that accessible name, the account name shown in the opened menu, or the menu's existing entries.
- **FR-006**: If the provider publishes no portrait for the signed-in account, the account button MUST show the existing generic person symbol.
- **FR-007**: If the portrait cannot be loaded or is not a displayable picture, the account button MUST show the existing generic person symbol and MUST NOT show a broken-image indicator or an empty control. The menu MUST remain usable while the portrait loads.
- **FR-008**: The portrait MUST always correspond to the currently signed-in account. A portrait from a previous session or a different account MUST NOT be displayed for the current account.
- **FR-009**: When the person signs out, the portrait MUST disappear with the account button; the sign-in page MUST NOT show an account portrait.
- **FR-010**: A portrait whose location changes, and a portrait removed at the provider, MUST be reflected at the latest on the next sign-in or session refresh. The previously loaded portrait MAY remain during an ongoing session. When the provider changes the picture bytes and keeps the same location, the browser's ordinary cache rules apply. Weir MUST NOT append a cache-busting parameter.
- **FR-011**: The portrait is used only as the account menu icon. It MUST NOT become the application icon, a feed's icon, an article image, or a way to identify any other account.
- **FR-012**: The portrait MUST remain distinguishable against the header background, including when the picture has a transparent or light background, by being presented within a consistent visible boundary or backing.

### Key Entities

- **Account portrait**: The standard `picture` claim on one signed-in account's ID token profile. It belongs to exactly one account, may be absent, may change at the provider, and is never uploaded or edited in Weir. Weir does not keep its own copy. A picture returned only from UserInfo is absent for this feature.
- **Account button**: The single header button that opens the account menu. Today it always shows a generic person symbol. After this feature it shows the current account's portrait when one is available, and the generic symbol otherwise. Its accessible name, size, position, and menu contents are unchanged.
- **Signed-in session**: The reader's current account identity. The portrait displayed by the account button is always the portrait belonging to this session's account, never a portrait retained from an earlier session.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For 100% of tested accounts whose ID token profile includes a usable `picture`, the account button shows that picture by the time the reader is usable, on first sign-in and after a session restore.
- **SC-002**: Release check, outside implementation. In a usability check with at least 10 signed-in people whose ID token includes a portrait, at least 9 identify the signed-in account from the account button alone, without opening the menu or reading the account name.
- **SC-003**: For 100% of tested accounts with no portrait or an unreachable portrait, the account button shows the generic person symbol and never a broken-image indicator.
- **SC-004**: Across at least 10 consecutive account switches in one browser, zero cases show the previous account's portrait as the current account's portrait.
- **SC-005**: The header layout is unchanged at both a wide viewport and a 320-pixel-wide viewport: no horizontal overflow, no overlap, and no shift of other header controls when the portrait loads or falls back.
- **SC-006**: The account menu opens and performs its existing actions in 100% of tested cases with a portrait, without a portrait, and with a portrait that fails to load.

## Assumptions

- The portrait is the standard `picture` claim on the ID token profile already stored for the signed-in session. The reader already requests the `profile` scope. Weir does not call UserInfo, and does not proxy, store, or re-upload the picture. A provider that publishes `picture` only from UserInfo is shown with the generic person symbol. The browser loads the image from where the provider hosts it.
- The current account button is a single icon button in the reader header. This feature replaces only the symbol inside that button; the menu contents and the rest of the header stay as they are.
- A generic person symbol remains the fallback of choice, matching the current account button. Initials or generated avatars are out of scope.
- A session refresh is a new sign-in, or a reload that restores the stored profile. It is not a silent renew and not a timer. `automaticSilentRenew` stays off. A changed or removed picture location is picked up on that sign-in or reload. While the stored profile is unchanged, the previously loaded portrait may remain. Live updates during an ongoing session are out of scope. An unchanged picture location follows the browser cache, as in FR-010.
- Only the signed-in person's own portrait is shown. Looking up portraits of other accounts, a user directory, or any social feature is out of scope.
- The feature applies to the web reader only. Other clients and integrations that authenticate with the same accounts are out of scope.
- The portrait is treated as untrusted content from outside Weir: only displayable pictures are shown, and a picture that cannot be displayed safely falls back to the generic symbol.
- The sign-in page has no account button because no account is signed in there; no portrait is shown on it.
