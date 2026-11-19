import { QueryClient } from '@tanstack/react-query'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type Article } from '../api/client'
import { mutateArticle, MutationGate, type ArticleFlags } from './article-mutations'

vi.mock('../api/client', () => ({
  api: { patchState: vi.fn() },
}))

const article: Article = {
  id: '9',
  feedId: 'feed',
  title: 'Hello',
  link: null,
  publishedAt: null,
  contentHtml: '<p>Hello</p>',
  read: false,
  starred: false,
}

function clientWith(flags: ArticleFlags = { read: false, starred: false }) {
  const client = new QueryClient()
  client.setQueryData(['articles', '', '', 'all'], {
    pages: [{ items: [{ ...article, ...flags }], nextCursor: null }],
    pageParams: [undefined],
  })
  return client
}

function flags(client: QueryClient): ArticleFlags {
  const data = client.getQueryData<{ pages: { items: Article[] }[] }>(['articles', '', '', 'all'])
  const item = data?.pages[0].items[0]
  return { read: Boolean(item?.read), starred: Boolean(item?.starred) }
}

describe('article mutations', () => {
  beforeEach(() => {
    vi.mocked(api.patchState).mockReset()
  })

  it('shows an optimistic update and restores the last confirmed flags', async () => {
    const client = clientWith()
    let rejectPatch: (err: Error) => void = () => {}
    vi.mocked(api.patchState).mockImplementation(
      () =>
        new Promise((_resolve, reject) => {
          rejectPatch = reject
        }),
    )
    const pending = mutateArticle({
      client,
      gate: new MutationGate(),
      id: '9',
      patch: { starred: true },
      confirmed: { read: false, starred: false },
    })
    expect(flags(client).starred).toBe(true)
    rejectPatch(new Error('nope'))
    await expect(pending).rejects.toThrow('nope')
    expect(flags(client)).toEqual({ read: false, starred: false })
  })

  it('ignores an older response when two mutations overlap', async () => {
    const client = clientWith()
    const gate = new MutationGate()
    let resolveFirst: (value: { itemId: string; read: boolean; starred: boolean }) => void = () => {}
    let resolveSecond: (value: { itemId: string; read: boolean; starred: boolean }) => void = () => {}
    vi.mocked(api.patchState)
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFirst = resolve
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveSecond = resolve
          }),
      )
    const first = mutateArticle({
      client,
      gate,
      id: '9',
      patch: { read: true },
      confirmed: { read: false, starred: false },
    })
    const second = mutateArticle({
      client,
      gate,
      id: '9',
      patch: { starred: true },
      confirmed: { read: true, starred: false },
    })
    resolveSecond({ itemId: '9', read: true, starred: true })
    await second
    resolveFirst({ itemId: '9', read: false, starred: false })
    await first
    expect(flags(client)).toEqual({ read: true, starred: true })
  })
})
