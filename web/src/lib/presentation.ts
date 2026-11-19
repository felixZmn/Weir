import { emptySelection, parseSelection, type Selection } from './selection'

export const DENSITY_KEY = 'weir.reader.density'
export const EXPANDED_KEY = 'weir.reader.expandedFolders'
export const LAST_QUERY_KEY = 'weir.reader.lastQuery'

export type Density = 'card' | 'compact'

export function readDensity(storage: Storage = localStorage): Density {
  try {
    return storage.getItem(DENSITY_KEY) === 'compact' ? 'compact' : 'card'
  } catch {
    return 'card'
  }
}

export function writeDensity(density: Density, storage: Storage = localStorage) {
  try {
    storage.setItem(DENSITY_KEY, density)
  } catch {
    /* keep the in-memory choice */
  }
}

export function readExpanded(folderIds: string[], storage: Storage = localStorage): string[] {
  try {
    const raw = storage.getItem(EXPANDED_KEY)
    if (raw == null) return [...folderIds]
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return [...folderIds]
    const known = new Set(folderIds)
    return parsed.filter((id): id is string => typeof id === 'string' && known.has(id))
  } catch {
    return [...folderIds]
  }
}

export function writeExpanded(ids: string[], storage: Storage = localStorage) {
  try {
    storage.setItem(EXPANDED_KEY, JSON.stringify(ids))
  } catch {
    /* ignore unavailable storage */
  }
}

export function readLastQuery(storage: Storage = localStorage): string {
  try {
    return storage.getItem(LAST_QUERY_KEY) || ''
  } catch {
    return ''
  }
}

export function writeLastQuery(search: string, storage: Storage = localStorage) {
  try {
    storage.setItem(LAST_QUERY_KEY, search)
  } catch {
    /* ignore unavailable storage */
  }
}

export function restoreSelection(storage: Storage, feedIds: string[], folderIds: string[]): Selection {
  try {
    const selection = parseSelection(storage.getItem(LAST_QUERY_KEY) || '')
    if (selection.feed && !feedIds.includes(selection.feed)) return emptySelection()
    if (selection.folder && !folderIds.includes(selection.folder)) return emptySelection()
    return selection
  } catch {
    return emptySelection()
  }
}
