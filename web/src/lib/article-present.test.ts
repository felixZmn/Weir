import { describe, expect, it } from 'vitest'
import { displayTitle, excerpt, thumbnail } from './article-present'

describe('article presentation', () => {
  it('caps plain-text excerpts at 160 characters and omits empty bodies', () => {
    expect(excerpt('<p>Hello <b>there</b></p>')).toBe('Hello there')
    expect(excerpt('<p>   </p>')).toBeNull()
    expect(excerpt(null)).toBeNull()
    const long = `<p>${'a'.repeat(180)}</p>`
    expect(excerpt(long)).toHaveLength(160)
  })

  it('decodes HTML entities in excerpts', () => {
    expect(excerpt("<p>Iran&#39;s claim &amp; more</p>")).toBe("Iran's claim & more")
    expect(excerpt('<p>Iran&#x27;s claim</p>')).toBe("Iran's claim")
  })

  it('uses the first http or https image', () => {
    expect(thumbnail('<img src="https://cdn.example/a.jpg"><img src="https://cdn.example/b.jpg">')).toBe(
      'https://cdn.example/a.jpg',
    )
    expect(thumbnail('<img src="/local.jpg">')).toBeNull()
    expect(thumbnail('<p>no image</p>')).toBeNull()
  })

  it('names a missing title Untitled', () => {
    expect(displayTitle(null)).toBe('Untitled')
    expect(displayTitle('  ')).toBe('Untitled')
    expect(displayTitle('Hello')).toBe('Hello')
  })
})
