import { describe, expect, it } from 'vitest'
import { articleQueryKey, articleQueryParams } from './article-query'
import { parseSelection, shouldDropCursor } from './selection'

describe('article query', () => {
  it('sends neither flag for all', () => {
    expect(articleQueryParams(parseSelection('?view=all'))).toEqual({ limit: 30 })
  })

  it('sends only unread', () => {
    const query = articleQueryParams(parseSelection('?view=unread'))
    expect(query.unread).toBe(true)
    expect(query.starred).toBeUndefined()
  })

  it('sends only starred', () => {
    const query = articleQueryParams(parseSelection('?view=starred'))
    expect(query.starred).toBe(true)
    expect(query.unread).toBeUndefined()
  })

  it('never sends both flags', () => {
    const query = articleQueryParams(parseSelection('?feed=abc&filter=unread'))
    expect(query.subscriptionId).toBe('abc')
    expect(query.folderId).toBeUndefined()
    expect(query.unread && query.starred).toBeFalsy()
  })

  it('includes trimmed q and omits whitespace-only q', () => {
    const withQ = articleQueryParams(parseSelection('?view=all'), undefined, '  hello  ')
    expect(withQ.q).toBe('hello')
    const blank = articleQueryParams(parseSelection('?view=all'), undefined, '   ')
    expect(blank.q).toBeUndefined()
  })

  it('puts trimmed q in the query key', () => {
    const selection = parseSelection('?folder=f1')
    expect(articleQueryKey(selection, '  hi ')).toEqual(['articles', '', 'f1', 'all', 'hi'])
    expect(articleQueryKey(selection, '   ')).toEqual(['articles', '', 'f1', 'all', ''])
    expect(articleQueryKey(selection, 'hi')).not.toEqual(articleQueryKey(selection, 'bye'))
  })

  it('drops the cursor when the source or filter changes', () => {
    const first = parseSelection('?view=all')
    expect(shouldDropCursor(first, parseSelection('?view=unread'))).toBe(true)
    expect(shouldDropCursor(first, parseSelection('?view=all&article=9'))).toBe(false)
  })
})
