# Feature Specification: Article Header Search

**Feature Branch**: `013-article-header-search`

**Created**: 2026-12-10

**Status**: Ready for implementation

**Input**: User description: "as a user i want to have a search bar in header of the page, centered, to search in the articles. the search range should be determined by the selected folder, and indicated by some greyed out placeholder text or similar. a press on "/" key should also enable an user to enter directly into the search for quick access"

## Clarifications

### Session 2026-12-10

- Q: Should search cover every article in the selected folder/feed/view, or only articles already loaded into the current list? → A: All articles belonging to the current scope (folder, feed, or library view), regardless of scroll/load position
- Q: When an active search excludes the article currently open in the reading pane, what should happen to that open article? → A: Keep the current article open in the reading pane; the filtered list may omit it until the user selects another article or clears search
- Q: Should the article list update as the user types, or only after they confirm the query (for example by pressing Enter)? → A: Live filter: list updates while typing (after a short settle), without requiring Enter
- Q: When the user presses `/` to jump into search, should that keystroke also insert a `/` character into the field, or only move focus so they can type the query? → A: Focus the search field only; do not insert `/`
- Q: When Escape is pressed while the search field is focused and still contains text, should Escape only leave the field, or also clear the query? → A: Escape blurs only; query and filtered list stay until the user clears the field

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Find Articles in the Current Scope (Priority: P1)

A signed-in reader sees a search field centered in the page header. They type a query and the article list updates to show only articles that match within the currently selected navigation scope (a folder, a feed, or a library-wide view such as All / Unread / Starred). Matches are drawn from article titles across every article in that scope, not only those already scrolled into the list. Body HTML is not searched (it false-matches on markup and URLs such as `.php`). Clearing the query (deleting all characters) restores the unfiltered list for that same scope.

**Why this priority**: Without scoped search that actually filters the article list, the header control has no value.

**Independent Test**: Select a folder that contains articles with distinct titles, type a term that matches only some of them, confirm the list shows only matches from that folder, then clear the query and confirm the full folder list returns.

**Acceptance Scenarios**:

1. **Given** a signed-in user on the reader, **When** they view the page header, **Then** a single search field is visibly centered in the header.
2. **Given** a folder is selected and its articles are listed, **When** the user types a search query, **Then** the article list updates while they type (after a short settle, without requiring Enter) and shows only articles that belong to feeds in that folder and match the query in the title.
3. **Given** a feed is selected, **When** the user searches, **Then** results are limited to articles from that feed.
4. **Given** All, Unread, or Starred is selected, **When** the user searches, **Then** results are limited to articles in that library view that match the query.
5. **Given** an active search query, **When** the user deletes all characters in the field, **Then** the article list returns to the unfiltered list for the current selection.
6. **Given** a query with no matching articles in the current scope, **When** results finish updating, **Then** the list shows an honest empty state that makes clear nothing matched, without inventing articles.
7. **Given** an article is open in the reading pane, **When** the user enters a query that excludes that article from the filtered list, **Then** the reading pane continues to show that article until the user selects another article or clears the search.

---

### User Story 2 - See What Scope Will Be Searched (Priority: P1)

Before typing, the reader can tell what they are about to search. The empty search field shows muted (greyed-out) placeholder text that names the current scope—for example the selected folder name, the selected feed name, or the library-wide view name. When the selection changes, the placeholder updates to match the new scope. If a query is already present when the selection changes, search re-runs against the new scope.

**Why this priority**: The request explicitly requires the search range to be indicated; without it users cannot trust what they are filtering.

**Independent Test**: Select different folders and feeds and confirm the placeholder text names each selection. Enter a query under one folder, switch to another folder, and confirm results and placeholder both reflect the new folder.

**Acceptance Scenarios**:

1. **Given** a folder named "News" is selected and the search field is empty, **When** the user looks at the field, **Then** muted placeholder text indicates search is scoped to that folder (including the folder name).
2. **Given** a feed is selected and the field is empty, **When** the user looks at the field, **Then** muted placeholder text indicates search is scoped to that feed (including the feed name).
3. **Given** All, Unread, or Starred is selected and the field is empty, **When** the user looks at the field, **Then** muted placeholder text indicates search is scoped to that library view.
4. **Given** an empty search field, **When** the user changes the selected folder, feed, or library view, **Then** the placeholder updates to the new scope without requiring a page reload.
5. **Given** a non-empty search query, **When** the user changes selection, **Then** the same query is applied to the new scope and the list updates accordingly.

---

### User Story 3 - Jump to Search with "/" (Priority: P2)

While reading, the user presses the `/` key and focus moves into the header search field so they can type immediately; the `/` character itself is not inserted. The shortcut does not fire when they are already typing in another text field, dialog, or editable control. Pressing Escape while the search field is focused moves focus out of the field without clearing the query, changing selection, or closing the open article.

**Why this priority**: Keyboard quick-access is part of the request and speeds power users, but the centered search field remains usable without it.

**Independent Test**: With focus on the page (not in an input), press `/` and confirm the search field is focused and ready for typing. Repeat while focus is in another text field and confirm `/` types normally there instead of stealing focus.

**Acceptance Scenarios**:

1. **Given** keyboard focus is not in a text input, text area, or other editable control, **When** the user presses `/`, **Then** focus moves to the header search field without inserting a `/` character, and they can type a query without clicking.
2. **Given** the user is typing in another input, dialog field, or editable control, **When** they press `/`, **Then** the character is entered there and the header search is not focused.
3. **Given** the search field is focused with a non-empty query, **When** the user presses Escape, **Then** focus leaves the search field, the query and filtered list remain, and the reader stays on the same selection and open article.

---

### Edge Cases

- What happens when the selected folder or feed has no articles? Search still works; any query yields the empty-match state, and clearing the query restores the empty-scope list.
- What happens when the folder or feed name is very long? Placeholder text truncates gracefully so the centered field layout stays intact; the truncated text still communicates the scope.
- What happens while search results for the current scope are still being retrieved? The search field remains usable; the list shows a loading state for results, then the full set of matches (or the empty-match state) once retrieval finishes.
- What happens when the open article no longer matches the active query? The reading pane keeps showing that article; the filtered list may omit it. Selecting another article or clearing search follows normal list and reading behavior.
- What happens when Escape is pressed with text still in the search field? Focus leaves the field; the query and filtered list remain until the user clears the field.
- What happens if the user searches with only whitespace? Treated as an empty query (no filter).
- What happens on narrow layouts where the header is compact? The search field remains reachable and centered within the available header space; it must not push essential header controls off-screen without a usable fallback (e.g. remaining usable at the narrowest supported width).
- How does search interact with infinite/older article loading? An active search returns matching articles from the entire current scope without requiring the user to scroll to load older items first. Clearing the query restores the normal unfiltered list behavior for that scope (including progressive loading of older articles).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The reader MUST show a single search field centered in the page header on signed-in reading views that display the article list.
- **FR-002**: The search field MUST filter the article list to articles that match the user's query within the currently selected navigation scope (folder, feed, or library-wide view).
- **FR-003**: A match MUST consider the article title only (case-insensitive substring). The saved body (`content_html`) MUST NOT be searched.
- **FR-004**: Search results MUST never include articles outside the signed-in user's library or outside the selected scope (no cross-user results).
- **FR-005**: When a non-empty query is active, the reader MUST search all articles that belong to the current scope, not only articles already loaded into the visible list through scrolling.
- **FR-006**: When an active query excludes the currently open article from the filtered list, the reading pane MUST keep showing that article until the user selects another article or clears the search; the reader MUST NOT auto-clear the pane or auto-select another match solely because of the filter.
- **FR-007**: The article list MUST update live as the user types a query (after a short settle); the user MUST NOT be required to press Enter or activate a separate search control to apply the filter.
- **FR-008**: When the search field is empty, it MUST show muted placeholder text that identifies the current search scope by name (folder name, feed name, or library view name).
- **FR-009**: Placeholder text MUST update whenever the selected folder, feed, or library view changes.
- **FR-010**: Changing selection while a query is active MUST re-apply that query to the new scope.
- **FR-011**: Clearing the query (deleting all characters in the field) MUST restore the unfiltered article list for the current scope.
- **FR-012**: Pressing `/` MUST focus the header search field when focus is not already in a text input, text area, or other editable control, and MUST NOT insert a `/` character into the field.
- **FR-013**: Pressing `/` MUST NOT steal focus or insert into the search field when the user is already editing another text control.
- **FR-014**: Escape while the search field is focused MUST move focus out of the search field without clearing the query, without changing the current folder/feed/library selection, and without changing the open article.
- **FR-015**: An empty-match state MUST be shown when a non-empty query has no matches in the current scope.

### Key Entities

- **Search Scope**: The currently selected navigation context that bounds search—either a folder (all feeds in that folder), a single feed, or a library-wide view (All, Unread, or Starred).
- **Search Query**: The text the user entered in the header search field; empty or whitespace-only means no filter.
- **Article Match**: An article belonging to the current scope whose title contains the query (case-insensitive substring).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: From a folder with at least 20 articles, a user can type a distinctive title word and see only matching articles from that folder within 2 seconds after they pause typing (live filter; no Enter required).
- **SC-002**: In usability checks, at least 9 out of 10 participants correctly state which folder or feed will be searched before typing, based only on the placeholder (or equivalent muted hint).
- **SC-003**: Users who know the `/` shortcut can place the caret in the search field and begin typing within 1 second of pressing `/` when not already editing another field.
- **SC-004**: 100% of observed search result sets contain only articles from the selected scope and the signed-in user's library (zero out-of-scope or cross-user leaks in verification).
- **SC-005**: After clearing a query, users recover the previous unfiltered list for the same selection without re-selecting the folder or feed.

## Assumptions

- "Selected folder" is interpreted as the current navigation selection: a folder, a feed, or a library-wide view (All / Unread / Starred). Folder selection searches all feeds in that folder; feed selection searches that feed; library views search within that view.
- Matching is case-insensitive substring match on title only; body HTML is out of scope because markup and URLs (for example WordPress `.php` links) produce unrelated hits. Advanced operators (AND/OR, quotes, regex) are out of scope for this feature.
- Filtering is live while typing after a short settle; Enter is not required to apply or refresh results.
- Search filters the article list in place rather than opening a separate results page or overlay.
- Search covers every article in the selected scope (folder, feed, or library view), including older articles the user has not yet scrolled into view; it does not require progressive list loading to discover matches.
- The `/` shortcut follows common reader/app conventions and is suppressed while typing in other editable controls.
- Escape blurs the search field; if the field still contains a query, the query remains until the user clears it (so they can refocus and continue refining). Clearing the query means deleting all characters in the field (no separate clear-control affordance in this feature).
- This feature builds on the existing responsive reader header, folders, feeds, and article list; it does not change authentication, subscription management, or fetch behavior.
- Out of scope: searching across other users' libraries, saved searches, search history, searching feed titles or folder names themselves, and an explicit clear (×) button on the search field.
