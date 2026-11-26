import type { QueryClient } from '@tanstack/react-query'
import type { Subscription } from '../api/client'

export function feedsMissingIcon(
  subscriptions: Subscription[],
  articles: { feedId: string; iconHash?: string }[],
): string[] {
  const names: string[] = []
  for (const article of articles) {
    if (!article.iconHash) continue
    const sub = subscriptions.find(
      (item) => article.feedId === item.feedName || article.feedId.endsWith('/' + item.feedName),
    )
    if (sub && !sub.iconHash && !names.includes(sub.feedName)) names.push(sub.feedName)
  }
  return names
}

export function noteStaleIcons(
  client: QueryClient,
  subscriptions: Subscription[],
  articles: { feedId: string; iconHash?: string }[],
  seen: Set<string>,
) {
  const missing = feedsMissingIcon(subscriptions, articles).filter((name) => !seen.has(name))
  if (missing.length === 0) return
  for (const name of missing) seen.add(name)
  void client.invalidateQueries({ queryKey: ['subscriptions'] })
}
