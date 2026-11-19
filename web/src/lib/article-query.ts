import type { ArticleQuery } from '../api/client'
import { activeMode, parseSelection, type Selection } from './selection'

export const READER_PAGE_SIZE = 30

export function articleQueryParams(selection: Selection, cursor?: string): ArticleQuery {
  const query: ArticleQuery = { limit: READER_PAGE_SIZE }
  const mode = activeMode(selection)
  if (mode === 'unread') query.unread = true
  else if (mode === 'starred') query.starred = true
  if (selection.feed) query.subscriptionId = selection.feed
  else if (selection.folder) query.folderId = selection.folder
  if (cursor) query.cursor = cursor
  return query
}

export function articleQueryKey(selection: Selection): readonly string[] {
  const mode = activeMode(selection)
  return ['articles', selection.feed ?? '', selection.folder ?? '', mode]
}

export function fallbackSelection(search: string): Selection {
  const selection = parseSelection(search)
  if (selection.feed || selection.folder) {
    return { view: 'all', feed: null, folder: null, filter: 'all', article: null }
  }
  return selection
}
