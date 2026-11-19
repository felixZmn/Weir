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
}
export type ArticlePage = { items: Article[]; nextCursor: string | null }
export type Me = {
  user: { id: string; sub: string; email: string | null }
  subscriptionCount: number
  folderCount: number
}
export type ArticleQuery = {
  unread?: boolean
  starred?: boolean
  subscriptionId?: string
  folderId?: string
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
  deleteSubscription: (id: string) =>
    send(`/v1/subscriptions/${id}`, { method: 'DELETE' }).then((r) => read<void>(r)),
  listArticles: (q: ArticleQuery) =>
    send(`/v1/articles?${articleSearch(q)}`).then((r) => read<ArticlePage>(r)),
  article: (id: string) => send(`/v1/articles/${id}`).then((r) => read<Article>(r)),
  patchState: (id: string, body: { read?: boolean; starred?: boolean }) =>
    send(`/v1/articles/${id}/state`, { method: 'PATCH', body: JSON.stringify(body) }).then((r) =>
      read<{ itemId: string; read: boolean; starred: boolean }>(r),
    ),
}
