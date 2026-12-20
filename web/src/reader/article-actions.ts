import type { QueryClient } from '@tanstack/react-query'
import { notifications } from '@mantine/notifications'
import type { Article } from '../api/client'
import type { SmartView } from '../lib/selection'
import { MutationGate, mutateArticle, removeArticle } from './article-mutations'

export async function copyArticleLink(link: string) {
  try {
    await navigator.clipboard.writeText(link)
    notifications.show({ message: 'Link copied' })
  } catch {
    notifications.show({ color: 'red', message: 'Could not copy the link' })
  }
}

export function showArticlePatchNotice(patch: { read?: boolean; starred?: boolean }) {
  if (patch.starred === true) notifications.show({ message: 'Starred' })
  if (patch.starred === false) notifications.show({ message: 'Star removed' })
}

export async function applyArticlePatch(opts: {
  client: QueryClient
  gate: MutationGate
  article: Article
  patch: { read?: boolean; starred?: boolean }
  mode: SmartView
}) {
  try {
    const result = await mutateArticle({
      client: opts.client,
      gate: opts.gate,
      id: opts.article.id,
      patch: opts.patch,
      confirmed: { read: opts.article.read, starred: opts.article.starred },
    })
    showArticlePatchNotice(opts.patch)
    if ((opts.mode === 'unread' && result.read) || (opts.mode === 'starred' && !result.starred)) {
      removeArticle(opts.client, opts.article.id)
    }
  } catch {
    notifications.show({ color: 'red', message: 'Could not update the article' })
  }
}
