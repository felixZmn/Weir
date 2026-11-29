import { MantineProvider } from '@mantine/core'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Article, Subscription } from '../api/client'
import { emptySelection } from '../lib/selection'
import { ArticleList } from './article-list'
import { ArticlePane } from './article-pane'
import { MutationGate } from './article-mutations'
import { LibraryNav } from './nav'

const feedIcon = vi.fn(async (_feedName: string) => new Blob([Uint8Array.from([1, 2, 3])], { type: 'image/png' }))

vi.mock('../api/client', () => ({
  api: {
    feedIcon: (feedName: string) => feedIcon(feedName),
    listArticles: vi.fn(async () => ({
      items: [
        {
          id: '9',
          feedId: 'test/feed-a',
          title: 'Hello',
          link: null,
          publishedAt: null,
          contentHtml: '<p>Hello</p>',
          read: true,
          starred: false,
          iconHash: 'abc',
        } satisfies Article,
      ],
      nextCursor: null,
    })),
  },
  apiErrorMessage: () => 'error',
}))

const subscription: Subscription = {
  id: 'sub-1',
  url: 'https://news.example/rss',
  normalizedUrl: 'https://news.example/rss',
  feedName: 'feed-a',
  folderId: 'folder-1',
  title: 'News',
  iconHash: 'abc',
}

function wrap(node: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <MantineProvider>
      <QueryClientProvider client={client}>{node}</QueryClientProvider>
    </MantineProvider>,
  )
}

describe('icon surfaces', () => {
  beforeEach(() => {
    URL.createObjectURL = vi.fn(() => 'blob:icon')
    window.matchMedia = vi.fn().mockReturnValue({
      matches: false,
      media: '',
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
      dispatchEvent: () => false,
    })
    class Observer {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
    vi.stubGlobal('IntersectionObserver', Observer)
    feedIcon.mockClear()
  })

  it('shows the picture on the library row and keeps smart views and folders generic', async () => {
    const { container } = wrap(
      <LibraryNav
        selection={emptySelection()}
        folders={[{ id: 'folder-1', name: 'Reading' }]}
        subscriptions={[subscription]}
        onSmartView={() => {}}
        onSelectFeed={() => {}}
        onSelectFolder={() => {}}
        onFeedAddressChanged={() => {}}
      />,
    )
    await waitFor(() => expect(container.querySelector('img.feed-icon')).toBeTruthy())
    const img = container.querySelector('img.feed-icon')
    expect(img?.getAttribute('alt')).toBe('')
    expect(img?.getAttribute('aria-hidden')).toBe('true')
    expect(container.textContent).toContain('News')
    expect(container.querySelectorAll('img.feed-icon')).toHaveLength(1)
    expect(feedIcon).toHaveBeenCalledWith('feed-a')
  })

  it('shows the picture on the article card and the open article', async () => {
    const list = wrap(
      <ArticleList
        selection={emptySelection()}
        subscriptions={[subscription]}
        sourceName="All articles"
        onOpen={() => {}}
        scrollerRef={{ current: document.createElement('div') }}
        gate={new MutationGate()}
      />,
    )
    await waitFor(() => expect(list.container.querySelector('img.feed-icon')).toBeTruthy())
    expect(list.container.textContent).toContain('News')

    const pane = wrap(
      <ArticlePane
        article={{
          id: '9',
          feedId: 'test/feed-a',
          title: 'Hello',
          link: null,
          publishedAt: null,
          contentHtml: '<p>Hello</p>',
          read: true,
          starred: false,
          iconHash: 'abc',
        }}
        source="News"
        feedName="feed-a"
        iconHash="abc"
        onChange={() => {}}
      />,
    )
    await waitFor(() => expect(pane.container.querySelector('img.feed-icon')).toBeTruthy())
    expect(pane.container.querySelector('img.feed-icon')?.getAttribute('alt')).toBe('')
    expect(pane.container.textContent).toContain('News')
  })
})
