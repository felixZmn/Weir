import { useEffect } from 'react'
import { notifications } from '@mantine/notifications'
import { ArrowSquareOutIcon, CheckIcon, CircleIcon, LinkIcon, ShareNetworkIcon, StarIcon } from '@phosphor-icons/react'
import type { Article } from '../api/client'
import { isExternalBlankLink, sanitizeArticleHtml } from '../lib/article-html'
import { calendarDate, displayTitle, relativeTime } from '../lib/article-present'
import { FeedIcon } from './feed-icon'

export function ArticlePane({
  article,
  source,
  feedName,
  iconHash,
  onChange,
  onBack,
}: {
  article: Article | null
  source?: string
  feedName?: string
  iconHash?: string
  onChange: (article: Article, patch: { read?: boolean; starred?: boolean }) => void
  onBack?: () => void
}) {
  useEffect(() => {
    if (!article || article.read) return
    onChange(article, { read: true })
  }, [article?.id, article?.read])

  if (!article) return <div className="reader-block reader-empty"><p>Choose an article to start reading.</p></div>

  const title = displayTitle(article.title)
  const html = sanitizeArticleHtml(article.contentHtml)
  const hasText = excerptText(article.contentHtml)
  return (
    <div className="reader-block">
      {onBack && (
        <button type="button" className="header-button back" onClick={onBack}>
          Back
        </button>
      )}
      <h1 className="article-headline">{title}</h1>
      {(source || article.publishedAt) && (
        <p className="article-meta">
          {source && (
            <span>
              {feedName && <FeedIcon feedName={feedName} iconHash={iconHash} />} {source}
            </span>
          )}
          {article.publishedAt && (
            <time dateTime={article.publishedAt} title={calendarDate(article.publishedAt)}>
              {relativeTime(article.publishedAt)}
            </time>
          )}
        </p>
      )}
      <div className="reader-toolbar">
        <button type="button" onClick={() => onChange(article, { read: !article.read })}>
          {article.read ? <CircleIcon weight="regular" aria-hidden /> : <CheckIcon weight="regular" aria-hidden />}
          {article.read ? 'Mark unread' : 'Mark read'}
        </button>
        <button type="button" onClick={() => onChange(article, { starred: !article.starred })}>
          <StarIcon weight={article.starred ? 'fill' : 'regular'} aria-hidden />
          {article.starred ? 'Unstar' : 'Star'}
        </button>
        {article.link && (
          <a href={article.link} target="_blank" rel="noopener noreferrer">
            <ArrowSquareOutIcon weight="regular" aria-hidden />
            Open original
          </a>
        )}
        {article.link && (
          <button type="button" onClick={() => void copyLink(article.link!)}>
            <LinkIcon weight="regular" aria-hidden />
            Copy link
          </button>
        )}
        {article.link && typeof navigator.share === 'function' && (
          <button type="button" onClick={() => void navigator.share({ url: article.link! })}>
            <ShareNetworkIcon weight="regular" aria-hidden />
            Share
          </button>
        )}
      </div>
      {hasText ? (
        <div
          className="article-body"
          dangerouslySetInnerHTML={{ __html: html }}
          onClick={(event) => {
            const anchor = (event.target as HTMLElement).closest('a')
            if (isExternalBlankLink(anchor)) return
            event.preventDefault()
          }}
        />
      ) : (
        <p>
          There is no saved text for this article.
          {article.link && (
            <>
              {' '}
              <a href={article.link} target="_blank" rel="noopener noreferrer">
                {article.link}
              </a>
            </>
          )}
        </p>
      )}
    </div>
  )
}

function excerptText(html: string | null): boolean {
  if (!html) return false
  return html.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim().length > 0
}

async function copyLink(link: string) {
  try {
    await navigator.clipboard.writeText(link)
    notifications.show({ message: 'Link copied' })
  } catch {
    notifications.show({ color: 'red', message: 'Could not copy the link' })
  }
}
