# Feature Specification: Application Favicon

**Feature Branch**: `009-app-favicon`

**Created**: 2026-11-27

**Status**: Draft

**Input**: User description: "as an user i want to have a favicon matching the application, so that the feed reader is unique identifiable in a larger list of browser tabs, as a bookmark and so on. the icon should match the current aplication."

## User Scenarios & Testing *(mandatory)*

A person who keeps many sites open needs to pick Weir out of that list without reading every title. Today the browser shows a generic page icon for the reader, so a tab, a bookmark, and a home-screen shortcut look like any other unnamed site. This feature gives Weir one application icon that matches the reader people already use: the warm paper background, the dark ink of the name Weir, and the terracotta accent already used for emphasis.

The icon is the application's own mark. It is a small article: a short headline in the reader's dark ink, a short terracotta rule, and quieter body lines, on the reader's warm paper. It is the same picture on every page, in the tab, in a bookmark, and wherever the site is saved or pinned. It does not change when an article is open, and it is never a feed's picture.

### User Story 1 - Find Weir among many tabs (Priority: P1)

A person with a crowded tab strip can point at the Weir tab by its icon. The tab still carries the name Weir. The icon is a small article on the reader's warm paper: a short headline in dark ink, a short terracotta rule, and quieter body lines. The sign-in page, the library, and an open article all show that same icon.

**Why this priority**: A long tab list is the reason for the request. A matching icon that only appears after a bookmark is saved does not solve it.

**Independent Test**: Open the sign-in page, the library, and one article in three tabs, beside at least eight other sites. Confirm each Weir tab shows the same article mark on warm paper, the tab name is Weir, and none of the three shows a generic page icon or a feed's picture.

**Acceptance Scenarios**:

1. **Given** the reader is open among at least eight other tabs, **When** a person looks along the tab strip, **Then** the Weir tab is identifiable by a square icon of the article mark on the reader's warm paper, and the tab name is Weir.
2. **Given** the person has not signed in, **When** the sign-in page is open, **Then** the tab shows that same icon.
3. **Given** an article from a feed that has its own picture is open, **When** the person looks at the tab, **Then** the tab still shows the Weir mark, and the feed's picture stays inside the page.
4. **Given** the browser's tab strip is light, and separately given a tab strip that is dark, **When** the Weir tab is shown, **Then** the article mark and the paper square remain visible against that strip.
5. **Given** the tab is narrow enough that only the icon shows, **When** the person looks at it, **Then** the headline, the rule, and the lines are still recognizable.

---

### User Story 2 - Recognize a saved bookmark (Priority: P1)

A person who bookmarks the reader finds it again by the same mark they saw on the tab. A bookmark saved from the sign-in page and a bookmark saved from an article show one icon, and the saved name is Weir.

**Why this priority**: Bookmarks are the other place the request names. The same mark has to survive leaving the tab strip.

**Independent Test**: From the sign-in page, create a bookmark. From an open article, create a second bookmark. Confirm both show the same article mark on warm paper, both are named Weir, and both match the icon on the open tab.

**Acceptance Scenarios**:

1. **Given** the sign-in page is open, **When** the person saves a bookmark, **Then** the bookmark shows the same icon as the tab and the name Weir.
2. **Given** an article is open, **When** the person saves a bookmark, **Then** that bookmark shows the same icon and the name Weir, not the feed's picture and not the article title as the site icon.
3. **Given** a bookmark saved before this icon existed, **When** the browser next refreshes the icon it stored for that bookmark, **Then** the bookmark shows the Weir mark. Until that refresh, the previously stored icon may remain.

---

### User Story 3 - Keep one mark wherever the site is saved (Priority: P2)

A person who pins the site, or adds it to a device home screen, gets a larger copy of the same mark. Rounding the shortcut to a circle or a rounded square does not cut off the headline, the rule, or the lines. History and the tab switcher show the same picture as the tab.

**Why this priority**: Tabs and bookmarks already identify the site. Larger shortcuts are the "and so on" of the request, and they matter once the small mark exists.

**Independent Test**: Add the site to a home screen or pin it, and open the browser history and tab switcher. Confirm each place shows the same article mark on warm paper, and that a rounded crop still contains the headline, the rule, and the lines.

**Acceptance Scenarios**:

1. **Given** the person adds the site to a home screen or pins it, **When** they look at that shortcut, **Then** the larger icon is the same article mark as the tab.
2. **Given** the device crops a shortcut icon to a circle or a rounded square, **When** the shortcut is shown, **Then** the headline, the rule, and the lines remain inside the crop.
3. **Given** the person opens browser history or the tab switcher, **When** the reader appears there, **Then** it uses the same icon as the tab.
4. **Given** the shortcut is shown at a size several times larger than a tab icon, **When** the person compares them, **Then** they are the same mark, not a second logo.

---

### Edge Cases

- The reader has no separate pictorial logo today. The mark is a small article built from the colors already on the page: paper, ink, the quieter body text, and terracotta. It does not introduce a mascot, a books picture, or a new palette.
- The library control on narrower layouts already draws a books picture. That control stays a books picture. The application icon is the article mark, so the tab does not look like the library button.
- Feed pictures stay on feed rows and articles. They never become the tab, bookmark, or shortcut icon, including when the open article is the only thing on screen.
- The sign-in page, a deep link to an article, and the library are one site. They share one icon.
- A browser may keep an older generic icon on bookmarks and home-screen shortcuts it saved before this change, until it refreshes that saved icon. Newly opened tabs and newly created bookmarks show the Weir mark immediately.
- The application itself uses one light paper appearance. The icon does not grow a second, dark-mode brand. It only has to stay readable when the browser chrome around it is light or dark.
- The header continues to show the word Weir. The icon does not replace that word inside the page.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The reader MUST present one application icon on every page, including the sign-in page, the library, and an open article.
- **FR-002**: The icon MUST match the reader people already see. Its ground MUST be the reader's warm paper background. The headline MUST be the reader's dark ink, the same ink as the word Weir in the header and on the sign-in page. The body lines MUST be the reader's quieter text color. The terracotta accent already used for emphasis MUST be a short rule under the headline. The icon MUST NOT introduce a new color, symbol, or mascot.
- **FR-003**: The icon MUST be a small article: a short headline, a short terracotta rule, and body lines with the last line shorter. It MUST NOT be the books picture used by the library control, and it MUST NOT be a feed's picture.
- **FR-004**: The browser tab MUST show this icon beside the name Weir. A tab that is too narrow to show the name MUST still show a recognizable article mark.
- **FR-005**: A bookmark created from any reader page MUST show this same icon and the name Weir.
- **FR-006**: A home-screen shortcut, a pinned site, browser history, and the tab switcher MUST show this same mark. The larger shortcut MUST be the same design as the tab icon, not a different logo.
- **FR-007**: When a shortcut icon is cropped to a circle or a rounded square, the headline, the rule, and the lines MUST remain visible.
- **FR-008**: The icon MUST stay visible on both a light tab strip and a dark tab strip. The paper square and the article mark MUST remain distinguishable from the strip behind them.
- **FR-009**: Opening an article, switching feeds, or signing in MUST NOT change the application icon.
- **FR-010**: The icon MUST be the same for every person and MUST appear before sign-in. People MUST NOT upload, choose, or override it.
- **FR-011**: The word Weir in the header, the library control, feed pictures, and article layout MUST stay as they are. This feature adds the application icon only.

### Key Entities

- **Application mark**: The one square picture that stands for Weir outside the page: in a tab, a bookmark, history, a tab switcher, a pin, and a home-screen shortcut. It is a small article on the reader's warm paper: a short headline in dark ink, a short terracotta rule, and quieter body lines. It is shared by every visitor, it is not stored per person, and it is not a feed's picture.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a window with the reader and at least eight other tabs, a person identifies the Weir tab by its icon alone, and the tab name is Weir.
- **SC-002**: A bookmark saved from the sign-in page and a bookmark saved from an open article show the same icon, that icon matches the open tab, and both bookmarks are named Weir.
- **SC-003**: On the sign-in page, the library, and an open article, 100% of tabs show this one mark. None of them shows a generic page icon or a feed's picture.
- **SC-004**: A home-screen or pinned shortcut uses the same mark as the tab. After a circular or rounded crop, the headline, the rule, and the lines are still fully visible.
- **SC-005**: Placed beside the open reader, the icon matches it: warm paper, dark ink, and terracotta accent, with no color that the reader page does not already use.

## Assumptions

- "The current application" means the reader as it looks today: the name Weir, the warm paper background, the dark ink of that name, and the terracotta accent used for emphasis. There is no separate logo to copy.
- The mark is a small article because that is the page the reader shows. A full word is not readable at tab size. The books picture stays the library control.
- Tabs and new bookmarks are the primary outcome. Home-screen shortcuts, pinned sites, history, and the tab switcher are in scope because the request includes "and so on." They use the same mark.
- Feed pictures, the library control, the header word, and the article layout are out of scope. They stay as they are.
- The icon is part of the application everyone receives. It is not a personal setting and it does not require an account.
- Browsers may keep a previously stored generic icon on old bookmarks and old shortcuts until they refresh it. This feature does not require those old entries to change at the moment of release. New tabs and new bookmarks show the mark immediately.
- The reader has one light appearance. The icon does not add a dark variant of the brand. It does remain readable against both light and dark browser chrome.
- The page title stays Weir, which is already the name shown in the tab.
