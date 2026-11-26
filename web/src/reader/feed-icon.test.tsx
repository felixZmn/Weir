import { render, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FeedIcon } from './feed-icon'

vi.mock('../api/client', () => ({
  api: {
    feedIcon: vi.fn(async (name: string) => {
      if (name === 'missing') throw new Error('404')
      return new Blob([Uint8Array.from([1, 2, 3])], { type: 'image/png' })
    }),
  },
}))

describe('feed icon', () => {
  it('uses the generic mark without a hash', () => {
    const { container } = render(<FeedIcon feedName="feed-a" />)
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('svg')).toBeTruthy()
  })

  it('loads the picture through the API', async () => {
    URL.createObjectURL = vi.fn(() => 'blob:icon')
    const { container } = render(<FeedIcon feedName="feed-a" iconHash="abc" />)
    await waitFor(() => expect(container.querySelector('img.feed-icon')).toBeTruthy())
    const img = container.querySelector('img.feed-icon')
    expect(img?.getAttribute('alt')).toBe('')
    expect(img?.getAttribute('aria-hidden')).toBe('true')
    expect(img?.getAttribute('src')).toBe('blob:icon')
  })

  it('keeps the generic mark when the fetch fails', async () => {
    const { container } = render(<FeedIcon feedName="missing" iconHash="nope" />)
    await waitFor(() => expect(container.querySelector('img')).toBeNull())
    expect(container.querySelector('svg')).toBeTruthy()
  })
})
