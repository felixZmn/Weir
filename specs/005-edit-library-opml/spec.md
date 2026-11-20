# Feature Specification: Edit Library and OPML

**Feature Branch**: `005-edit-library-opml`

**Created**: 2026-11-19

**Status**: Draft

**Input**: User description: "As a user I want to be able to edit folders, so that I can change their name or other useful properties after creation. As a user I want to be able to edit feeds, so that I can change their url, name or other useful properties after creation. As a user I want to be able to import and export opml files, so that I can move to and from weir as I feel."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Edit a Folder (Priority: P1)

A signed-in person renames a folder after creating it. The new name appears in navigation and, when that folder is open, as the article-list header. The feeds inside the folder stay inside it. Cancelling leaves the name as it was. A blank name or a name they already use is explained in the dialog and is not saved.

**Why this priority**: A mistaken folder name should be fixable without deleting the folder. Deleting a folder unfiles every feed inside it.

**Independent Test**: Create a folder, put a feed in it, and rename the folder. Confirm the feed is still inside and the new name is the one shown. Repeat with a blank name and with a name already used by another folder, and confirm the original name remains.

**Acceptance Scenarios**:

1. **Given** a folder named News that contains a feed, **When** the person changes the name to World and saves, **Then** navigation shows World, the feed is still inside that folder, the list header shows World while that folder is selected, and a later visit still shows World.
2. **Given** the person opens Edit on a folder, **When** they cancel or dismiss the dialog, **Then** the folder name is unchanged.
3. **Given** the person already has a folder named World, **When** they try to rename News to World, **Then** the dialog explains that the name is already used and News keeps its name.
4. **Given** a folder, **When** they save a blank name or a name that is only spaces, **Then** the dialog explains the problem and the stored name is unchanged.
5. **Given** two people each have a folder, **When** one person renames theirs, **Then** the other person's folders and feeds are unchanged.

---

### User Story 2 - Edit a Feed (Priority: P1)

A signed-in person opens a feed they already follow and changes the details that are theirs: the display name, the feed address, the site address, and the folder. Saving applies those details together. Clearing the display name returns the label to one taken from the feed address. Changing the address moves this person's subscription to the new address. Their articles from the previous address leave their library. Anyone else who follows either address is left as they were.

**Why this priority**: The reader can add, move, and unsubscribe from a feed, and it can show a name that was stored earlier, but the person cannot correct the name, the address, or the site address afterward. A wrong address or a useless label is otherwise stuck until they unsubscribe and start over.

**Independent Test**: Follow a feed, set a display name and a site address, and move it to a folder from the edit dialog. Clear the name and confirm the address label returns. Change the address to a new one this person does not follow and confirm the old address's articles leave this library while another person who still follows the old address is unaffected. Try an address they already follow and confirm this feed is unchanged.

**Acceptance Scenarios**:

1. **Given** a feed whose label comes from its address, **When** the person sets a display name and saves, **Then** navigation and the list header use that name, and reopening Edit shows the saved name.
2. **Given** a feed with a display name, **When** the person clears the name and saves, **Then** the label again comes from the feed address, and reopening Edit shows an empty name.
3. **Given** a feed with no site address, **When** the person enters an http or https website and saves, **Then** reopening Edit shows that site address. **When** they clear it and save, **Then** the site address is gone.
4. **Given** a feed in a folder, **When** the person chooses another folder or Unfiled in Edit and saves, **Then** the feed sits in that place. The feed menu's Move action still changes only the folder.
5. **Given** a feed this person follows, **When** they change the address to a different http or https address they do not already follow and save, **Then** this subscription follows the new address, the display name and folder they saved stay with it, articles from the previous address leave this person's library, and an article they had open from the previous address closes. The edited feed stays selected. If the new address has no saved articles yet, the list explains that articles appear after the next update.
6. **Given** another person follows the old address, the new address, or both, **When** this person changes their own feed address, name, site address, or folder, **Then** the other person's subscriptions, names, folders, and articles stay as they were.
7. **Given** this person already follows the address on another subscription, **When** they try to change this feed to that address, **Then** the dialog explains that they already follow it and this feed's name, address, site address, and folder stay as they were.
8. **Given** a feed address or site address that is not an http or https address, or a display name longer than 200 Unicode code points, **When** they save, **Then** the dialog explains the problem and none of the feed's details change.
9. **Given** the person opens Edit, **When** they cancel or dismiss the dialog, **Then** the feed is unchanged.

---

### User Story 3 - Export an OPML Subscription List (Priority: P2)

A signed-in person downloads their whole library as one OPML file so they can open it in another reader. The file contains every folder, including empty folders, and every feed, with the display name, the feed address, the site address when they have set one, and the folder the feed is in. It does not contain articles, read marks, or stars. Another person's library is not in the file.

**Why this priority**: Leaving Weir depends on a file other readers already accept. Editing a single feed is useful before a full export exists.

**Independent Test**: With two folders, one empty, and a mix of named, unnamed, filed, and unfiled feeds, export a file. Confirm every feed and folder is present with the right name, address, site address, and folder, and that articles and another person's feeds are absent. Export again from an empty library and confirm the file is still a valid subscription list with nothing in it.

**Acceptance Scenarios**:

1. **Given** a library with folders and feeds, **When** the person chooses Export OPML, **Then** they receive one OPML 2.0 file of that whole library, and the reader confirms the export without claiming that any feed was fetched.
2. **Given** a feed with a display name and a site address inside a folder, **When** the file is inspected, **Then** that feed is nested in that folder and carries that display name as both its title and its text, the feed address as xmlUrl, the site address as htmlUrl, and type rss.
3. **Given** a feed with no display name and no site address, **When** the file is inspected, **Then** the name written for it is the same label the reader shows from the address, and htmlUrl is omitted.
4. **Given** an unfiled feed and an empty folder, **When** the file is inspected, **Then** the unfiled feed is at the top level of the list and the empty folder is present with no feeds inside it.
5. **Given** an empty library, **When** the person exports, **Then** they receive a valid OPML 2.0 file that contains no feeds and no folders.
6. **Given** two people with different libraries, **When** one exports, **Then** the file contains only that person's folders and feeds.

---

### User Story 4 - Import an OPML Subscription List (Priority: P2)

A signed-in person brings a subscription list from another reader into the library they already have. They choose a file, see a summary of what will be added, what they already follow, and what will be skipped, and then confirm. Confirming adds the new folders and feeds. It does not remove or rewrite anything already in the library, and it does not fetch feeds. Cancelling the summary changes nothing.

**Why this priority**: Arriving in Weir with an existing library is the other half of moving freely. Export is independently useful, and import builds on the same folder and feed records.

**Independent Test**: Import a file that mixes new feeds, a feed this person already follows, a nested category, and one outline that is not a feed address. Confirm the summary counts, cancel once and confirm the library is unchanged, then confirm and check that only the new feeds and folders appear, the existing feed is untouched, and no articles are presented as already fetched.

**Acceptance Scenarios**:

1. **Given** a valid OPML file and an empty library, **When** the person confirms the summary, **Then** each folder and feed from the file appears with its display name, feed address, site address when the file has one, and folder, and the reader confirms how many feeds were added without claiming they were fetched.
2. **Given** a file the person has chosen, **When** the summary is showing, **Then** it states how many feeds will be added, how many are already in the library, how many folders will be created, and how many outlines will be skipped. **When** they cancel or dismiss it, **Then** the library is unchanged.
3. **Given** the person already follows an address in the file, **When** they confirm, **Then** that subscription keeps its current name, folder, site address, articles, and personal read and star state, and the summary counted it as already in the library.
4. **Given** the file has a category News containing a category World with a feed, and also a feed directly in News, **When** they confirm, **Then** the first feed is in a folder named "News / World" and the second feed is in a folder named News. The reader still has a single level of folders.
5. **Given** the file repeats one feed address, includes an outline that is not an http or https feed address, and names a folder that already exists, **When** they confirm, **Then** the address is added once, the invalid outline is skipped, new feeds for the existing folder name go into that folder, and a second folder of that name is not created.
6. **Given** a file that is not an OPML subscription list, a file larger than 1 MB, a file with more than 2,000 feed outlines, or a file with no feeds and no folders, **When** the person chooses it, **Then** the reader explains why it cannot be imported and the library is unchanged.
7. **Given** the person confirms a summary that the reader then fails to apply, **When** the failure is shown, **Then** the library is unchanged.
8. **Given** the person exports their library and a different signed-in person with an empty library imports that file, **When** import completes, **Then** the second person has the same folder names, feed addresses, display names, and site addresses. Articles, read marks, and stars are not part of the transfer.

---

### Edge Cases

- The person saves a folder's current name again. The save succeeds and the name stays.
- The person saves a feed without changing the address. That feed's articles and this person's read and star marks for those articles stay.
- The person changes a feed to a spelling of the address that same subscription already follows, such as adding a trailing slash the library already treats as the same feed. The subscription stays, and its articles and personal read and star state stay.
- The person changes a feed to a spelling of an address that a different subscription of theirs already follows. The dialog explains that they already follow it, and the feed they were editing stays as it was.
- Two feeds may share a display name. Folder names may not.
- "News" and "news" are different folder names, because folder names match exactly after surrounding spaces are removed.
- A folder name or feed display name longer than 200 Unicode code points is rejected in Edit. On import, an outline whose folder name or display name is longer than 200 Unicode code points is skipped and counted.
- A nested category whose joined name is longer than 200 Unicode code points is skipped, along with the feeds that would have been filed only under that name.
- A folder outline with no title and no text is ignored, and the outlines inside it are treated as if that segment were not there. Feeds with no remaining folder name are unfiled.
- An outline that has a feed address is a feed. Outlines nested under that feed are skipped and counted. They do not become folders.
- A feed outline may name a single folder in a category attribute. That folder is used only when the feed is not already inside a folder outline. When both are present, the folder outline wins.
- Import accepts an OPML subscription list whose version is 1.0, 2.0, or omitted, as long as it contains outline entries. Export always writes version 2.0.
- A display name in the file comes from the outline title when that title is not blank, otherwise from the outline text, otherwise the feed has no custom name. Export writes the reader's display label into both title and text.
- The person edits a folder or feed that was deleted, or chooses a folder that was deleted, before the save completes. The dialog explains that it is no longer available, and nothing else is changed.
- Changing a feed to a different address does not restore, and does not promise to restore, read marks or stars if the person later follows the old address again.
- Import of a feed this person already follows does not refresh that feed and does not mark any article read or unread.
- A file that contains only empty folders is a valid import: the summary offers those folders, and confirming creates them.
- A site address in the file that is not http or https is omitted. The feed is still added when its feed address is http or https.
- An outline more than 32 levels deep is skipped and counted. A feed address on it still counts toward the 2,000 limit.
- The exported file lists folders, and the feeds inside them, in Unicode code point order.
- Punctuation, accents, and symbols such as & in folder names and feed names survive edit, export, and import.
- The same person's other clients show the renamed folder, the edited feed, and the imported subscriptions as ordinary folders and feeds in their library.
- New dialogs and the import summary stay on screen at a 320px width, do not make the page scroll sideways, can be completed and dismissed from the keyboard, keep focus inside while open, and show which control has focus.
- Export and import are absent until the person is signed in, and they never include or change another person's library.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Folder edit, feed edit, OPML export, and OPML import MUST be available only to a signed-in person, and MUST read and change only that person's folders and feeds.
- **FR-002**: A folder menu MUST offer Add feed, Edit, and Delete. Edit MUST open with the current name and MUST be the only way to change that folder. Saving a new name MUST show that name in navigation and in the list header when the folder is selected, MUST keep the same feeds in the folder, and MUST still be in effect on a later visit. Cancel or dismiss MUST leave the name unchanged.
- **FR-003**: A folder name MUST be rejected, with an explanation in the dialog and with the stored name left unchanged, when it is blank after surrounding spaces are removed, longer than 200 Unicode code points, or exactly the same as another folder this person already has. Saving the folder's current name MUST succeed and keep that name.
- **FR-004**: A feed menu MUST offer Edit, Move, and Unsubscribe. Edit MUST open with the current display name, feed address, site address, and folder, including an empty display name or site address when none is stored, and Unfiled when the feed has no folder.
- **FR-005**: Saving a feed MUST apply the display name, feed address, site address, and folder together. When any of those values is rejected, the feed MUST stay as it was before the save. Cancel or dismiss MUST leave the feed unchanged. A successful save MUST give a brief confirmation that does not claim the feed was fetched.
- **FR-006**: Clearing the display name MUST remove the custom name so the reader labels the feed from its address again. A display name longer than 200 Unicode code points MUST be rejected. Two feeds MAY use the same display name.
- **FR-007**: The feed address MUST be an http or https address. An address this person already follows on another subscription, including a spelling the library already treats as that same feed, MUST be rejected and this subscription MUST stay unchanged. Saving the address this subscription already follows MUST keep its articles and this person's read and star state for those articles.
- **FR-008**: Saving a different feed address MUST leave this subscription on that new address with the display name and folder from the same save. Articles from the previous address MUST leave this person's library, and an open article from that previous address MUST close. The edited feed MUST stay selected. When the new address has no saved articles yet, the list MUST use the reader's existing explanation that articles appear after the next update. The save MUST NOT fetch the feed. Other people's subscriptions, names, folders, site addresses, and articles MUST stay unchanged.
- **FR-009**: The site address is optional. When it is not empty it MUST be an http or https address. Clearing it MUST remove the stored site address. An invalid site address MUST reject the whole save.
- **FR-010**: The folder chosen in Edit MUST become the feed's folder, including Unfiled. Move MUST remain on the feed menu and MUST still change only the folder.
- **FR-011**: The account menu MUST show the signed-in username, a divider, Import OPML, Export OPML, a divider, and Sign out, in that order.
- **FR-012**: Export OPML MUST give the person one OPML 2.0 file of their whole library. The file MUST include every folder, including empty folders, and every feed. A feed MUST include the display label the reader shows, written as both title and text; the feed address as xmlUrl; type rss; and the site address as htmlUrl only when one is stored. A feed MUST be nested in its folder outline. Unfiled feeds MUST be top-level outlines. Folders MUST be ordered by Unicode code point, and feeds MUST be ordered by Unicode code point of the label written in the file. That is the same order as comparing the UTF-8 text directly. The on-screen list may use the reader's locale order. The file MUST NOT contain articles, read marks, stars, or any other person's folders or feeds.
- **FR-013**: Export of an empty library MUST still succeed and MUST produce a valid OPML 2.0 file with no feeds and no folders. For a library of 500 feeds, the file MUST be ready within 10 seconds of choosing Export. Export MUST give a brief confirmation and MUST NOT claim that a feed was fetched.
- **FR-014**: Import MUST start when the person chooses a file. Before any folder or feed is added, the reader MUST show how many feeds will be added, how many are already in this library, how many folders will be created, and how many outlines will be skipped. Confirm MUST apply that summary. Cancel or dismiss MUST add nothing.
- **FR-015**: Import MUST add to the current library. It MUST NOT remove existing folders or feeds, and it MUST NOT change the name, folder, site address, articles, or personal read and star state of a subscription this person already follows. An address already in the file more than once MUST be added at most once.
- **FR-016**: A new feed from the file MUST be stored with the file's display name, feed address, site address when that site address is an http or https address, and folder. A site address that is not http or https MUST be omitted and the feed MUST still be added. A missing display name MUST leave the feed with no custom name. A folder name that this person already has MUST be reused. Import MUST NOT fetch feeds. After a successful confirm, navigation MUST show the new folders and feeds, and a feed with no saved articles yet MUST use the reader's existing empty-feed explanation.
- **FR-017**: Nested folder outlines MUST become one single-level folder whose name is the non-empty path segments joined by " / ". A folder outline with no title and no text MUST be ignored and its children MUST be treated as one level higher. A category on a feed outline MUST be used as its folder only when that feed is not already inside a folder outline. An outline with a feed address MUST be a feed, and outlines nested under it MUST be skipped. An outline that is not a folder and has no http or https feed address MUST be skipped. An outline nested more than 32 levels deep MUST be skipped and counted, and a feed address on that outline still counts toward the 2,000 limit. An outline whose folder name or display name is longer than 200 Unicode code points MUST be skipped. Every skip MUST be included in the summary count.
- **FR-018**: The display name read from an outline MUST be its title when the title is not blank, otherwise its text, otherwise no custom name. Import MUST accept an OPML list whose version is 1.0, 2.0, or missing. Export MUST write version 2.0.
- **FR-019**: The reader MUST reject, with an explanation and with no library change, a file that is not an OPML subscription list, a file larger than 1 MB, a file with more than 2,000 feed outlines, and a file that contains no feeds and no folders. A file of 1,000 valid feeds that is within 1 MB MUST be acceptable. A file that contains only empty folders MUST be acceptable and MUST create those folders on confirm.
- **FR-020**: After the person confirms, either every accepted folder and feed from the summary is added, or the library is left unchanged and the reader explains that the import did not complete. A failure while registering the shared feed is the second outcome: no folder and no subscription from that confirm is kept.
- **FR-021**: Exporting one person's library and importing that file into a different signed-in person's empty library MUST reproduce the folder names, feed addresses, display names, and site addresses. It MUST NOT reproduce articles, read marks, or stars.
- **FR-022**: Edit dialogs and the import summary MUST be usable at a 320px width without horizontal page scrolling, MUST be dismissible with Escape, MUST be completable from the keyboard, MUST keep focus inside while open, and MUST show a visible focus indicator. A failed save MUST explain the problem, leave what the person typed in the dialog, and leave the library unchanged.
- **FR-023**: A renamed folder, an edited feed, and subscriptions added by import MUST be the same folders and feeds the person's other clients already show for this account.
- **FR-024**: This feature MUST NOT offer a replace-library import, nested folders the person can create or browse, transfer of articles or read and star state, folder color, folder description, folder icon, a per-feed update schedule, or a fetch started by edit or import.

### Key Entities

- **Folder**: A single-level name belonging to one person. The name is the only property they can edit. It holds that person's feeds. Names are unique for that person by exact match after surrounding spaces are removed.
- **Feed**: One person's subscription. The properties they can edit are the display name, the feed address, the site address, and the folder. The display name is optional. The site address is the public website and is optional. Unsubscribing still removes the subscription from this person only.
- **Subscription file**: An OPML list of folders and feeds. A feed entry carries the display name, the feed address (xmlUrl), and, when present, the site address (htmlUrl). A folder entry carries its name and the feeds inside it. The file is a subscription list, not a copy of articles or personal reading state.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A person can rename a folder and see the new name in navigation in under 30 seconds. Every feed that was in the folder is still in it. A blank name or a duplicate name leaves the original name in place.
- **SC-002**: A person can change a feed's display name, site address, and folder and see the new name without leaving the reader. Clearing the name restores the label taken from the address. Reopening Edit shows the values that were saved.
- **SC-003**: After a person changes a feed to an address they do not already follow, their library no longer shows articles from the old address, and another person who follows the old address still sees that address, its name, and its articles.
- **SC-004**: For a library of 100 feeds, a person can export a file and identify from that file alone every feed's display label, feed address, folder, and site address when one was set. Choosing Export produces the file within 10 seconds for a library of 500 feeds.
- **SC-005**: A person can import a valid 100-feed file into an empty library and see every included feed and folder after confirming, in under 2 minutes from the confirmation, and the reader does not present those feeds as already updated.
- **SC-006**: When half of a file's addresses are already in the library, confirming adds only the new feeds and folders and leaves each existing subscription's name and folder unchanged. Cancelling the summary changes zero folders and zero feeds.
- **SC-007**: A file that is not a subscription list, a file larger than 1 MB, and a file with more than 2,000 feeds each change zero folders and zero feeds. A failed confirm changes zero folders and zero feeds.
- **SC-008**: A second person with an empty library, importing the first person's export, ends with the same number of folders and feeds and the same names, addresses, and site addresses. None of the first person's read marks or stars appear for the second person.
- **SC-009**: A person can open, complete, and dismiss folder edit, feed edit, and the import summary from the keyboard at a 320px width, with no horizontal scrolling.

## Assumptions

- A folder has no other personal property worth editing. Color, description, icon, and nesting are not added. Edit replaces the folder menu's Rename action so there is one name-change action: Edit.
- A feed's editable properties are the display name, the feed address, the site address, and the folder. Move stays as the quick way to change only the folder. Custom icons, credentials, and a personal update schedule are not added.
- Folder names continue to match exactly after trimming. Differing only by capitalization does not make two names the same.
- The display-name and folder-name limit is 200 Unicode code points. The import limits are 1 MB and 2,000 feed outlines. A normal export of those 2,000 feeds fits in 1 MB. These bounds exist so a broken or hostile file cannot stall the reader, and so labels still fit the navigation the reader already uses. Outlines nested more than 32 levels deep are skipped for the same reason. Export order is Unicode code point order so the file does not depend on the browser's locale.
- Import adds to the library the person already has. It does not wipe that library, and it does not overwrite a subscription they already follow. That keeps a partial library and any names they have already edited.
- Nested categories in a file become one folder named with " / " between the levels, because the reader has one folder level and a joined name keeps "News / World" distinct from "News".
- OPML here is the subscription list other readers exchange. Articles, read marks, and stars are account data and are not part of that file.
- Import and export live in the account menu because they apply to the whole library. Create folder and Add feed stay where they are.
- The reader does not fetch when a person edits an address or imports a list. Feeds continue to update on the application's existing schedule, and the existing empty-feed message covers an address that has no saved articles yet.
- An address this library already treats as a duplicate on subscribe is also a duplicate during edit and import. This feature does not define a new set of address-matching rules.
- Other clients of the same account keep using the same folders and subscriptions. This feature does not add a second subscription-file command for those clients. Subscriptions created or edited here are the ones those clients already list.
- No git branch is created by this specification. Branch creation is not part of this step.
