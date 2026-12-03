import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')

function read(name: string) {
  return readFileSync(join(root, name))
}

function links(html: string) {
  return [...html.matchAll(/<link\b[^>]*>/gi)].map((match) => match[0])
}

function hasLink(html: string, attrs: Record<string, string>) {
  return links(html).some((tag) => Object.entries(attrs).every(([key, value]) => tag.includes(`${key}="${value}"`)))
}

function pngSize(name: string) {
  const buf = read(`public/${name}`)
  expect(buf.subarray(0, 8).toString('hex')).toBe('89504e470d0a1a0a')
  expect(buf.subarray(12, 16).toString('ascii')).toBe('IHDR')
  return { width: buf.readUInt32BE(16), height: buf.readUInt32BE(20) }
}

describe('application icon', () => {
  const html = read('index.html').toString('utf8')
  const svg = read('public/favicon.svg').toString('utf8')

  it('keeps the title Weir and links the tab icon', () => {
    expect(html).toContain('<title>Weir</title>')
    expect(hasLink(html, { rel: 'icon', href: '/favicon.svg', type: 'image/svg+xml' })).toBe(true)
    expect(hasLink(html, { rel: 'icon', href: '/favicon-32.png', type: 'image/png', sizes: '32x32' })).toBe(true)
  })

  it('draws the article mark in the reader colors with no external reference', () => {
    expect(svg).toContain('#f6f1e7')
    expect(svg).toContain('#2c2a26')
    expect(svg).toContain('#c4654a')
    expect(svg).toContain('#5c564e')
    expect(svg.toLowerCase()).not.toContain('script')
    expect(svg.toLowerCase()).not.toContain('foreignobject')
    expect(svg).not.toContain('http:')
    expect(svg).not.toContain('https:')
  })

  it('ships a 32-pixel PNG and the same bytes at favicon.ico', () => {
    expect(pngSize('favicon-32.png')).toEqual({ width: 32, height: 32 })
    expect(read('public/favicon.ico').equals(read('public/favicon-32.png'))).toBe(true)
  })

  it('links the shortcut icon and the manifest', () => {
    expect(hasLink(html, { rel: 'apple-touch-icon', href: '/apple-touch-icon.png', sizes: '180x180' })).toBe(true)
    expect(hasLink(html, { rel: 'manifest', href: '/site.webmanifest' })).toBe(true)
    const manifest = JSON.parse(read('public/site.webmanifest').toString('utf8')) as {
      name: string
      short_name: string
      display: string
      theme_color: string
      background_color: string
      icons: { src: string; sizes: string; type: string; purpose: string }[]
    }
    expect(manifest.name).toBe('Weir')
    expect(manifest.short_name).toBe('Weir')
    expect(manifest.display).toBe('browser')
    expect(manifest.theme_color).toBe('#f6f1e7')
    expect(manifest.background_color).toBe('#f6f1e7')
    expect(manifest.icons).toEqual([
      { src: '/icon-192.png', sizes: '192x192', type: 'image/png', purpose: 'any' },
      { src: '/icon-512.png', sizes: '512x512', type: 'image/png', purpose: 'any' },
      { src: '/icon-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
    ])
    expect(pngSize('apple-touch-icon.png')).toEqual({ width: 180, height: 180 })
    expect(pngSize('icon-192.png')).toEqual({ width: 192, height: 192 })
    expect(pngSize('icon-512.png')).toEqual({ width: 512, height: 512 })
  })
})
