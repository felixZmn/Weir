import DOMPurify from 'dompurify'

let hooked = false

function installHook() {
  if (hooked) return
  hooked = true
  DOMPurify.addHook('afterSanitizeAttributes', (node) => {
    if (node.tagName !== 'A') return
    const href = node.getAttribute('href') || ''
    const target = (node.getAttribute('target') || '').toLowerCase()
    if (target === '_self' || target === '_parent' || target === '_top') {
      node.removeAttribute('target')
    }
    if (href.startsWith('http:') || href.startsWith('https:')) {
      node.setAttribute('target', '_blank')
      node.setAttribute('rel', 'noopener noreferrer')
    }
  })
}

export function sanitizeArticleHtml(html: string | null | undefined): string {
  installHook()
  return DOMPurify.sanitize(html || '', {
    USE_PROFILES: { html: true },
    FORBID_TAGS: ['script', 'iframe', 'object', 'embed', 'form', 'base', 'meta', 'link'],
  })
}

export function isExternalBlankLink(anchor: Element | null): boolean {
  if (!anchor || anchor.tagName !== 'A') return false
  const href = anchor.getAttribute('href') || ''
  return (href.startsWith('http:') || href.startsWith('https:')) && anchor.getAttribute('target') === '_blank'
}
