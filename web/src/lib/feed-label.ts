export type LabelSource = { title?: string | null; url: string }

export function feedLabel(source: LabelSource, library: LabelSource[]): string {
  if (source.title && source.title.trim()) return source.title.trim()
  let host = source.url
  let path = ''
  try {
    const url = new URL(source.url)
    host = url.host
    path = url.pathname.split('/').filter(Boolean)[0] || ''
  } catch {
    return source.url
  }
  const sharesHost = library.filter((item) => {
    try {
      return new URL(item.url).host === host
    } catch {
      return false
    }
  })
  if (sharesHost.length > 1 && path) return `${host}/${path}`
  return host
}
