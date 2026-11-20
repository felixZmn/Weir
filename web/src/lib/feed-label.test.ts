import { expect, test } from 'vitest'
import { feedLabel } from './feed-label'

const library = [
  { url: 'https://example.com/a/x' },
  { url: 'https://example.com/b' },
  { url: 'https://example.com/titled', title: 'Kept' },
]

test('feed label matches the reader rules', () => {
  expect(feedLabel({ title: '  Kept  ', url: 'https://example.com/a/x' }, library)).toBe('Kept')
  expect(feedLabel({ title: '   ', url: 'https://example.com/a/x' }, library)).toBe('example.com/a')
  expect(feedLabel({ url: 'https://example.com/b' }, library)).toBe('example.com/b')
  expect(feedLabel({ url: 'https://example.com/only' }, [{ url: 'https://example.com/only' }])).toBe('example.com')
  expect(feedLabel({ url: 'https://Example.com:443/feed' }, [{ url: 'https://Example.com:443/feed' }])).toBe('example.com')
  expect(feedLabel({ url: 'not a url' }, [{ url: 'not a url' }])).toBe('not a url')
})
