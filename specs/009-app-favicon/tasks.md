---
description: "Task list for the Weir application icon"
---

# Tasks: Application Favicon

**Input**: Design documents from `/specs/009-app-favicon/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Included. plan.md Testing, quickstart.md section 1, and constitution XIII require `web/src/app-icon.test.ts` to read the files the browser will receive. Author each story's assertions before the files that make them pass. A new assertion fails until the implementation task named in its description exists. The browser checks in quickstart section 3 stay manual.

**Organization**: Tasks are grouped by user story. US1, US2, and US3 share `web/src/app-icon.test.ts` and `web/index.html`. Do not edit those two files in parallel. Raster files are independent of each other once `web/public/favicon.svg` exists.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1–US3 match spec.md
- Setup, Foundational, and Polish tasks have no story label

## Path Conventions

- Drawing and rasters: `web/public/`
- Document links: `web/index.html`
- File contract: `web/src/app-icon.test.ts`
- Contract text: `specs/009-app-favicon/contracts/ui.md`, `specs/009-app-favicon/data-model.md`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Keep this feature inside the existing reader build. No new module, route, table, or chart value.

- [X] T001 Leave `go.mod`, `go.sum`, `cmd/`, `internal/`, `db/migrations/`, `charts/weir/`, and the React components under `web/src/reader/` unchanged. Do not add a package to `web/package.json`. The API static handler in `internal/api/httpserver/web.go` already serves files at the reader root and already allows same-origin images. The untagged placeholder `internal/api/webui/placeholder/index.html` stays the stub

**Checkpoint**: The worktree has no Go, chart, or reader-component diff for this feature

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: One drawing that every size copies. No story can show the mark before this file exists.

**⚠️ CRITICAL**: No user story work begins until this phase is complete

- [X] T002 Draw `web/public/favicon.svg` to the application mark in `specs/009-app-favicon/data-model.md`. ViewBox `0 0 32 32`. Ground is paper `#f6f1e7`, full bleed to the canvas edge. The letter is a filled W in ink `#2c2a26`. The accent is a terracotta `#c4654a` bar under the letter, about the letter's width. The letter and the bar lie inside the centered 60% of the square. An ink stroke one unit wide on this 32-unit canvas sits on the outer edge. Shapes and fills only: no `script`, no `foreignObject`, no stylesheet, no webfont, and no `http:` or `https:` reference

**Checkpoint**: `web/public/favicon.svg` exists and contains `#f6f1e7`, `#2c2a26`, and `#c4654a`

---

## Phase 3: User Story 1 — Find Weir among many tabs (Priority: P1) 🎯 MVP

**Goal**: The sign-in page, the library, and an open article show one tab icon: the W on warm paper with the terracotta bar. The tab title stays Weir

**Independent Test**: Open those three pages as tabs beside at least eight other sites. Each Weir tab shows that mark and the title Weir. The article tab does not show the feed's picture. A tab too narrow to show the title still shows a complete W

### Tests for User Story 1

- [X] T003 [US1] Create `web/src/app-icon.test.ts`. Read `web/index.html` and `web/public/` from disk. Expect `<title>Weir</title>`, `rel="icon"` for `/favicon.svg` with type `image/svg+xml`, and `rel="icon"` for `/favicon-32.png` with type `image/png` and size `32x32`. Expect the SVG to contain `#f6f1e7`, `#2c2a26`, and `#c4654a`, and to contain no `script`, no `foreignObject`, and no `http:` or `https:` reference. Parse the PNG IHDR of `web/public/favicon-32.png` and expect width 32 and height 32. Do not assert the apple-touch icon, the manifest, or `favicon.ico` yet. Expected to fail before T004 and T005, because those files and links are absent

### Implementation for User Story 1

- [X] T004 [P] [US1] Render `web/public/favicon.svg` to `web/public/favicon-32.png` at 32×32. The IHDR width and height are 32. The pixels are that same drawing, not a second logo. Do not add an image dependency to `web/package.json`

- [X] T005 [P] [US1] In `web/index.html`, add the two icon links from `specs/009-app-favicon/contracts/ui.md` for `/favicon.svg` and `/favicon-32.png`. Keep `<title>Weir</title>`. Do not add the apple-touch link or the manifest link in this task

**Checkpoint**: `npm test` in `web/` passes T003. A browser tab of the reader shows the mark and the title Weir. US2 and US3 files are not required for this check

---

## Phase 4: User Story 2 — Recognize a saved bookmark (Priority: P1)

**Goal**: A bookmark saved from the sign-in page or from an article shows the same mark and the name Weir. A client that requests `/favicon.ico` receives that mark instead of a missing file

**Independent Test**: Save a bookmark from the sign-in page and another from an open article. Both show the tab's icon and the name Weir. `web/public/favicon.ico` is byte-for-byte `web/public/favicon-32.png`

### Tests for User Story 2

- [X] T006 [US2] Extend `web/src/app-icon.test.ts`. Expect `web/public/favicon.ico` to be byte-for-byte equal to `web/public/favicon-32.png`. Leave the US1 assertions in place. Expected to fail before T007, because `favicon.ico` is absent

### Implementation for User Story 2

- [X] T007 [US2] Write `web/public/favicon.ico` as the same bytes as `web/public/favicon-32.png` from T004. Do not draw a different picture and do not wrap the bytes in an ICO container

**Checkpoint**: `npm test` in `web/` passes T003 and T006. A new bookmark shows the Weir mark. An older bookmark may keep its previous icon until the browser refreshes it

---

## Phase 5: User Story 3 — Keep one mark wherever the site is saved (Priority: P2)

**Goal**: A home-screen shortcut, a pin, history, and the tab switcher use the same drawing. A circular or rounded crop still contains the whole W and the bar

**Independent Test**: Add the site to a home screen or pin it, and open history and the tab switcher. Each shows the tab's mark. A rounded crop still contains the whole W. The larger icon is not a second logo

### Tests for User Story 3

- [X] T008 [US3] Extend `web/src/app-icon.test.ts` for quickstart section 1. Expect `rel="apple-touch-icon"` for `/apple-touch-icon.png` with size `180x180`, and `rel="manifest"` for `/site.webmanifest`. Parse `web/public/site.webmanifest`: `name` and `short_name` are Weir, `display` is `browser`, `theme_color` and `background_color` are `#f6f1e7`, `/icon-192.png` is `192x192` `image/png` purpose `any`, and `/icon-512.png` is `512x512` `image/png` listed for purpose `any` and purpose `maskable`. PNG IHDR sizes are 180×180, 192×192, and 512×512 for `apple-touch-icon.png`, `icon-192.png`, and `icon-512.png`. Expected to fail before T009–T013, because those files and links are absent

### Implementation for User Story 3

- [X] T009 [P] [US3] Render `web/public/favicon.svg` to `web/public/apple-touch-icon.png` at 180×180. The IHDR width and height are 180. Same drawing as the SVG, with the letter and the bar inside the centered 60%

- [X] T010 [P] [US3] Render `web/public/favicon.svg` to `web/public/icon-192.png` at 192×192. The IHDR width and height are 192

- [X] T011 [P] [US3] Render `web/public/favicon.svg` to `web/public/icon-512.png` at 512×512. The IHDR width and height are 512. This file is also the maskable icon; do not draw a second composition

- [X] T012 [P] [US3] Write `web/public/site.webmanifest` to the manifest rules in `specs/009-app-favicon/contracts/ui.md`. `name` and `short_name` are Weir. `display` is `browser`. `theme_color` and `background_color` are `#f6f1e7`. Icons are `/icon-192.png` purpose `any`, `/icon-512.png` purpose `any`, and `/icon-512.png` purpose `maskable`, with the sizes and type in that contract

- [X] T013 [US3] In `web/index.html`, add `rel="apple-touch-icon"` for `/apple-touch-icon.png` and `rel="manifest"` for `/site.webmanifest`, as in `specs/009-app-favicon/contracts/ui.md`. Keep the US1 icon links and `<title>Weir</title>`

**Checkpoint**: `npm test` in `web/` passes the whole file contract. The header still shows the word Weir, and the library control is still the books picture

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Confirm the build copies the files and the page behavior matches the quickstart

- [X] T014 Run `npm test` in `web/` and confirm `web/src/app-icon.test.ts` passes with the rest of the reader tests

- [X] T015 Run `npm run build` in `web/` and confirm `internal/api/webui/dist/` contains `favicon.svg`, `favicon-32.png`, `favicon.ico`, `apple-touch-icon.png`, `icon-192.png`, `icon-512.png`, and `site.webmanifest`, and that `index.html` there still links them. These paths are outside `/assets/`, so the API must not mark them immutable for a year. Do not change `internal/api/httpserver/web.go` to do so

- [X] T016 Perform quickstart section 3 in a browser: three Weir tabs, two new bookmarks, and one home-screen or pinned shortcut. The article tab does not use a feed picture. `web/src/reader/` is unchanged

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup. Blocks every story
- **User Story 1 (Phase 3)**: Depends on Foundational. No dependency on US2 or US3
- **User Story 2 (Phase 4)**: Depends on T004, because `favicon.ico` is those bytes
- **User Story 3 (Phase 5)**: Depends on Foundational for the drawing. Its test edits `web/src/app-icon.test.ts` after T003, and T013 edits `web/index.html` after T005
- **Polish (Phase 6)**: Depends on the stories being present

### User Story Dependencies

- **User Story 1 (P1)**: First increment. After it, the tab shows the mark. Bookmarks that honor `rel="icon"` already match the tab
- **User Story 2 (P1)**: Adds `/favicon.ico` for clients that request that path. Independently checkable by comparing the two files. Not safe to write beside T004
- **User Story 3 (P2)**: Adds the shortcut sizes and the manifest. The rasters can be rendered together. The test file and `web/index.html` stay sequential with earlier stories

### Within Each User Story

- Tests are written first and fail for the reason named in the task
- US1: T003 before T004 and T005
- US2: T006 before T007
- US3: T008 before T009–T013; T013 after the manifest name exists

### Parallel Opportunities

- T004 and T005 are different files and can proceed together after T003
- T009, T010, T011, and T012 are different files and can proceed together after T008
- Do not parallelize T003, T006, and T008
- Do not parallelize T005 and T013

---

## Parallel Example: User Story 3

```bash
# After T008 is written and failing:
Task: "T009 Render web/public/apple-touch-icon.png at 180×180"
Task: "T010 Render web/public/icon-192.png at 192×192"
Task: "T011 Render web/public/icon-512.png at 512×512"
Task: "T012 Write web/public/site.webmanifest"

# Then the document links:
Task: "T013 Add apple-touch and manifest links in web/index.html"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 and Phase 2
2. Complete Phase 3
3. Stop and open the reader in a tab. The icon is the W on paper, the title is Weir, and `npm test` passes the US1 assertions

### Incremental Delivery

1. Setup + Foundational → one SVG drawing
2. User Story 1 → the tab icon (MVP)
3. User Story 2 → `/favicon.ico` matches the 32-pixel mark
4. User Story 3 → shortcuts and the manifest use that same drawing
5. Polish → quickstart sections 1 through 3

### Parallel Team Strategy

One implementer, in order. A second implementer can render T009–T012 while T008 is already written, and must not edit `web/index.html` or `web/src/app-icon.test.ts` at the same time.

---

## Notes

- [P] tasks = different files, no unfinished dependency
- [US1], [US2], and [US3] map to spec.md in that order
- Do not change feed pictures, the library books control, or the header word
- Do not add a Go handler. Vite copies `web/public/` to the root of `internal/api/webui/dist`
- The production API image still needs `GOFLAGS=-tags=weirweb` after `npm run build`, which is the existing reader embed
- Commit after each task or logical group
