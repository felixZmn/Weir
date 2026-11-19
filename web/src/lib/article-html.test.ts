import { describe, expect, it } from 'vitest'
import { sanitizeArticleHtml } from './article-html'

describe('article html', () => {
  it('opens http links in a new tab', () => {
    const html = sanitizeArticleHtml('<a href="https://example.com/story">Read</a>')
    expect(html).toContain('target="_blank"')
    expect(html).toContain('rel="noopener noreferrer"')
  })

  it('removes forbidden tags', () => {
    const html = sanitizeArticleHtml(
      '<p>ok</p><script>alert(1)</script><iframe src="https://example.com"></iframe><object></object><embed><form></form><base href="https://example.com"><meta charset="utf-8"><link rel="stylesheet" href="https://example.com/a.css">',
    )
    for (const tag of ['script', 'iframe', 'object', 'embed', 'form', 'base', 'meta', 'link']) {
      expect(html.toLowerCase()).not.toContain(`<${tag}`)
    }
    expect(html).toContain('ok')
  })

  it('drops javascript urls and bad targets', () => {
    const html = sanitizeArticleHtml(
      '<a href="javascript:alert(1)" target="_self">bad</a><a href="https://example.com" target="_parent">ok</a><a href="https://example.com/b" target="_top">also</a>',
    )
    expect(html.toLowerCase()).not.toContain('javascript:')
    expect(html).not.toContain('_self')
    expect(html).not.toContain('_parent')
    expect(html).not.toContain('_top')
    expect(html).toContain('target="_blank"')
  })
})
