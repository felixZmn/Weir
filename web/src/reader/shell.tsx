import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { Drawer } from '@mantine/core'
import { BooksIcon } from '@phosphor-icons/react'
import { useDisclosure } from '@mantine/hooks'
import { useQuery } from '@tanstack/react-query'
import { useQueryClient } from '@tanstack/react-query'
import { notifications } from '@mantine/notifications'
import { useSearchParams } from 'react-router'
import { ApiError, api, type Article } from '../api/client'
import { useBreakpoint } from '../lib/breakpoints'
import { feedLabel } from '../lib/feed-label'
import { readLastQuery, restoreSelection, writeLastQuery } from '../lib/presentation'
import { activeMode, emptySelection, parseSelection, selectionSearch, type Selection, type SmartView } from '../lib/selection'
import { AccountMenu } from './account-menu'
import { ArticleList } from './article-list'
import { ArticlePane } from './article-pane'
import { ArticleSearch } from './article-search'
import { MutationGate, mutateArticle, removeArticle } from './article-mutations'
import { LibraryNav, SmartViews } from './nav'
import { noteStaleIcons } from './icon-refresh'

export function Shell() {
  const [params, setParams] = useSearchParams()
  const selection = parseSelection(`?${params.toString()}`)
  const breakpoint = useBreakpoint()
  const [navOpen, nav] = useDisclosure(false)
  const [searchQuery, setSearchQuery] = useState('')
  const client = useQueryClient()
  const gate = useMemo(() => new MutationGate(), [])
  const scrollerRef = useRef<HTMLDivElement>(null)
  const savedScroll = useRef(0)
  const sourceKey = `${selection.view}|${selection.feed ?? ''}|${selection.folder ?? ''}`
  const folders = useQuery({ queryKey: ['folders'], queryFn: api.folders })
  const subscriptions = useQuery({ queryKey: ['subscriptions'], queryFn: api.subscriptions })
  const articleQuery = useQuery({
    queryKey: ['article', selection.article],
    queryFn: () => api.article(selection.article!),
    enabled: Boolean(selection.article),
  })

  const skipWrite = useRef(window.location.search === '' && readLastQuery() !== '')
  const seenIcons = useRef(new Set<string>())
  useEffect(() => {
    if (skipWrite.current) {
      const last = readLastQuery()
      skipWrite.current = false
      if (last) setParams(new URLSearchParams(last.startsWith('?') ? last.slice(1) : last), { replace: true })
      return
    }
    writeLastQuery(selectionSearch(selection))
  }, [selection, setParams])

  useEffect(() => {
    if (!folders.data || !subscriptions.data) return
    const restored = restoreSelection(
      localStorage,
      subscriptions.data.map((item) => item.id),
      folders.data.map((item) => item.id),
    )
    const current = parseSelection(window.location.search)
    if ((current.feed && !subscriptions.data.some((item) => item.id === current.feed)) || (current.folder && !folders.data.some((item) => item.id === current.folder))) {
      replace(restored.feed || restored.folder ? emptySelection() : restored)
    }
  }, [folders.data, subscriptions.data])

  useEffect(() => {
    savedScroll.current = 0
    if (scrollerRef.current) scrollerRef.current.scrollTop = 0
  }, [sourceKey])

  useLayoutEffect(() => {
    if (!selection.article && scrollerRef.current) scrollerRef.current.scrollTop = savedScroll.current
  }, [selection.article])

  useEffect(() => {
    if (articleQuery.error instanceof ApiError && articleQuery.error.status === 404 && (selection.feed || selection.folder)) {
      replace(emptySelection())
    }
  }, [articleQuery.error, selection.feed, selection.folder])

  function replace(next: Selection) {
    const search = selectionSearch(next)
    setParams(new URLSearchParams(search.startsWith('?') ? search.slice(1) : search))
  }

  function onSmartView(view: SmartView) {
    replace({ view, feed: null, folder: null, filter: 'all', article: null })
    nav.close()
  }

  function onSelectFeed(id: string) {
    replace({ view: 'all', feed: id, folder: null, filter: 'all', article: null })
    nav.close()
  }

  function onSelectFolder(id: string) {
    replace({ view: 'all', feed: null, folder: id, filter: 'all', article: null })
    nav.close()
  }

  function onOpen(id: string) {
    if (scrollerRef.current) savedScroll.current = scrollerRef.current.scrollTop
    replace({ ...selection, article: id })
  }

  async function onChange(article: Article, patch: { read?: boolean; starred?: boolean }) {
    const mode = activeMode(selection)
    try {
      const result = await mutateArticle({
        client,
        gate,
        id: article.id,
        patch,
        confirmed: { read: article.read, starred: article.starred },
      })
      if (patch.starred === true) notifications.show({ message: 'Starred' })
      if ((mode === 'unread' && result.read) || (mode === 'starred' && result.starred === false)) {
        removeArticle(client, article.id)
      }
    } catch {
      notifications.show({ color: 'red', message: 'Could not update the article' })
    }
  }

  const subs = subscriptions.data ?? []
  const selectedFeed = subs.find((item) => item.id === selection.feed)
  const selectedFolder = (folders.data ?? []).find((item) => item.id === selection.folder)
  const sourceName = selectedFeed
    ? feedLabel(selectedFeed, subs)
    : selectedFolder
      ? selectedFolder.name
      : selection.view === 'unread'
        ? 'Unread'
        : selection.view === 'starred'
          ? 'Starred'
          : 'All articles'
  const openArticle = articleQuery.data ?? null
  const articleFeed = subs.find(
    (subscription) =>
      openArticle != null &&
      (openArticle.feedId === subscription.feedName || openArticle.feedId.endsWith('/' + subscription.feedName)),
  )
  const onArticles = useCallback(
    (articles: Article[]) => {
      noteStaleIcons(client, subs, articles, seenIcons.current)
    },
    [client, subs],
  )
  useEffect(() => {
    if (!openArticle) return
    noteStaleIcons(client, subs, [openArticle], seenIcons.current)
  }, [client, subs, openArticle])

  const showList = breakpoint !== 'narrow' || !selection.article
  const showReader = breakpoint !== 'narrow' || Boolean(selection.article)

  return (
    <div className="shell" data-shell={breakpoint}>
      <header className="shell-header">
        {breakpoint !== 'wide' && (
          <button
            type="button"
            className="icon-button library-button"
            aria-label="Library"
            aria-expanded={navOpen}
            onClick={nav.toggle}
          >
            <BooksIcon weight="regular" aria-hidden />
          </button>
        )}
        <strong>Weir</strong>
        <span className="spacer" />
        <ArticleSearch scopeLabel={sourceName} onQueryChange={setSearchQuery} />
        <AccountMenu />
      </header>
      <div className="columns" data-layout={breakpoint}>
        {breakpoint === 'wide' && (
          <div data-col="nav" className="col">
            <LibraryNav
              selection={selection}
              folders={folders.data ?? []}
              subscriptions={subs}
              onSmartView={onSmartView}
              onSelectFeed={onSelectFeed}
              onSelectFolder={onSelectFolder}
              onFeedAddressChanged={(id) => replace({ ...selection, feed: id, folder: null, article: null })}
            />
          </div>
        )}
        {breakpoint === 'medium' && (
          <div data-col="nav" className="col">
            <SmartViews selection={selection} onSmartView={onSmartView} rail />
          </div>
        )}
        {showList && (
          <div data-col="list" className="col">
            <ArticleList
              selection={selection}
              subscriptions={subs}
              sourceName={sourceName}
              searchQuery={searchQuery}
              onOpen={onOpen}
              scrollerRef={scrollerRef}
              gate={gate}
              onMissing={() => replace(emptySelection())}
              onArticles={onArticles}
            />
          </div>
        )}
        {showReader && (
          <div data-col="reader" className="col reader">
            <ArticlePane
              article={openArticle}
              source={articleFeed ? feedLabel(articleFeed, subs) : undefined}
              feedName={articleFeed?.feedName}
              iconHash={openArticle?.iconHash}
              onChange={onChange}
              onBack={breakpoint === 'narrow' && selection.article ? () => replace({ ...selection, article: null }) : undefined}
            />
          </div>
        )}
      </div>
      <Drawer
        opened={navOpen}
        onClose={nav.close}
        position="left"
        radius={0}
        size="320px"
        padding={0}
        withCloseButton={false}
        classNames={{
          overlay: 'nav-drawer-overlay',
          inner: 'nav-drawer-inner',
          content: 'nav-drawer-content',
          body: 'nav-drawer-body',
        }}
      >
        <LibraryNav
          selection={selection}
          folders={folders.data ?? []}
          subscriptions={subs}
          onSmartView={onSmartView}
          onSelectFeed={onSelectFeed}
          onSelectFolder={onSelectFolder}
          onFeedAddressChanged={(id) => replace({ ...selection, feed: id, folder: null, article: null })}
        />
      </Drawer>
    </div>
  )
}
