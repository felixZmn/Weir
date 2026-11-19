export type SmartView = 'all' | 'unread' | 'starred'
export type SourceFilter = 'all' | 'unread' | 'starred'

export type Selection = {
  view: SmartView
  feed: string | null
  folder: string | null
  filter: SourceFilter
  article: string | null
}

const modes = new Set<string>(['all', 'unread', 'starred'])

export function emptySelection(): Selection {
  return { view: 'all', feed: null, folder: null, filter: 'all', article: null }
}

export function parseSelection(search: string): Selection {
  const raw = search.startsWith('?') ? search.slice(1) : search
  const params = new URLSearchParams(raw)
  const feed = params.get('feed')
  const folder = params.get('folder')
  const article = params.get('article')
  const view = modes.has(params.get('view') || '') ? (params.get('view') as SmartView) : 'all'
  const filter = modes.has(params.get('filter') || '') ? (params.get('filter') as SourceFilter) : 'all'
  if (feed) return { view: 'all', feed, folder: null, filter, article }
  if (folder) return { view: 'all', feed: null, folder, filter, article }
  return { view, feed: null, folder: null, filter: 'all', article }
}

export function selectionSearch(selection: Selection): string {
  const params = new URLSearchParams()
  if (selection.feed) {
    params.set('feed', selection.feed)
    if (selection.filter !== 'all') params.set('filter', selection.filter)
  } else if (selection.folder) {
    params.set('folder', selection.folder)
    if (selection.filter !== 'all') params.set('filter', selection.filter)
  } else if (selection.view !== 'all') {
    params.set('view', selection.view)
  }
  if (selection.article) params.set('article', selection.article)
  const query = params.toString()
  return query ? `?${query}` : ''
}

export function shouldDropCursor(prev: Selection, next: Selection): boolean {
  return prev.view !== next.view || prev.feed !== next.feed || prev.folder !== next.folder || prev.filter !== next.filter
}

export function activeMode(selection: Selection): SmartView {
  if (selection.feed || selection.folder) return selection.filter
  return selection.view
}
