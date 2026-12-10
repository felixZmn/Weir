export type PublicConfig = { issuer: string; clientId: string; audience: string }

export class ApiError extends Error {
  status: number
  body: string
  constructor(status: number, body: string) {
    super(body || `HTTP ${status}`)
    this.status = status
    this.body = body
  }
}

export type Folder = { id: string; name: string; createdAt?: string; updatedAt?: string }
export type Subscription = {
  id: string
  url: string
  normalizedUrl: string
  feedName: string
  folderId: string | null
  title?: string
  website?: string
  iconHash?: string
}
export type Article = {
  id: string
  feedId: string
  title: string | null
  link: string | null
  publishedAt: string | null
  contentHtml: string | null
  read: boolean
  starred: boolean
  iconHash?: string
}
export type ArticlePage = { items: Article[]; nextCursor: string | null }
export type Me = {
  user: { id: string; sub: string; email: string | null }
  subscriptionCount: number
  folderCount: number
}
export type OpmlFeed = { url: string; title?: string; website?: string; folder?: string }
export type OpmlPlan = { folders: string[]; feeds: OpmlFeed[] }
export type OpmlPreview = {
  feedsToAdd: number
  feedsAlreadyFollowed: number
  foldersToCreate: number
  outlinesSkipped: number
  plan: OpmlPlan
}
export type ArticleQuery = {
  unread?: boolean
  starred?: boolean
  subscriptionId?: string
  folderId?: string
  q?: string
  limit: number
  cursor?: string
}

let tokenGetter: () => string | null = () => null

export function setAccessTokenGetter(fn: () => string | null) {
  tokenGetter = fn
}

async function send(path: string, init: RequestInit = {}, auth = true): Promise<Response> {
  const headers = new Headers(init.headers)
  if (auth) {
    const token = tokenGetter()
    if (token) headers.set('Authorization', `Bearer ${token}`)
  }
  if (init.body && !headers.has('Content-Type')) headers.set('Content-Type', 'application/json')
  return fetch(path, { ...init, headers })
}

async function read<T>(res: Response): Promise<T> {
  const body = await res.text()
  if (!res.ok) throw new ApiError(res.status, body)
  if (!body) return undefined as T
  return JSON.parse(body) as T
}

export function apiErrorMessage(err: unknown): string {
  if (err instanceof ApiError) {
    try {
      const parsed = JSON.parse(err.body) as { error?: string }
      if (parsed.error) return parsed.error
    } catch {
      /* use the raw body */
    }
    return err.body || err.message
  }
  return 'Something went wrong'
}

function articleSearch(q: ArticleQuery): string {
  const p = new URLSearchParams()
  p.set('limit', String(q.limit))
  if (q.unread) p.set('unread', 'true')
  if (q.starred) p.set('starred', 'true')
  if (q.subscriptionId) p.set('subscriptionId', q.subscriptionId)
  if (q.folderId) p.set('folderId', q.folderId)
  const text = q.q?.trim()
  if (text) p.set('q', text)
  if (q.cursor) p.set('cursor', q.cursor)
  return p.toString()
}

export const api = {
  config: () => send('/v1/config', {}, false).then((r) => read<PublicConfig>(r)),
  me: () => send('/v1/me').then((r) => read<Me>(r)),
  folders: () => send('/v1/folders').then((r) => read<{ items: Folder[] }>(r)).then((r) => r.items),
  createFolder: (name: string) =>
    send('/v1/folders', { method: 'POST', body: JSON.stringify({ name }) }).then((r) => read<Folder>(r)),
  renameFolder: (id: string, name: string) =>
    send(`/v1/folders/${id}`, { method: 'PATCH', body: JSON.stringify({ name }) }).then((r) => read<Folder>(r)),
  deleteFolder: (id: string) => send(`/v1/folders/${id}`, { method: 'DELETE' }).then((r) => read<void>(r)),
  subscriptions: () =>
    send('/v1/subscriptions').then((r) => read<{ items: Subscription[] }>(r)).then((r) => r.items),
  createSubscription: async (body: { url: string; folderId?: string }) => {
    const res = await send('/v1/subscriptions', { method: 'POST', body: JSON.stringify(body) })
    const subscription = await read<Subscription>(res)
    return { status: res.status, subscription }
  },
  moveSubscription: (id: string, folderId: string | null) =>
    send(`/v1/subscriptions/${id}`, { method: 'PATCH', body: JSON.stringify({ folderId }) }).then((r) =>
      read<Subscription>(r),
    ),
  patchSubscription: (
    id: string,
    body: { title: string; url: string; website: string; folderId: string | null },
  ) =>
    send(`/v1/subscriptions/${id}`, { method: 'PATCH', body: JSON.stringify(body) }).then((r) =>
      read<Subscription>(r),
    ),
  exportOpml: async () => {
    const res = await send('/v1/opml')
    if (!res.ok) throw new ApiError(res.status, await res.text())
    return res.blob()
  },
  previewOpml: async (file: Blob) => {
    if (file.size > 1_048_576) {
      throw new ApiError(400, JSON.stringify({ error: 'file is larger than 1 MB' }))
    }
    const res = await send('/v1/opml/preview', {
      method: 'POST',
      body: file,
      headers: { 'Content-Type': 'application/xml' },
    })
    return read<OpmlPreview>(res)
  },
  importOpml: (plan: OpmlPlan) =>
    send('/v1/opml/import', { method: 'POST', body: JSON.stringify(plan) }).then((r) =>
      read<{ feedsAdded: number; foldersCreated: number }>(r),
    ),
  deleteSubscription: (id: string) =>
    send(`/v1/subscriptions/${id}`, { method: 'DELETE' }).then((r) => read<void>(r)),
  listArticles: (q: ArticleQuery) =>
    send(`/v1/articles?${articleSearch(q)}`).then((r) => read<ArticlePage>(r)),
  article: (id: string) => send(`/v1/articles/${id}`).then((r) => read<Article>(r)),
  feedIcon: async (feedName: string) => {
    const res = await send(`/v1/feeds/${encodeURIComponent(feedName)}/icon`)
    if (!res.ok) throw new ApiError(res.status, await res.text())
    return res.blob()
  },
  patchState: (id: string, body: { read?: boolean; starred?: boolean }) =>
    send(`/v1/articles/${id}/state`, { method: 'PATCH', body: JSON.stringify(body) }).then((r) =>
      read<{ itemId: string; read: boolean; starred: boolean }>(r),
    ),
}
