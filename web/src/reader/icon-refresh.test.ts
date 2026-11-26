import { describe, expect, it, vi } from 'vitest'
import { feedsMissingIcon, noteStaleIcons } from './icon-refresh'

const sub = { id: '1', url: 'https://example.com/a', normalizedUrl: 'https://example.com/a', feedName: 'feed-a', folderId: null }

describe('stale icon hashes', () => {
  it('names a subscription that lacks the article hash', () => {
    expect(feedsMissingIcon([sub], [{ feedId: 'test/feed-a', iconHash: 'abc' }])).toEqual(['feed-a'])
    expect(feedsMissingIcon([{ ...sub, iconHash: 'abc' }], [{ feedId: 'test/feed-a', iconHash: 'abc' }])).toEqual([])
  })

  it('invalidates subscriptions once per feed', () => {
    const invalidateQueries = vi.fn()
    const client = { invalidateQueries } as never
    const seen = new Set<string>()
    noteStaleIcons(client, [sub], [{ feedId: 'feed-a', iconHash: 'abc' }], seen)
    noteStaleIcons(client, [sub], [{ feedId: 'feed-a', iconHash: 'abc' }], seen)
    expect(invalidateQueries).toHaveBeenCalledTimes(1)
  })
})
