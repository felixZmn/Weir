# Quickstart: Article Header Search

**Feature**: `013-article-header-search` | **Date**: 2026-12-10

Validation guide after implementation. Prefer the project’s existing
`make` targets for API tests and `make web-e2e` for the browser flow.

## Prerequisites

- Feature branch `013-article-header-search`
- Signed-in test user with at least one folder containing two feeds and
  articles whose titles differ enough to search uniquely
- API image / local test harness that already serves the reader

## 1. API contract checks

Run the ephemeral-Postgres article list tests (extend the existing
articles suite):

```bash
# project-standard API test invocation, e.g.
go test ./test/api/ -run Articles -count=1
```

Confirm at least:

| Case | Expect |
|------|--------|
| `q` matches title inside `folderId` | Only that folder’s matching items |
| `q` matches title inside `subscriptionId`; `.php` only in body HTML does not match | Only that feed’s title matches |
| `q` + `unread=true` | Matches are unread and in scope |
| Other user’s article text | Never returned |
| `q` with `%` / `_` literals | Treated as literals, not wildcards |
| `q` length > 200 | 400 |
| Empty match set | 200, `items: []` |
| Cursor with `q` | Second page stays inside the matched set |

Contract reference: [contracts/openapi-articles-search.yaml](./contracts/openapi-articles-search.yaml).

## 2. Unit / component checks

```bash
cd web && npm test
```

Cover placeholder text from `sourceName`, query-key inclusion of `q`,
`/` focus without inserting the character, editable suppression, and
Escape blur without clearing.

## 3. Browser validation

With the reader up (same path as `make web-e2e` / Playwright against the
built API):

1. Open a folder; confirm the header search placeholder names that folder.
2. In a folder with ≥20 articles, type a distinctive title word; within
   2 seconds after pausing, the list shows only matches from that folder
   (including articles that were not yet scrolled into view before
   searching) (SC-001).
3. Open an article, then search for a term that excludes it; the reading
   pane keeps that article.
4. Press Escape in the search field; focus leaves, query remains, list
   stays filtered.
5. Delete all characters in the field; the unfiltered folder list returns
   (no separate clear button required).
6. With focus outside inputs, press `/`; within 1 second the caret is in
   the search field and no leading `/` appears (SC-003).
7. Switch to another feed; the same query string filters that feed and
   the placeholder updates. Also smoke-check Unread or Starred with a
   query that only matches in-scope articles.

UI contract: [contracts/ui.md](./contracts/ui.md). Model notes:
[data-model.md](./data-model.md).

## Done when

- API cases above pass on ephemeral Postgres
- Vitest cases for keyboard and placeholder pass
- Playwright (or manual checklist above) confirms centered header search,
  scoped live filter, keep-open article, `/`, and Escape
