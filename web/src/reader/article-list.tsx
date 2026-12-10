import { useEffect, useRef, type KeyboardEvent, type RefObject, type UIEvent } from 'react'
import { Tooltip } from '@mantine/core'
import { useInfiniteQuery, useQueryClient } from '@tanstack/react-query'
import { notifications } from '@mantine/notifications'
import { ArrowSquareOutIcon, CheckIcon, CircleIcon, LinkIcon, ShareNetworkIcon, StarIcon } from '@phosphor-icons/react'
import { ApiError, api, type Article, type Subscription } from '../api/client'
import { articleQueryKey, articleQueryParams } from '../lib/article-query'
import { calendarDate, displayTitle, excerpt, relativeTime, thumbnail } from '../lib/article-present'
import { feedLabel } from '../lib/feed-label'
import { activeMode, type Selection } from '../lib/selection'
import { MutationGate, mutateArticle, removeArticle } from './article-mutations'
import { FeedIcon } from './feed-icon'

export function ArticleList({
  selection,
  subscriptions,
  sourceName,
  searchQuery = '',
  onOpen,
  scrollerRef,
  gate,
  onMissing,
  onArticles,
}: {
  selection: Selection
  subscriptions: Subscription[]
  sourceName: string
  searchQuery?: string
  onOpen: (id: string) => void
  scrollerRef: RefObject<HTMLDivElement | null>
  gate: MutationGate
  onMissing?: () => void
  onArticles?: (articles: Article[]) => void
}) {
  const client = useQueryClient()
  const mode = activeMode(selection)
  const sentinel = useRef<HTMLDivElement>(null)
  const query = useInfiniteQuery({
    queryKey: articleQueryKey(selection, searchQuery),
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) => {
      try {
        return await api.listArticles(articleQueryParams(selection, pageParam, searchQuery))
      } catch (err) {
        if (err instanceof ApiError && err.status === 404 && (selection.feed || selection.folder)) onMissing?.()
        throw err
      }
    },
    getNextPageParam: (last) => last.nextCursor ?? undefined,
  })
  const items = query.data?.pages.flatMap((page) => page.items) ?? []

  useEffect(() => {
    onArticles?.(items)
  }, [query.data, onArticles])

  useEffect(() => {
    const root = scrollerRef.current
    const node = sentinel.current
    if (!root || !node) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (!entries.some((entry) => entry.isIntersecting)) return
        if (!query.hasNextPage || query.isFetchingNextPage || query.isFetchNextPageError) return
        void query.fetchNextPage()
      },
      { root, rootMargin: '240px' },
    )
    observer.observe(node)
    return () => observer.disconnect()
  }, [query.hasNextPage, query.isFetchingNextPage, query.isFetchNextPageError, query.fetchNextPage, scrollerRef, items.length])

  function remember(event: UIEvent<HTMLDivElement>) {
    if (scrollerRef.current) scrollerRef.current.scrollTop = event.currentTarget.scrollTop
  }

  function onKeyDown(event: KeyboardEvent) {
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
    event.preventDefault()
    const ids = items.map((item) => item.id)
    if (ids.length === 0) return
    const index = ids.indexOf(selection.article ?? '')
    const next = event.key === 'ArrowDown' ? Math.min(ids.length - 1, Math.max(index, 0) + (index === -1 ? 0 : 1)) : Math.max(0, index <= 0 ? 0 : index - 1)
    onOpen(ids[next] ?? ids[0])
  }

  async function change(article: Article, patch: { read?: boolean; starred?: boolean }) {
    try {
      const result = await mutateArticle({
        client,
        gate,
        id: article.id,
        patch,
        confirmed: { read: article.read, starred: article.starred },
      })
      if (patch.starred === true) notifications.show({ message: 'Starred' })
      if (patch.starred === false) notifications.show({ message: 'Star removed' })
      if ((mode === 'unread' && result.read) || (mode === 'starred' && !result.starred)) removeArticle(client, article.id)
    } catch {
      notifications.show({ color: 'red', message: 'Could not update the article' })
    }
  }

  return (
    <div className="list-block" ref={scrollerRef} onScroll={remember} tabIndex={0} onKeyDown={onKeyDown}>
      <header className="list-header">
        <h1 className="name-line" title={sourceName}>
          {sourceName}
        </h1>
      </header>
      {query.isLoading && <p>Loading articles…</p>}
      {query.isError && (
        <p>
          Could not load articles.{' '}
          <button type="button" onClick={() => void query.refetch()}>
            Try again
          </button>
        </p>
      )}
      {!query.isLoading && !query.isError && items.length === 0 && (
        <p>
          {searchQuery.trim()
            ? 'No articles match your search.'
            : selection.feed || selection.folder
              ? 'Articles appear after the next scheduled update.'
              : 'Add a feed to start reading.'}
        </p>
      )}
      {items.map((article) => (
        <ArticleRow
          key={article.id}
          article={article}
          selected={selection.article === article.id}
          source={sourceFor(article, subscriptions)}
          feedName={feedNameFor(article, subscriptions)}
          iconHash={article.iconHash}
          onOpen={() => onOpen(article.id)}
          onChange={(patch) => void change(article, patch)}
        />
      ))}
      <div ref={sentinel} className="list-sentinel" />
      {query.isFetchingNextPage && <p className="list-count">Loading…</p>}
    </div>
  )
}

function sourceFor(article: Article, subscriptions: Subscription[]): string {
  const match = subscriptions.find((subscription) => article.feedId === subscription.feedName || article.feedId.endsWith('/' + subscription.feedName))
  return match ? feedLabel(match, subscriptions) : 'Feed'
}

function feedNameFor(article: Article, subscriptions: Subscription[]): string {
  const match = subscriptions.find((subscription) => article.feedId === subscription.feedName || article.feedId.endsWith('/' + subscription.feedName))
  if (match) return match.feedName
  const slash = article.feedId.lastIndexOf('/')
  return slash >= 0 ? article.feedId.slice(slash + 1) : article.feedId
}

function ArticleRow({
  article,
  selected,
  source,
  feedName,
  iconHash,
  onOpen,
  onChange,
}: {
  article: Article
  selected: boolean
  source: string
  feedName: string
  iconHash?: string
  onOpen: () => void
  onChange: (patch: { read?: boolean; starred?: boolean }) => void
}) {
  const title = displayTitle(article.title)
  const blurb = excerpt(article.contentHtml)
  const image = thumbnail(article.contentHtml)
  const when = relativeTime(article.publishedAt)
  return (
    <article className={`article-row${selected ? ' selected' : ''}${article.read ? '' : ' unread'}`} data-testid="article-row">
      <button type="button" className="row-main" onClick={onOpen}>
        {image && <img className="thumb" alt="" src={image} />}
        <span className="row-meta">
          <FeedIcon feedName={feedName} iconHash={iconHash} />
          <span className="name-line">{source}</span>
          {when && (
            <Tooltip label={calendarDate(article.publishedAt)}>
              <time dateTime={article.publishedAt ?? undefined}>{when}</time>
            </Tooltip>
          )}
        </span>
        <span className="card-title" title={title}>
          {title}
        </span>
        {blurb && <span className="excerpt">{blurb}</span>}
      </button>
      <div className="row-actions">
        <button
          type="button"
          className="icon-button"
          aria-label={article.read ? 'Mark unread' : 'Mark read'}
          onClick={() => onChange({ read: !article.read })}
        >
          {article.read ? <CircleIcon weight="regular" aria-hidden /> : <CheckIcon weight="regular" aria-hidden />}
        </button>
        <button
          type="button"
          className="icon-button"
          aria-label={article.starred ? 'Unstar' : 'Star'}
          onClick={() => onChange({ starred: !article.starred })}
        >
          <StarIcon weight={article.starred ? 'fill' : 'regular'} aria-hidden />
        </button>
        {article.link && (
          <a className="icon-button" href={article.link} target="_blank" rel="noopener noreferrer" aria-label="Open original">
            <ArrowSquareOutIcon weight="regular" aria-hidden />
          </a>
        )}
        {article.link && (
          <button type="button" className="icon-button" aria-label="Copy link" onClick={() => void copyLink(article.link!)}>
            <LinkIcon weight="regular" aria-hidden />
          </button>
        )}
        {article.link && typeof navigator.share === 'function' && (
          <button type="button" className="icon-button" aria-label="Share" onClick={() => void navigator.share({ url: article.link! })}>
            <ShareNetworkIcon weight="regular" aria-hidden />
          </button>
        )}
      </div>
    </article>
  )
}

async function copyLink(link: string) {
  try {
    await navigator.clipboard.writeText(link)
    notifications.show({ message: 'Link copied' })
  } catch {
    notifications.show({ color: 'red', message: 'Could not copy the link' })
  }
}

