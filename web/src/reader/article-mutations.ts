import { QueryClient } from '@tanstack/react-query'
import { api, type Article, type ArticlePage } from '../api/client'

export type ArticleFlags = { read: boolean; starred: boolean }

type InfiniteArticles = { pages: ArticlePage[]; pageParams: unknown[] }

export class MutationGate {
  private generation = new Map<string, number>()

  begin(id: string): number {
    const next = (this.generation.get(id) ?? 0) + 1
    this.generation.set(id, next)
    return next
  }

  isCurrent(id: string, generation: number): boolean {
    return this.generation.get(id) === generation
  }
}

function mapArticles(data: InfiniteArticles, id: string, update: (article: Article) => Article): InfiniteArticles {
  return {
    ...data,
    pages: data.pages.map((page) => ({
      ...page,
      items: page.items.map((article) => (article.id === id ? update(article) : article)),
    })),
  }
}

export function updateArticleFlags(client: QueryClient, id: string, flags: Partial<ArticleFlags>) {
  client.setQueriesData<InfiniteArticles>({ queryKey: ['articles'] }, (old) => {
    if (!old) return old
    return mapArticles(old, id, (article) => ({ ...article, ...flags }))
  })
  client.setQueryData<Article>(['article', id], (old) => (old ? { ...old, ...flags } : old))
}

export function removeArticle(client: QueryClient, id: string) {
  client.setQueriesData<InfiniteArticles>({ queryKey: ['articles'] }, (old) => {
    if (!old) return old
    return {
      ...old,
      pages: old.pages.map((page) => ({
        ...page,
        items: page.items.filter((article) => article.id !== id),
      })),
    }
  })
}

export async function mutateArticle(opts: {
  client: QueryClient
  gate: MutationGate
  id: string
  patch: Partial<ArticleFlags>
  confirmed: ArticleFlags
}): Promise<ArticleFlags> {
  const generation = opts.gate.begin(opts.id)
  updateArticleFlags(opts.client, opts.id, opts.patch)
  try {
    const result = await api.patchState(opts.id, opts.patch)
    if (opts.gate.isCurrent(opts.id, generation)) {
      updateArticleFlags(opts.client, opts.id, { read: result.read, starred: result.starred })
    }
    return { read: result.read, starred: result.starred }
  } catch (err) {
    if (opts.gate.isCurrent(opts.id, generation)) {
      updateArticleFlags(opts.client, opts.id, opts.confirmed)
    }
    throw err
  }
}
