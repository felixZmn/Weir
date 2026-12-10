import type { ArticleQuery } from '../api/client'
import { activeMode, parseSelection, type Selection } from './selection'

export const READER_PAGE_SIZE = 30

export function effectiveSearchQuery(raw: string | undefined | null): string {
  return (raw ?? '').trim()
}

export function articleQueryParams(selection: Selection, cursor?: string, searchQuery?: string): ArticleQuery {
  const query: ArticleQuery = { limit: READER_PAGE_SIZE }
  const mode = activeMode(selection)
  if (mode === 'unread') query.unread = true
  else if (mode === 'starred') query.starred = true
  if (selection.feed) query.subscriptionId = selection.feed
  else if (selection.folder) query.folderId = selection.folder
  const q = effectiveSearchQuery(searchQuery)
  if (q) query.q = q
  if (cursor) query.cursor = cursor
  return query
}

export function articleQueryKey(selection: Selection, searchQuery?: string): readonly string[] {
  const mode = activeMode(selection)
  return ['articles', selection.feed ?? '', selection.folder ?? '', mode, effectiveSearchQuery(searchQuery)]
}

export function fallbackSelection(search: string): Selection {
  const selection = parseSelection(search)
  if (selection.feed || selection.folder) {
    return { view: 'all', feed: null, folder: null, filter: 'all', article: null }
  }
  return selection
}
