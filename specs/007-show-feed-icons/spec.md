# Feature Specification: Show Feed Icons

**Feature Branch**: `007-show-feed-icons`

**Created**: 2026-11-26

**Status**: Draft

**Input**: User description: "currently, all feeds are visualized with a placeholder image. as an user i want to see the feed icon (e. g. the favicon, or the icon defined in the feed.xml) so that i can visually differentiate between them."

## User Scenarios & Testing *(mandatory)*

A signed-in reader can tell feeds apart by the picture the publisher provides, not only by the name. Today every feed is drawn with the same generic feed mark. This feature replaces that mark with the feed's own icon wherever a specific feed is shown, and leaves the generic mark in place when no usable icon exists.

The icon belongs to the feed address. Everyone who follows that address sees the same picture. It is collected during the ordinary feed check. Opening the reader does not contact the news site.

### User Story 1 - Tell feeds apart by their icon (Priority: P1)

A reader with several feeds sees each feed's own icon beside its name in the library, beside the source name on each article card, and beside the source name of the open article. Two feeds with different publisher icons no longer look the same. The icon is the picture the feed document names when it names one, and otherwise the site's favicon.

**Why this priority**: Visual distinction is the request. A library of identical marks fails it even if names are correct.

**Independent Test**: Follow three feeds that publish three different icons: one that names a small icon in the feed document, one that names only a larger logo in the feed document, and one that names no picture but whose website publishes a favicon. After each feed's first successful check, confirm the navigation row, an article card, and the open article all show that feed's picture, and that the three pictures differ.

**Acceptance Scenarios**:

1. **Given** a feed document that names a small icon, **When** the feed has been checked successfully, **Then** the library row, each of that feed's article cards, and the open article show that icon rather than the generic feed mark.
2. **Given** a feed document that names no small icon but names a larger logo or channel image, **When** the feed has been checked successfully, **Then** that larger picture is shown in the same places, fitted inside the icon slot.
3. **Given** a feed document that names no picture, and the feed names a website that publishes a favicon, **When** the feed has been checked successfully, **Then** that website's favicon is shown in the same places.
4. **Given** a feed document that names no picture and names no website, and the site that hosts the feed address publishes a favicon, **When** the feed has been checked successfully, **Then** that host's favicon is shown.
5. **Given** a feed that names both its own icon and a website favicon, and the two pictures differ, **When** the feed has been checked successfully, **Then** the icon named by the feed document is shown.
6. **Given** the reader is showing All articles from several feeds, **When** the reader looks at the list, **Then** each card shows the icon of the feed that article came from, so mixed sources are distinguishable without reading the source name.
7. **Given** a feed inside a folder and an unfiled feed, on a wide, medium, or narrow layout, **When** the reader looks at either feed, **Then** each shows its own icon in the library row.

---

### User Story 2 - Keep a clear mark when no icon can be shown (Priority: P1)

A feed with no icon, or whose icon cannot be used, still looks like a feed. The name stays visible, articles still arrive, and the generic feed mark stays in the icon slot. A broken, oversized, or unsafe picture never replaces the name and never appears as a broken image.

**Why this priority**: Most libraries include feeds that publish no icon. Replacing the generic mark with a blank or a broken image would make the library worse.

**Independent Test**: Follow a feed that names no icon and whose site has no favicon, a feed whose only icon address is missing, and a feed whose icon is not a picture. Confirm each row still shows the generic feed mark and the feed name, and that articles from those feeds are listed.

**Acceptance Scenarios**:

1. **Given** a feed with no icon in the document and no favicon on its website or host, **When** the reader looks at that feed, **Then** the generic feed mark and the feed name are shown.
2. **Given** a feed whose chosen icon address does not answer, redirects more than five times, is not a normal web address, or answers with something that is not a picture, **When** the check finishes, **Then** that candidate is skipped, a later usable candidate is used if one exists, and otherwise the generic feed mark is shown.
3. **Given** a picture larger than 1 megabyte, or larger than 1024 pixels on its longer side, **When** that picture is the candidate, **Then** it is skipped as unusable.
4. **Given** an icon that contains instructions, loads other resources, or is anything other than a picture, **When** that icon is the candidate, **Then** it is rejected and is not shown.
5. **Given** an icon address that the feed check would already refuse (a private, loopback, link-local, or metadata target), **When** the icon is collected, **Then** that address is skipped and the article check is not failed for that reason.
6. **Given** a stored icon that can no longer be displayed, **When** the reader draws the feed, **Then** the generic feed mark is shown and the feed name remains readable. No broken-image marker is shown.
7. **Given** the icon lookup is slow or fails, **When** the feed check stores articles, **Then** those articles are still stored and the check is not failed because of the icon.

---

### User Story 3 - Share one current icon per feed address (Priority: P2)

Two people who follow the same address see one picture, collected once. A publisher who changes the icon is reflected after the next successful check. A person who starts following an address that was already checked sees the stored icon without waiting for another check. Nobody picks a personal icon.

**Why this priority**: The reading view is already useful once each library row has an icon. Sharing and refresh keep that picture honest as the library and the publisher change.

**Independent Test**: With two accounts following one address, confirm one icon lookup serves both. Replace the publisher's icon, wait for the next successful check, and confirm both accounts see the new picture on the next library load. Add a third account after the icon is stored and confirm the picture is already there.

**Acceptance Scenarios**:

1. **Given** two people follow the same feed address, **When** the icon is collected, **Then** the news site is contacted once for that icon and both people see the same picture.
2. **Given** a stored icon, **When** another person follows that address, **Then** they see the stored picture as soon as the feed appears in their library, without a new check solely to fetch the icon.
3. **Given** a publisher replaces the icon or its address, **When** the next check of that feed succeeds, **Then** the stored picture is replaced, and a reader who opens or reloads the library after that check sees the new picture.
4. **Given** a check that cannot retrieve a new picture, **When** a usable picture was already stored, **Then** the stored picture is kept.
5. **Given** a person unsubscribes, **When** someone else still follows that address, **Then** the remaining person still sees the icon.
6. **Given** the last follower leaves and the feed is removed, **When** that address is followed again later, **Then** the icon is collected again with the new check rather than reused from the removed feed.

---

### Edge Cases

- The feed document includes the picture itself instead of an address. That picture is the feed-declared icon and no further request is made for it.
- The icon address is relative to the feed. It is resolved against the feed's own address and then treated like any other icon address.
- The feed names a website on a different host than the feed address (a syndication host, for example). The favicon is taken from the named website first. The feed host's favicon is used only when the document names no usable picture and the website has no usable favicon.
- The website names several favicons. The square icon whose size is closest to the icon slot is preferred. If none declares a size, the page's general icon is used. If the page names none, the conventional favicon at the site root is used.
- Atom names both a small icon and a logo. The small icon wins when it is usable. JSON Feed names both a favicon and a list icon. The favicon wins when it is usable. RSS names a channel image; that image is the feed-declared picture.
- A feed check succeeds and the icon lookup is still unfinished at the check's ordinary time limit. Articles are kept, the generic mark stays until a picture is stored, and a later check may store the picture.
- Folders, All articles, Unread, and Starred keep the marks they use today. They are not feeds and do not take a feed icon.
- Article body images and card thumbnails stay as they are. The feed icon does not replace a thumbnail, and a thumbnail does not replace a missing feed icon.
- The icon sits inside the existing feed row and article controls. Choosing it selects the feed or opens the article, as that control already does. It is not a separate link to the publisher.
- A wide logo is fitted entirely inside the square slot without stretching. It is not cropped to a detail and not drawn outside the slot.
- An animated picture is allowed when it is only a picture. It still occupies the same slot and cannot navigate the reader or load other resources.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Wherever the reader identifies a specific feed with the generic feed mark today, it MUST show that feed's stored icon when one exists. Those places are the library row (inside a folder or unfiled), the source line of an article card, and the source line of the open article. Wide, medium, and narrow layouts MUST all show it.
- **FR-002**: The feed name MUST remain visible beside the icon. The icon MUST NOT replace the name. The picture MUST be decorative for assistive technology, because the name is already the label.
- **FR-003**: The icon slot MUST stay the same small square the generic feed mark occupies today. The picture MUST be fitted entirely inside that square without stretching. A non-square picture MUST NOT be cropped down to a fragment.
- **FR-004**: The picture MUST be chosen in this order, skipping any candidate that is missing or unusable: (1) the small icon named by the feed document, (2) the larger logo or channel image named by the feed document, (3) the favicon of the website the feed names, (4) the favicon of the site that hosts the feed address. The first usable candidate wins.
- **FR-005**: A feed-declared picture includes an RSS channel image, an Atom icon, an Atom logo, a JSON Feed favicon, a JSON Feed list icon, and a picture embedded in the document rather than linked. When both a small icon and a larger logo are present, the small icon is candidate (1) and the larger logo is candidate (2).
- **FR-006**: A favicon is the icon the website names for that purpose. When the page names several, the square icon closest in size to the slot is preferred; if none declares a size, the page's general icon is used; if the page names none, the conventional favicon at the site root is used.
- **FR-007**: Relative icon addresses MUST be resolved against the feed's own address. An address that redirects MUST be followed for at most five redirects and MUST end on a normal web address (http or https). Any other scheme, or a longer chain, is unusable.
- **FR-008**: A candidate is unusable when it does not answer, is not a picture, is larger than 1 megabyte, is larger than 1024 pixels on its longer side, contains instructions or loads other resources, or uses an address the feed check would refuse (private, loopback, link-local, or metadata). Unusable candidates MUST be skipped. Ordinary picture files, including the icon files browsers use for tabs, are usable. An animated picture is usable only when it remains a picture and cannot navigate the reader or load other resources.
- **FR-009**: Icon collection MUST happen as part of the ordinary feed check, under the same safety limits as that check. Opening or scrolling the reader MUST NOT contact the news site to obtain icons. The reader MUST show the stored picture.
- **FR-010**: A failed, slow, or refused icon lookup MUST NOT fail the feed check, MUST NOT drop articles that the check would otherwise store, and MUST NOT push the check past its ordinary time limit. When no picture is stored yet, the generic feed mark MUST be shown.
- **FR-011**: Each successful check MUST try to collect the icon again. A changed picture MUST replace the stored one. A failed recollection MUST keep the last usable stored picture.
- **FR-012**: One feed address MUST have one stored icon, shared by every follower. A new follower of an address that already has an icon MUST see it without a separate icon check. The icon MUST be removed with the feed when the last follower leaves.
- **FR-013**: Readers MUST NOT upload, choose, or override an icon. Two followers of one address MUST NOT see different icons.
- **FR-014**: Folders and the All, Unread, and Starred views MUST keep their current marks. Article thumbnails and body images MUST be unchanged.
- **FR-015**: While a usable icon is not yet stored, and whenever the stored picture cannot be drawn, the reader MUST show the same generic feed mark it uses today, with the feed name, and MUST NOT show a broken-image marker.

### Key Entities

- **Feed icon**: The picture stored for one feed address. It records the picture itself and which kind of candidate supplied it (feed document or site favicon) so a later check can replace it. It is shared by every follower of that address. It is not chosen per person and is not part of an article.
- **Icon candidate**: One possible picture for a feed: a small feed icon, a larger feed logo or channel image, the website favicon, or the feed host's favicon. Candidates are tried in that order. Only a usable picture is stored.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a library of 10 feeds that each publish a distinct usable icon, all 10 library rows show those 10 pictures, none of the 10 shows the generic feed mark, and a person can pair each row with its publisher by the picture alone.
- **SC-002**: A newly followed feed that publishes a usable icon shows that icon at the same time its first articles appear. The reader does not wait for a second check or a separate icon action.
- **SC-003**: After icons are stored, they appear with the library in the same load as the feed names. Opening a library of 50 feeds does not contact those news sites in order to paint icons.
- **SC-004**: For feeds with no usable icon, 100% of their library rows and article cards still show the generic feed mark and the feed name, and 100% of the articles that the check stored are still listed.
- **SC-005**: Two accounts that follow the same address see the same icon. After the publisher changes the picture, both see the new picture on the next library load that follows the next successful check, without either person editing the feed.
- **SC-006**: When the icon address fails, 100% of article checks that would have succeeded without this feature still succeed, and the reader shows either the last stored picture or the generic feed mark.

## Assumptions

- The only surfaces in scope are the signed-in Weir reader: library rows, article cards, and the open article. Third-party sync clients keep their current icon behavior. Import and export do not gain an icon field.
- People cannot upload or assign a custom icon. The publisher's picture is the only source.
- "The icon defined in the feed" means the picture the feed document names: an RSS channel image, an Atom icon or logo, a JSON Feed favicon or list icon, or a picture embedded in the document. The favicon is the fallback when the document names nothing usable.
- The website used for the favicon is the site address the feed already names. When it names none, the site that hosts the feed address is used.
- The icon is collected by the same feed check that already contacts news sites, and is kept with the shared feed. The reader shows that stored copy. This keeps feed checking as the only path that contacts publishers, and it avoids revealing the reader's network address to every publisher while the library is on screen.
- Icon lookup uses the feed check's existing safety limits, including size limits, time limits, and refusal of private, loopback, link-local, and metadata targets. A refused icon address is a skipped candidate, not a failed article check.
- The generic feed mark, folder marks, and the All, Unread, and Starred marks stay as they are today.
- A reader that is already open picks up a replaced icon the next time the library is loaded. There is no separate "refresh icons" action and no requirement that an open page change the picture instantly.
- Display size is the current generic feed mark's slot, not a large logo treatment and not a new theme.
