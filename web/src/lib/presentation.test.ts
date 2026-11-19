import { describe, expect, it } from 'vitest'
import { emptySelection } from './selection'
import {
  readDensity,
  readExpanded,
  readLastQuery,
  restoreSelection,
  writeDensity,
  writeExpanded,
  writeLastQuery,
} from './presentation'

function memory(): Storage {
  const data = new Map<string, string>()
  return {
    get length() {
      return data.size
    },
    clear: () => data.clear(),
    getItem: (key) => data.get(key) ?? null,
    key: (index) => [...data.keys()][index] ?? null,
    removeItem: (key) => data.delete(key),
    setItem: (key, value) => data.set(key, value),
  }
}

describe('presentation', () => {
  it('defaults density to card and rejects invalid values', () => {
    const storage = memory()
    expect(readDensity(storage)).toBe('card')
    writeDensity('compact', storage)
    expect(readDensity(storage)).toBe('compact')
    storage.setItem('weir.reader.density', 'dense')
    expect(readDensity(storage)).toBe('card')
  })

  it('defaults expanded folders to all and drops unknown ids', () => {
    const storage = memory()
    expect(readExpanded(['a', 'b'], storage)).toEqual(['a', 'b'])
    writeExpanded(['a', 'missing'], storage)
    expect(readExpanded(['a', 'b'], storage)).toEqual(['a'])
    storage.setItem('weir.reader.expandedFolders', '{')
    expect(readExpanded(['a'], storage)).toEqual(['a'])
    storage.setItem('weir.reader.expandedFolders', '{"no":true}')
    expect(readExpanded(['a'], storage)).toEqual(['a'])
  })

  it('round-trips the last query and drops a missing source', () => {
    const storage = memory()
    writeLastQuery('?view=starred', storage)
    expect(readLastQuery(storage)).toBe('?view=starred')
    expect(restoreSelection(storage, [], []).view).toBe('starred')
    writeLastQuery('?feed=gone', storage)
    expect(restoreSelection(storage, ['kept'], [])).toEqual(emptySelection())
    writeLastQuery('?folder=gone', storage)
    expect(restoreSelection(storage, [], ['kept']).view).toBe('all')
  })

  it('falls back when storage throws', () => {
    const storage = {
      getItem: () => {
        throw new Error('blocked')
      },
      setItem: () => {
        throw new Error('blocked')
      },
      removeItem: () => {},
      clear: () => {},
      key: () => null,
      length: 0,
    } as Storage
    expect(readDensity(storage)).toBe('card')
    expect(restoreSelection(storage, [], []).view).toBe('all')
  })
})
