# Research: Article Header Search

**Feature**: `013-article-header-search` | **Date**: 2026-12-10

The reader already lists articles through scoped, cursor-paged
`GET /v1/articles`. This research picks the smallest way to search the
full current scope from a centered header field without a search engine
or a second list path.

## 1. Where search runs

**Decision**: Extend `GET /v1/articles` with an optional `q` query
parameter. Keep folder / feed / unread / starred / cursor filters as they
are today. The store ANDs the text predicate into `rebuildListQuery`.

**Rationale**: The UI already maps selection to those filters through
`articleQueryParams`. Full-scope search means the same endpoint must
return matches beyond the currently scrolled page; client-only filtering
of loaded pages cannot meet the clarified requirement. Extending the
existing list keeps one pagination contract and one React Query path.

**Alternatives considered**:

- Client-only filter of already-fetched pages — rejected by clarification
  (search all articles in scope, not only scrolled-in items).
- A new `/v1/articles/search` resource — duplicate auth, cursor, and
  ownership rules for no gain.
- External search engine — blocked by the constitution simplicity gate
  until Postgres search measurably fails.

## 2. Match semantics in Postgres

**Decision**: Case-insensitive substring match on `items.title` only using
`ILIKE` with `%` / `_` in the user string escaped. Do **not** match
`content_html`. Trim surrounding whitespace; empty or whitespace-only `q`
means no text filter. Reject `q` longer than 200 characters with 400.

**Rationale**: Matching saved HTML bodies false-positives on markup and
URLs—for example searching `php` hits WordPress `*.php` links in unrelated
articles. Title-only substring search matches reader intent for topic
lookup without a plain-text column or HTML stripping. Escaping wildcards
prevents pattern injection. A length cap bounds cost.

**Alternatives considered**:

- Title + `content_html` substring — shipped first; rejected after
  production noise (e.g. `php` → every post with a `.php` URL).
- Strip HTML / store plain text before body match — correct for body
  search, but needs a migration or expensive per-row work; defer until
  title-only is insufficient.
- Postgres full-text search (`tsvector` / `plainto_tsquery`) — better for
  large corpora and ranking, but changes semantics from substring to
  token match and needs a migration.
- `pg_trgm` GIN indexes — useful acceleration for `ILIKE` on title at
  scale; add only if latency fails the two-second user-facing target.

## 3. Query string ownership in the UI

**Decision**: Keep the typed query in React state on the shell (or a small
header search child). Do **not** put `q` in the URL. Include the trimmed
query in the TanStack Query key so selection changes re-run the same
string against the new scope. Debounce ~250ms before the list query
updates (live filter after a short settle).

**Rationale**: Selection already lives in the URL (`view` / `feed` /
`folder` / `filter` / `article`). Putting search there would complicate
restore/last-query persistence and shareable links for little benefit.
Component state plus a query-key segment re-applies the active string when
the folder or feed changes, matching FR-010. Debounce satisfies live
filtering without a request per keystroke.

**Alternatives considered**:

- `?q=` in the URL — shareable searches, but fights `restoreSelection` /
  `lastQuery` and is not required by the spec.
- Filter only after Enter — rejected by clarification.

## 4. Header placement and placeholder

**Decision**: Add a centered search field inside `.shell-header` in
`web/src/reader/shell.tsx`, absolutely centered within the existing
`position: relative` header so left title / library button and right
account menu stay put. Placeholder uses muted `#7a7268` and names the
current scope via the shell’s existing `sourceName` (for example
`Search in News` / `Search in All articles`).

**Rationale**: The header is already a 48px ivory bar with a flex spacer.
Absolute centering avoids fighting the asymmetric left cluster on
medium/narrow. `sourceName` already encodes folder, feed, and smart-view
labels used by the list header.

**Alternatives considered**:

- Put search in `.list-header` — not the page header the spec asked for.
- Flex-grow center slot between title and account — breaks when the
  library button appears; absolute center is more stable.

## 5. Keyboard behavior

**Decision**: Document-level `keydown` for `/` focuses the search input
and calls `preventDefault` so `/` is not typed. Ignore the shortcut when
the event target is an input, textarea, select, or `contentEditable`.
Escape on the focused search input blurs it and does not clear the value.

**Rationale**: Matches clarifications (focus-only `/`; Escape blurs only).
There is no existing global shortcut layer; a small listener in the shell
(or search component) is enough. List arrow-key handling stays local to
`.list-block`.

**Alternatives considered**:

- Hotkey library — unnecessary for two keys.
- Insert `/` into the field — rejected by clarification.

## 6. Open article while filtering

**Decision**: Changing the search string must not write `selection.article`
or unload the article pane. The open article continues to load by id via
the existing `['article', id]` query even when absent from the filtered
list.

**Rationale**: Clarification requires keeping the open article. The shell
already loads the pane from the URL article id independently of the list
pages, so the default behavior already satisfies FR-015 if search only
threads `q` into the list query.

**Alternatives considered**:

- Clear or auto-select on mismatch — rejected by clarification.

## 7. Testing approach

**Decision**: API integration tests against ephemeral Postgres for `q`
combined with folder / feed / unread / starred, ownership isolation,
empty matches, wildcard escaping, and overlong `q`. Vitest for
placeholder text, debounce wiring (query key includes `q`), `/` focus /
editable suppression, and Escape blur-without-clear. Playwright covers
centered header presence, scoped live filter, and the `/` shortcut on the
built reader.

**Rationale**: Constitution XIII — contract tests on real Postgres and
browser flows on the real page, not mocked list SQL.

**Alternatives considered**:

- UI-only fake filter without API tests — would miss cross-user and
  full-scope regressions.
