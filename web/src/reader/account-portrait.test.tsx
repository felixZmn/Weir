import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { fireEvent, render } from '@testing-library/react'
import { afterEach, beforeAll, describe, expect, it } from 'vitest'
import { AccountPortrait, portraitSrc, type PortraitProfile } from './account-portrait'

const css = readFileSync(resolve(process.cwd(), 'src/reader/shell.css'), 'utf8')

beforeAll(() => {
  const style = document.createElement('style')
  style.textContent = css
  document.head.append(style)
})

describe('portraitSrc', () => {
  it('rejects a missing, empty, or non-string picture', () => {
    expect(portraitSrc(undefined)).toBeUndefined()
    expect(portraitSrc(null)).toBeUndefined()
    expect(portraitSrc({})).toBeUndefined()
    expect(portraitSrc({ picture: 1 })).toBeUndefined()
    expect(portraitSrc({ picture: { href: 'https://idp.example/a.png' } })).toBeUndefined()
    expect(portraitSrc({ picture: '' })).toBeUndefined()
    expect(portraitSrc({ picture: '   ' })).toBeUndefined()
  })

  it('accepts absolute http and https locations', () => {
    expect(portraitSrc({ picture: 'https://idp.example/a.png' })).toBe('https://idp.example/a.png')
    expect(portraitSrc({ picture: '  http://idp.example/a.png  ' })).toBe('http://idp.example/a.png')
    expect(portraitSrc({ iss: 'https://idp.example/realms/weir', picture: 'https://cdn.example/a.png' })).toBe(
      'https://cdn.example/a.png',
    )
  })

  it('resolves relative locations against the issuer directory or the page origin', () => {
    const issuer = 'https://idp.example/realms/weir'
    expect(portraitSrc({ iss: issuer, picture: '/avatars/a.png' })).toBe('https://idp.example/avatars/a.png')
    expect(portraitSrc({ iss: issuer, picture: 'avatars/a.png' })).toBe('https://idp.example/realms/weir/avatars/a.png')
    expect(portraitSrc({ iss: `${issuer}/`, picture: 'avatars/a.png' })).toBe('https://idp.example/realms/weir/avatars/a.png')
    expect(portraitSrc({ picture: 'avatars/a.png' })).toBe(`${window.location.origin}/avatars/a.png`)
    expect(portraitSrc({ iss: '   ', picture: 'avatars/a.png' })).toBe(`${window.location.origin}/avatars/a.png`)
  })

  it('returns a trimmed data image and rejects every other scheme', () => {
    expect(portraitSrc({ picture: '  data:image/png;base64,AAAA  ' })).toBe('data:image/png;base64,AAAA')
    expect(portraitSrc({ picture: 'data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg"/>' })).toBe(
      'data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg"/>',
    )
    for (const picture of ['javascript:alert(1)', 'data:text/html,hi', 'blob:https://idp.example/uuid', 'file:///tmp/a.png', 'https://', 'http://[']) {
      expect(portraitSrc({ picture })).toBeUndefined()
    }
    expect(portraitSrc({ iss: '::not-a-url', picture: 'a.png' })).toBeUndefined()
    expect(portraitSrc({ iss: 'javascript:alert(1)', picture: 'a.png' })).toBeUndefined()
  })
})

describe('AccountPortrait', () => {
  afterEach(() => {
    restoreImage()
  })

  it('shows the portrait after it loads and hides it until then', () => {
    const { container } = render(<AccountPortrait profile={{ sub: 'a', picture: 'https://idp.example/a.png' }} />)
    const portrait = container.querySelector('.account-portrait')
    const image = container.querySelector('img.account-portrait-image')
    expect(portrait?.getAttribute('data-portrait-state')).toBe('loading')
    expect(image?.getAttribute('src')).toBe('https://idp.example/a.png')
    expect(image?.getAttribute('alt')).toBe('')
    expect(image?.getAttribute('aria-hidden')).toBe('true')
    expect(image?.getAttribute('referrerpolicy')).toBe('no-referrer')
    expect(container.querySelector('svg')).toBeTruthy()
    expect(getComputedStyle(image!).visibility).toBe('hidden')

    fireEvent.load(image!)
    expect(portrait?.getAttribute('data-portrait-state')).toBe('image')
    expect(container.querySelector('svg')).toBeNull()
    expect(getComputedStyle(container.querySelector('img')!).visibility).toBe('visible')
  })

  it('resets when the account or picture changes', () => {
    const { container, rerender } = render(<AccountPortrait profile={profile('a', 'https://idp.example/a.png')} />)
    fireEvent.load(container.querySelector('img')!)
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('image')

    rerender(<AccountPortrait profile={profile('b', 'https://idp.example/b.png')} />)
    expect(container.querySelector('img')?.getAttribute('src')).toBe('https://idp.example/b.png')
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('loading')
    expect(container.innerHTML).not.toContain('https://idp.example/a.png')

    rerender(<AccountPortrait profile={{ sub: 'b' }} />)
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('fallback')
    expect(container.querySelector('svg')).toBeTruthy()
    expect(container.querySelector('img')).toBeNull()
  })

  it('falls back when the picture is missing or the image fails', () => {
    const { container, rerender } = render(<AccountPortrait profile={{ sub: 'a' }} />)
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('fallback')
    expect(container.querySelector('svg')).toBeTruthy()
    expect(container.querySelector('img')).toBeNull()

    rerender(<AccountPortrait profile={{ sub: 'a', picture: '   ' }} />)
    expect(container.querySelector('img')).toBeNull()

    rerender(<AccountPortrait profile={profile('a', 'https://idp.example/a.png')} />)
    expect(container.querySelector('svg')).toBeTruthy()
    fireEvent.error(container.querySelector('img')!)
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('fallback')
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('svg')).toBeTruthy()
  })

  it('treats a cached image as loaded without a load event', () => {
    stubImage(true, 8)
    const { container } = render(<AccountPortrait profile={profile('a', 'https://idp.example/a.png')} />)
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('image')
    expect(container.querySelector('img')?.getAttribute('src')).toBe('https://idp.example/a.png')
  })

  it('treats a cached failure as the generic symbol', () => {
    stubImage(true, 0)
    const { container } = render(<AccountPortrait profile={profile('a', 'https://idp.example/missing.png')} />)
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('fallback')
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('svg')).toBeTruthy()
  })

  it('follows a new picture for the same account', () => {
    const { container, rerender } = render(<AccountPortrait profile={profile('a', 'https://idp.example/a.png')} />)
    fireEvent.load(container.querySelector('img')!)

    rerender(<AccountPortrait profile={profile('a', 'https://idp.example/b.png')} />)
    expect(container.querySelector('img')?.getAttribute('src')).toBe('https://idp.example/b.png')
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('loading')
    expect(container.innerHTML).not.toContain('https://idp.example/a.png')
    fireEvent.load(container.querySelector('img')!)
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('image')

    rerender(<AccountPortrait profile={{ sub: 'a' }} />)
    expect(container.querySelector('.account-portrait')?.getAttribute('data-portrait-state')).toBe('fallback')
    expect(container.querySelector('svg')).toBeTruthy()
    expect(container.querySelector('img')).toBeNull()
  })
})

function profile(sub: string, picture: string): PortraitProfile {
  return { sub, picture }
}

const imageDescriptors = {
  complete: Object.getOwnPropertyDescriptor(HTMLImageElement.prototype, 'complete'),
  naturalWidth: Object.getOwnPropertyDescriptor(HTMLImageElement.prototype, 'naturalWidth'),
}

function stubImage(complete: boolean, naturalWidth: number) {
  Object.defineProperty(HTMLImageElement.prototype, 'complete', { configurable: true, get: () => complete })
  Object.defineProperty(HTMLImageElement.prototype, 'naturalWidth', { configurable: true, get: () => naturalWidth })
}

function restoreImage() {
  restore('complete')
  restore('naturalWidth')
}

function restore(name: 'complete' | 'naturalWidth') {
  const descriptor = imageDescriptors[name]
  if (descriptor) Object.defineProperty(HTMLImageElement.prototype, name, descriptor)
}
