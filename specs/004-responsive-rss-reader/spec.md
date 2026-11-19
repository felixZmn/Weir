# Feature Specification: Responsive RSS Reader

**Feature Branch**: `004-responsive-rss-reader`

**Created**: 2026-11-19

**Status**: Revised to match the shipped reader. The cluster walk in T056 is still open.

**Input**: User description: "A polished, responsive RSS reading experience for the existing multi-user application. Three layout modes (wide, medium, narrow), folder and feed navigation, a card article list, and a distraction-free reader. Reuse the account's existing sign-in, folders, feeds, articles, and read/star state. Do not rebuild the backend, invent unsupported actions, or show sample articles."

## Clarifications

### Session 2026-11-19

- Q: When someone opens the reader and has not chosen an article yet, what should the reading region show? → A: Show a short prompt to choose an article. Nothing is marked read until the person opens one.
- Q: When someone follows a link written inside the article text, where should that link open? → A: Open links in the article text in a new tab. The reader stays on the same article.
- Q: After a person signs in, does reloading the reader keep them signed in? → A: Stay signed in across reloads and browser restarts until sign-out, a failed token renewal, or access-token expiry when the issuer did not issue a refresh token. The reader does not keep a hidden frame signed in with the identity provider.

### Session 2026-11-19 — after the first implementation

These replace the first-pass list header, density switch, folder control, menus, article menu, and account label. Where an earlier sentence in this spec disagrees, this session wins.

- Q: How does a folder row work? → A: The folder icon expands or collapses that folder and does not change the selection. The folder name opens every feed in the folder. A feed name opens that feed. There is no "Open folder" control. Folders are listed first, then unfiled feeds.
- Q: Where do All, Unread, Starred, and the compact list live? → A: All articles, Unread, and Starred stay in navigation only. The article list has no filter control and no card/compact switch. The list is always cards. Older articles load as the person scrolls. The list header is only the source name. There is no loaded-count sentence and no "Load older articles" button.
- Q: Which menus offer Add feed? → A: Add feed is on the folder menu (with Rename and Delete) and as a pinned navigation action. A feed menu is Move and Unsubscribe only. Create folder is a pinned navigation action, not a folder-menu item. Both pinned actions are icons and stay at the bottom of the column while the tree scrolls.
- Q: How do article actions look? → A: A card ends with icon-only actions. The reader toolbar keeps the words and uses the same icons. A circle marks unread and a check marks read. There is no second "Article actions" menu.
- Q: What does the account control show, and what color is the top bar? → A: A person icon. The menu shows the signed-in username, then a divider, then Sign out. The username is the sign-in profile's preferred username, then the profile name, then the profile email, and otherwise "Account". The top bar uses the same ivory as the folder and article columns. Only the reading region is white.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read My Library (Priority: P1)

A signed-in reader opens the application and lands in a reading layout: navigation, a list of their articles, and a reading region that waits for a choice. They can switch among the whole library, unread articles, and starred articles, open an article, and read its saved text and images. Nothing is marked read until they open an article. The list and the article stay in step. No sample articles are ever shown.

**Why this priority**: Without a trustworthy reading loop there is no product. Organization and visual density build on this.

**Independent Test**: Sign in as a user who already follows at least one feed with saved articles. On a wide screen, confirm all three regions are visible, switch All / Unread / Starred, open an article, and read its saved body. Repeat with a brand-new user and confirm an honest empty library rather than placeholder articles.

**Acceptance Scenarios**:

1. **Given** a signed-in user with saved articles, **When** they open the reader on a wide screen, **Then** they see navigation, the article list, and a reading region at the same time, the default view is All articles, newest first, the reading region prompts them to choose an article, and no article is marked read.
2. **Given** the All view, **When** the user chooses Unread or Starred, **Then** the list shows only articles in that personal state, still newest first, and the navigation highlights that view.
3. **Given** an article in the list, **When** the user opens it, **Then** the reading region shows its headline, source, publication date when one exists, and the saved body, including images that are part of that body, and the article becomes read.
4. **Given** a user with no feeds, **When** they open the reader, **Then** they see an empty library that invites them to add a feed, and no invented articles.
5. **Given** the article list is still loading, or the load fails, **When** the user is looking at the list, **Then** that region shows a loading state or an error with a way to try again, and does not show a blank panel.

---

### User Story 2 - Read Comfortably at Any Width (Priority: P1)

The same reader works on a desktop, a tablet, and a phone. Wide screens keep navigation, list, and article side by side. Medium screens keep the list and the article side by side and tuck navigation into a rail and drawer. Narrow screens show one view at a time. Changing width, opening navigation, or going back from an article does not forget the selected view, the filter, or the list position.

**Why this priority**: The layout is the main experience. A wide-only reader fails the request even if the data is correct.

**Independent Test**: With one feed selected and an article open, resize across the three widths, open and close navigation, and on a narrow screen go into an article and back. Confirm the selection, filter, and list position survive, and that the page never scrolls sideways.

**Acceptance Scenarios**:

1. **Given** a viewport at least 1280px wide, **When** the user is reading, **Then** navigation, the article list, and the reading region are visible together, each scrolls on its own, and the page itself does not scroll.
2. **Given** a viewport from 768px through 1279px, **When** the user is reading, **Then** the list and the reading region sit side by side, and navigation is available from a compact icon rail that opens the full tree in a drawer without clearing the current selection or article.
3. **Given** a viewport below 768px, **When** the user is reading, **Then** they see one view at a time, the list is the primary view, an article opens full width, and Back returns to the list at the same scroll position, filter, and selection.
4. **Given** any width from 320px upward, **When** the user opens navigation, menus, and the article, **Then** nothing requires horizontal scrolling.
5. **Given** a selection, filter, and open article, **When** the viewport crosses 768px or 1280px, **Then** the same selection, filter, and article are still active in the layout that fits the new width.

---

### User Story 3 - Organize Feeds and Folders (Priority: P2)

The reader files feeds into a single level of folders, adds a feed by address, moves it, and unsubscribes. The menu on a folder or feed offers only actions the account can actually complete. Choosing a folder or a feed shows that source's articles, paged the same way as the whole library.

**Why this priority**: A reader that can only show one mixed stream is incomplete, but the reading loop in Story 1 is still useful before organization is finished.

**Independent Test**: Create a folder, add a feed into it, move the feed, select the feed and the folder, and confirm each list contains only that source. Delete the folder and confirm the feed remains, unfiled. Unsubscribe and confirm the feed and its articles leave this user's library.

**Acceptance Scenarios**:

1. **Given** a signed-in user, **When** they add a folder and a feed address, **Then** the feed appears inside the chosen folder (or unfiled, if they chose none) and the navigation shows it as selected.
2. **Given** a folder with feeds, **When** the user uses the folder icon, **Then** only that folder's feeds show or hide, and the current selection stays marked. **When** the user chooses the folder name, **Then** the list shows that folder's articles. **When** the user chooses a feed name, **Then** the list shows that feed.
3. **Given** a selected feed or folder, **When** its articles have loaded, **Then** every article in the list belongs to that feed, or to a feed in that folder, newest first, and scrolling near the end of the list loads older articles until none remain.
4. **Given** the user deletes a folder, **When** they confirm, **Then** the folder disappears, its feeds remain in the library as unfiled, and if that folder was selected the view returns to All articles.
5. **Given** the user unsubscribes from a feed, **When** they confirm, **Then** that feed disappears from their navigation and its articles disappear from their lists. Other people's libraries are unchanged.
6. **Given** a folder menu, **When** the user opens it, **Then** the actions are Add feed, Rename, and Delete. **Given** a feed menu, **When** the user opens it, **Then** the actions are Move and Unsubscribe. Create folder and Add feed are also pinned at the bottom of navigation. No menu offers an action this account cannot complete.

---

### User Story 4 - Scan Articles and Act on Them (Priority: P2)

The reader scans articles as cards and can star, mark read or unread, open the original, and copy the link. Actions sit on the last line of the card as icons, and in the reading region as the same icons with their words. Nothing that the account cannot store is offered as a button.

**Why this priority**: Article actions make a large library pleasant to scan. They sit on top of the reading loop.

**Independent Test**: Star and unstar an article, mark it unread, copy its link, and open the original. Confirm the list and the reading region show the same personal state afterward, including after a later visit. Confirm there is no compact list and no article overflow menu.

**Acceptance Scenarios**:

1. **Given** a list of articles, **When** the user looks at the list header, **Then** it shows only the source name. There is no density switch and no All / Unread / Starred control on the list.
2. **Given** a card, **When** the user looks at an article, **Then** they see the source and a generic feed icon, the title, a publication time, a short excerpt when the body has text, a thumbnail only when the body contains an image, an unread or read treatment, and a last line of icon actions.
3. **Given** a read article, **When** the user looks at its mark control, **Then** a circle offers mark unread. **Given** an unread article, **Then** a check offers mark read. The reading region's matching control uses the same icon and also shows the words.
4. **Given** an article with an original link, **When** the user copies the link or opens the original, **Then** the link copied is that article's link, and opening it leaves the reader in place.
5. **Given** an open article whose text contains a link, **When** the user follows that link, **Then** it opens in a new tab and the reader stays on the same article.
6. **Given** the user stars an article or marks it unread, **When** the update succeeds, **Then** the list, the reading region, and a later visit all show that same personal state.
7. **Given** an article with no original link, **When** the user looks at its actions, **Then** open-original and copy-link are absent, and no disabled control is left that does nothing.

---

### User Story 5 - Stay Signed In and Remember Presentation (Priority: P3)

The reader shows who is signed in and can sign out. A person stays signed in across reloads and browser restarts until they sign out, token renewal fails, or the access token expires and the issuer did not issue a refresh token. It remembers, on this device, which folders they left expanded and the last selected view, so the next visit starts where they left off. Read, star, folder, and feed membership stay with the account, not only on the device. The list is always cards.

**Why this priority**: Identity and local presentation polish a working reader. The library is already readable without them.

**Independent Test**: Reload the reader, then close and reopen the browser, and confirm the same person is still signed in. Collapse a folder, select Starred, sign out, sign back in on the same device, and confirm that folder stays collapsed and Starred is restored, while article state still matches the account. On a device with no saved presentation, confirm All articles still opens as cards.

**Acceptance Scenarios**:

1. **Given** a signed-in user, **When** they open the account menu, **Then** they see their username, a divider, and Sign out. The username is the sign-in profile's preferred username when it is present, otherwise the profile name, otherwise the profile email, otherwise the label Account.
2. **Given** a signed-in user whose access token is still valid, or whose issuer issued a refresh token that can renew it, **When** they reload the reader or close and reopen the browser, **Then** they remain signed in and see their library.
3. **Given** the user signs out, **When** the reader returns to sign-in, **Then** a later visitor of the same browser is not shown the previous user's articles until they sign in.
4. **Given** the user collapsed a folder and selected a feed, **When** they return on the same device, **Then** that folder stays collapsed and that selection is restored if the feed still exists. The list is still cards.
5. **Given** a device with no saved presentation, **When** the user signs in, **Then** the reader opens All articles as cards, with folders expanded.

---

### Edge Cases

- A feed was just added and no articles have been saved yet. The list explains that articles appear after the feed is next updated. There is no control that pretends to fetch the feed immediately.
- An article has no title, no date, no link, or no body. The list shows "Untitled" when needed, omits the missing date, hides link actions when there is no link, and the reading region explains that there is no saved body while still offering the original link when one exists.
- An image inside an article cannot be loaded. The rest of the article stays readable.
- The user follows a link in the article text. That link opens in a new tab, and the reader stays on the same article.
- The user marks the open article read while looking at Unread, or unstars it while looking at Starred. It leaves that filtered list. The reading region stays on it until the user chooses another article or goes back. The list does not jump to the top.
- The user marks an article read or starred and the update fails. The article returns to the last confirmed state and the reader explains that the change was not saved.
- The user adds a feed address they already follow. The existing feed is selected and a short confirmation says it was already in the library. This is not an error.
- The user submits an empty or non-address feed URL, or a folder name that is blank or already used. The dialog explains the problem and does not create a duplicate.
- The user deletes a folder or unsubscribes by mistake. Both actions ask for confirmation first. Cancel leaves the library unchanged.
- The user unsubscribes from the feed they are reading, or deletes the folder they have selected. The view returns to All articles. An open article from a removed feed closes.
- The user reloads the reader or reopens the browser while the access token is still valid, or while a stored refresh token can renew it. They stay signed in. When renewal fails, the access token expires and no refresh token was issued, or they sign out, the reader asks them to sign in again and stops showing library content.
- The article list has more articles than the first screen. Scrolling near the end appends older articles. The reader does not show a loaded count and does not offer a load button. It never presents the first screen as the entire result.
- The user opens navigation, a menu, or a dialog near the edge of a short or narrow screen. The overlay stays on screen and can be dismissed without losing the underlying selection.
- A folder or article title is very long. Navigation names stay on one line, and the full text is available by focus or hover. Card headlines may wrap to a few lines. A long account name is shortened in the menu, and the full name is available on hover. Nothing widens the page.
- The user switches view while a menu or the narrow-screen drawer is open. The overlay closes or remains usable, and the selection underneath is unchanged until they choose something.
- Two people follow the same feed. Each person's read and star state, folders, and unsubscribe choice affect only their own library.
- The user resizes the window while scrolled deep in the list. Crossing a layout boundary keeps that scroll position. Choosing a different view or source starts the new list at the top.
- Local presentation memory is unavailable. The reader still works with the defaults for the current visit.
- The account returns a stored feed name or site address (for example because a sync client set one). The reader displays that name. Feeds added in this reader usually have neither, and then the label comes from the feed address.
- No article has been chosen. On a wide or medium screen the reading region shows a short prompt to choose an article, and no article is marked read. On a narrow screen only the list is shown until the person opens an article. Arriving, switching views, and resizing do not choose an article.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The reader MUST be available only to a person signed in with the deployment's existing identity provider. It MUST show only that person's folders, feeds, articles, and personal read and star state.
- **FR-002**: The reader MUST NOT create local passwords, a second account system, or a vendor-specific sign-in path. Reloading the reader and opening it again in a later browser session MUST keep the person signed in while the access token is still valid, and after that token expires when the issuer issued a refresh token and renewal succeeds. The session MUST end when they sign out, when renewal fails, or when the access token expires and no refresh token was issued. An ended session MUST return the person to sign-in and MUST stop showing library content. The reader MUST NOT keep the session alive with a hidden frame.
- **FR-003**: On a viewport at least 1280px wide, the reader MUST show three regions at once: navigation, the article list, and the reading region. Navigation is the narrowest. The reading region is the widest. The list is wide enough to read a headline and a short excerpt without horizontal scrolling. Each region MUST scroll independently. The page itself MUST NOT scroll.
- **FR-004**: From 768px through 1279px, the reader MUST show the article list and the reading region side by side. Navigation MUST collapse to an icon rail that can open the full folder and feed tree in a drawer. Opening or closing that drawer MUST NOT change the selected view, filter, or article. The rail MUST offer the smart views directly. Folders and feeds MUST be chosen from the opened tree.
- **FR-005**: Below 768px, the reader MUST show one main view at a time. The article list is the primary view. Opening an article MUST show it full width. A clear Back action MUST return to the list and restore that list's scroll position, filter, and selection. Navigation MUST open from a menu control as a drawer and MUST close without discarding the current view.
- **FR-006**: From a 320px-wide viewport upward, the reader MUST NOT require horizontal scrolling to reach navigation, the list, the article, menus, dialogs, or the account control. These breakpoints (1280px and 768px) are the acceptance widths. Planning MAY adjust them only if a real layout cannot stay readable, and MUST still provide the three modes in FR-003, FR-004, and FR-005.
- **FR-007**: Navigation MUST offer exactly three smart views: All articles, Unread, and Starred, in that order. The default view on a device with no saved selection MUST be All articles. Smart views list every feed in the library, newest first, restricted only by that personal state.
- **FR-008**: The reader MUST NOT offer a Today or Fresh view, a Read later view, saved searches, or collections. The account has no date-bounded stream, no read-later state, and no saved searches. FR-016, FR-028, and FR-035 repeat the related omissions on the list, the header, and badges. Each sentence stays, because each one names a different surface.
- **FR-009**: Folders MUST be a single level, listed alphabetically, and each MUST expand and collapse. The folder icon MUST expand or collapse that folder and MUST NOT change the selection. The folder name MUST select that folder. A feed name MUST select that feed. There MUST be no separate "Open folder" control. Feeds inside a folder, and unfiled feeds, MUST be listed alphabetically by display name. Folders come first, then unfiled feeds. The selected folder, feed, or smart view MUST be clearly marked. There is no nested-folder control.
- **FR-010**: A feed's display name MUST be the name already stored for that subscription when one exists. Otherwise it MUST be a readable label taken from the feed address. The reader MUST use one consistent generic feed icon and one consistent folder icon from the same icon set. It MUST NOT call a third-party icon service or load site icons from the network.
- **FR-011**: When the user has no folders, feeds MUST be listed under a Feeds heading. When the user has folders, feeds without a folder MUST appear under an Unfiled heading, and that heading MUST be hidden when every feed is in a folder.
- **FR-012**: Create folder and Add feed MUST be icon actions pinned to the bottom of the navigation column and of the navigation drawer. The tree scrolls; those actions stay put. Their accessible names MUST remain "Create folder" and "Add feed". A folder menu MUST offer Add feed, Rename, and Delete. A feed menu MUST offer Move and Unsubscribe, and MUST NOT offer Add feed. Create folder is the pinned action, not a folder-menu item.
- **FR-013**: Deleting a folder MUST ask for confirmation, MUST keep the feeds, and MUST leave those feeds unfiled. Unsubscribing MUST ask for confirmation and MUST remove that feed and its articles from this user only.
- **FR-014**: Adding a feed MUST accept an http or https feed address and an optional folder. An invalid address MUST be explained in the dialog and MUST NOT create a feed. Adding an address this user already follows MUST select the existing feed and confirm that it is already in the library.
- **FR-015**: A folder name MUST be rejected, with an explanation, when it is blank or already used by that user. Rename and create MUST NOT produce a second folder with the same name.
- **FR-016**: The reader MUST NOT show controls for renaming a feed, refreshing a feed, marking a whole feed or folder read, searching the library, or changing sort order. The account cannot do those things. Article order is always newest first. Feeds continue to update on the application's existing schedule.
- **FR-017**: The article list header MUST show only the name of the current smart view, folder, or feed. It MUST NOT show an article count, an All / Unread / Starred control, or a card/compact switch. There MUST be no search field and no sort control.
- **FR-018**: Unread and Starred MUST be chosen from navigation and MUST list the whole library. The article list MUST NOT offer a second All / Unread / Starred control. Selecting a feed or folder MUST list that source without a read or star filter, and the page MUST keep `filter` at `all` for that source. The account can still restrict a source list to unread or starred; this reader does not send that combination.
- **FR-019**: The list is always cards. Each card MUST show the source name and generic feed icon, the title, a relative publication time with the calendar date available on focus or hover, a short plain-text excerpt when the saved body contains text, a thumbnail only when the saved body contains an image, an unread or read treatment, and a last line of icon-only actions: mark read or unread, star, and, when an original link exists, open original, copy link, and share when the browser offers share. A circle means mark unread. A check means mark read. There MUST be no overflow menu on the card. Each icon MUST have an accessible name. Cards MUST have a visible hover state and a visible selected state.
- **FR-020**: The reader MUST NOT offer a compact list or a density switch. A stored density preference MUST NOT change the list. Card titles MAY wrap to a few lines. A long title MUST NOT widen the page, and the full title MUST be available on focus or hover.
- **FR-021**: Because the list has one density, opening an article, starring, marking read, and loading older articles MUST NOT change which articles match the current view, except for the Unread and Starred removals in FR-025.
- **FR-022**: Opening an article MUST show its headline, source name and generic icon, publication date when one exists, and the saved body. The body column MUST be at most 66ch wide, at 1.125rem with a line height of 1.6. The headline MUST be 1.75rem with a line height of 1.25. When the saved body has no text, the region MUST say so and MUST still offer the original link when one exists. Images that are part of the saved body MUST appear in place, and a broken image MUST leave the text in place. The reading region MUST adapt to all three layouts, including full width on a narrow screen.
- **FR-023**: Opening an article the person chose MUST mark it read for this user. Arriving in the reader, switching views, and resizing MUST NOT choose an article and MUST NOT mark any article read. While no article is chosen, the reading region on a wide or medium screen MUST show a short prompt to choose an article. On a narrow screen the list remains the only view until the person opens an article. The user MUST be able to mark the open article unread again. Star and unstar MUST be available from the list and from the reading region. After a successful change, the list and the reading region MUST agree. After a failed change, both MUST show the last confirmed state and an explanation.
- **FR-024**: When an article has an original link, the user MUST be able to open it without leaving the reader and MUST be able to copy it, from the card and from the reading region. Links written inside the article text MUST open in a new tab and MUST leave the reader on the same article. When the browser offers a share action, the card and the reading toolbar MUST include it and MUST share that same link. When the browser does not, share MUST be omitted. Copy failure MUST be explained, and the link MUST remain visible so the user can copy it another way. The reading toolbar MUST show the action words together with the icons. There MUST NOT be a second "Article actions" menu.
- **FR-025**: In an Unread list, successfully marking the open article read MUST remove it from the list and MUST leave it open in the reading region until the user moves on. In a Starred list, unstarring MUST behave the same way. Other visible articles MUST keep their scroll position.
- **FR-026**: The reader MUST append older articles when the person scrolls near the end of the list, until the current view is exhausted. Each page is 30 articles. There MUST be no "Load older articles" button and no sentence that counts how many articles are loaded. Reloading or changing view MUST NOT present a partial first screen as the complete result when more articles exist: further scrolling loads them.
- **FR-027**: Selecting a feed MUST list only that feed's articles. Selecting a folder MUST list only articles from feeds in that folder. Order, personal read and star flags, filters, and older-article loading MUST match the whole-library list. The reader MUST NOT imitate this by hiding articles that were loaded for a different view.
- **FR-028**: The application header MUST show the product name, the control that opens navigation when the full tree is not already visible, and an account button. The account button is a person icon with the accessible name Account. Its menu MUST show the signed-in username, then a divider, then Sign out, and nothing else. The username is the sign-in profile's preferred username, then the profile name, then the profile email, and otherwise the label Account. The menu MUST align to the button's end. The header background MUST be the same ivory as the navigation and article-list columns. The reading region MUST be the only white column. The header MUST NOT show an email address as its label, a search box, a feed-refresh button, or a density control.
- **FR-029**: Menus, dialogs, tooltips, popovers, buttons, inputs, and notifications MUST come from one maintained, accessible component library chosen and justified in the implementation plan. Icons MUST come from one established icon set. The feature MUST NOT introduce a new component system or a second UI technology. No reader interface exists in the repository today, so planning chooses the UI technology; it does not replace a working one, and it does not build basic menus, dialogs, or icons by hand.
- **FR-030**: Overlays MUST be dismissible with Escape, MUST keep keyboard focus inside while open, MUST be reachable without a pointer, and MUST show a visible focus indicator. From the article list, the user MUST be able to move the selection with the keyboard.
- **FR-031**: The affected region MUST show a distinct loading state, a distinct empty state, and a distinct error state. Empty states MUST tell the user the useful next step (add a feed, choose another filter, or wait for the next update). Error states that can be retried MUST offer Try again.
- **FR-032**: Successful add, move, rename, delete, unsubscribe, star, and copy actions MUST give brief confirmation. Confirmation MUST NOT claim that a feed was fetched or that a total unread count changed.
- **FR-033**: The visual design MUST be a light theme: a warm ivory background (`#f6f1e7`) on the header, the navigation, and the article list; white article cards; a white reading region; dark charcoal text; and a restrained terracotta or burnt-orange accent for selection, the current unread marker, and the primary action. Chrome (header, navigation, list, and controls) MUST use a sans-serif stack. The article headline and body MUST use a serif stack. Borders on cards and overlays MUST be 1px. Shadows MUST appear only on cards and overlays, and only as one soft shadow. Corners on cards and overlays MUST be 8px. Icon style MUST be consistent. The layout MUST be information-dense in the list and navigation and quiet in the article, without a dashboard grid, oversized buttons, large empty regions, or decorative gradients.
- **FR-034**: A dark theme MUST NOT be part of this feature.
- **FR-035**: Unread-count badges MUST NOT be shown on smart views, folders, or feeds. The signed-in session does not provide unread totals. The reader MUST NOT compute badges from the articles currently loaded.
- **FR-036**: The reader MUST show saved article content only. It MUST NOT invent articles, excerpts, images, dates, or source names, and it MUST NOT download feed documents itself.
- **FR-037**: This device MUST remember which folders are expanded and the last selection. It MUST NOT apply a stored density. Read state, stars, folders, and feed membership MUST remain account data. If device memory is unavailable, unreadable, or names a feed or folder the account no longer has, the visit MUST still work with All articles and the card list in FR-007 and FR-019.
- **FR-038**: Column widths are fixed by the layout. User-dragged splitters are out of scope.
- **FR-039**: Existing account behavior for subscribe, unsubscribe, folders, and personal read and star state MUST keep working for the same user outside this reader, including for sync clients they already use. This feature MUST NOT create a second library or change who can see a feed.

### Capability boundaries

These boundaries were checked against the current application. They are requirements, not suggestions.

**Already available to a signed-in user, and in scope:**

- See the signed-in person and how many feeds and folders they have.
- List, add, move, and remove their own feeds. Adding the same address again returns the existing feed.
- List, add, rename, and delete their own folders. Deleting a folder keeps the feeds and unfiles them. Folder names are unique per person. Folders do not contain folders.
- List their articles newest first, across every feed they follow, and continue to older articles. The list can be restricted to unread, to starred, or to both at once, including together with one feed or one folder. This reader uses Unread and Starred only as library-wide smart views (FR-018). It does not send that restriction together with a feed or a folder.
- Open one article, including its saved body, and set that person's read and star flags.
- A stored feed name and site address are shown when the account already has them.

**Dependency for feed and folder reading (FR-027):**

The signed-in article list cannot today be limited to one feed or to one folder. Story 3's source lists depend on that existing list gaining those two limits, with the same newest-first order, the same personal flags, and the same older-article continuation. That is a limit on the current list, not a new store of articles and not a new personal state. Until it exists, a feed or folder view MUST NOT be presented as done. All, Unread, and Starred do not depend on it.

**Not available, and therefore not in the interface:**

- A Today or Fresh stream. There is no way to ask for articles published since a time.
- Read later. Personal state is only read and starred.
- Unread totals on the signed-in session. Per-feed unread totals exist for external sync clients using a separate sync credential. This reader MUST NOT ask the user to create a sync secret, and MUST NOT call that sync session, in order to paint badges.
- Mark all articles in a view, folder, or feed as read. Read state changes one article at a time.
- A user-triggered feed refresh. Updating feeds stays on the existing schedule.
- Library search, and any order other than newest first.
- Renaming a feed from this reader. The signed-in account can change a feed's folder, not its name.
- Nested folders, saved searches, collections, server-stored theme, or server-stored view preferences.
- Feed icons stored by the application.

### Key Entities

- **Reader**: A signed-in person. The account menu shows a username from the sign-in profile: preferred username, then name, then email, otherwise the label Account. They have no role other than "this person" in this feature.
- **Folder**: A named, single-level group belonging to one reader. It contains feeds. Deleting it does not delete those feeds.
- **Feed**: One reader's subscription to a feed address. It optionally sits in one folder. Its label is a stored name or a label from the address. Unsubscribing removes it from that reader only.
- **Article**: A saved item from a feed the reader follows: title, original link, publication time, and body, any of which may be missing. The body may contain text and images. The same saved article may be followed by more than one reader.
- **Personal article state**: Whether this reader has read the article, and whether they have starred it. No other personal flag exists.
- **Smart view**: A library-wide list defined only by personal state: All, Unread, or Starred.
- **Presentation preference**: On-device choices for expanded folders and the last selection. Not account data. Density is not one of those choices. The list is always cards.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a screen at least 1280px wide, a signed-in user sees navigation, the article list, and the reading region at the same time, and can scroll each region without scrolling the whole page. Until they choose an article, the reading region shows a prompt and no article is marked read.
- **SC-002**: Between 768px and 1279px, the list and the article stay side by side, and opening then closing navigation leaves the same source and the same article selected.
- **SC-003**: Below 768px, the user sees a single view. After opening an article and going back, the list shows the same source, the same filter, and a scroll position within one screen of where they left it.
- **SC-004**: At every width from 320px up, a pass through navigation, list, article, menu, and account control completes with no horizontal scrolling.
- **SC-005**: A user who already has articles can switch All, Unread, and Starred, open an article, star it, and mark it unread in under two minutes, and those two personal changes are still true on a later sign-in.
- **SC-006**: A user can add a feed, put it in a folder, open that feed's own article list, and unsubscribe, in under three minutes once the feed has saved articles. A folder or feed list never includes an article from outside that source.
- **SC-007**: The article list is cards only. Its header is the source name. Scrolling loads older articles without a count line or a load button, and the open article stays.
- **SC-008**: In a review of every visible control, each one navigates, changes real account data, or is omitted. None of Today, Read later, feed refresh, mark-all-as-read, library search, sort, feed rename, or unread badges appear.
- **SC-009**: An empty library, an empty filter, a feed that has no saved articles yet, a list that is still loading, and a failed load each show a distinct message in that region. None of them is a blank panel, and none of them shows a sample article.
- **SC-010**: A person can open, operate, and dismiss every menu and dialog with a keyboard, and can always see which control has focus.
- **SC-011**: Menus, dialogs, tooltips, inputs, and icons used by the reader come from one maintained component library and one established icon set, named and justified in the implementation plan, rather than from controls built for this feature.
- **SC-012**: After this reader is in use, the same person can still subscribe, organize folders, and read or star articles through the account's existing clients, and a change made in the reader is the change those clients see.
- **SC-013**: Reloading the reader, and closing and reopening the browser, leaves the same person signed in while the access token is valid, and after expiry when a refresh token renews it. After they sign out, renewal fails, or the access token expires with no refresh token, the next visit shows sign-in and no library content.

## Assumptions

- The repository has no reader interface, no UI technology, and no component library. This feature adds the reader on top of the existing account. It does not replace an existing screen.
- Sign-in is the deployment's existing standard identity provider. The reader obtains a normal sign-in session and then uses the signed-in account. That session survives reload and a later browser restart until the person signs out, renewal fails, or the access token expires with no refresh token. The reader does not add passwords, a reader-specific timeout, a hidden-frame session, or a particular identity-vendor product.
- The reader is part of the deployed multi-user application, for people who already use that deployment. It is not a separate local-only product.
- Opening an article marks it read. This matches common reading behavior and uses the existing personal read flag. Mark unread remains explicit.
- The list is always cards. The default view is All articles. On-device memory restores expanded folders and the last selection. It does not restore a density.
- Relative time is the publication label in the list. The calendar date is available without opening the article.
- Older articles are loaded by scrolling. The reader does not invent a total unread number and does not print how many articles are loaded.
- Excerpts and thumbnails are derived only from the saved article body. No excerpt or thumbnail is shown when the body does not contain that material. No empty image frame is reserved.
- Images in the body load from their existing addresses in the reader's browser. The application does not copy or re-host them. A broken image does not remove the text.
- Feed display names for feeds added in this reader come from the feed address, because adding a feed here does not store a separate title. A name already stored on the account is preferred when present.
- Folders are listed A to Z. Feeds are listed A to Z by the display name above. That order is presentation of the current account data.
- On a medium screen the icon rail is for smart views only; the tree needs the drawer. On a narrow screen there is no permanent rail, because it would steal the width of the only column.
- Choosing a new smart view, folder, or feed starts that list at the top. Going back from an article, opening the drawer, and crossing a breakpoint do not.
- External sync clients are unchanged. This reader does not manage sync secrets.
- A dark theme, resizable columns, nested folders, and server-stored appearance settings are omitted on purpose so the first reader stays within the account that exists today.
- No git branch is created by this specification. Branch creation is not part of this step.
- The single account change this feature depends on is the source limit in FR-027. No other new stored data is assumed.
