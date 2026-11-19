import { expect, test } from '@playwright/test'

const baseURL = process.env.WEIR_BASE_URL || 'http://127.0.0.1:8080'

test('assets and reserved routes come from the API binary', async ({ request }) => {
  const index = await request.get('/')
  const html = await index.text()
  expect(html).toContain('/assets/')
  expect(html).not.toContain('<body>Weir</body>')
  const asset = html.match(/\/assets\/[^"']+/)
  expect(asset).toBeTruthy()
  const file = await request.get(asset![0])
  expect(file.headers()['cache-control']).toContain('public, max-age=31536000, immutable')
  const health = await request.get('/healthz')
  expect(await health.text()).toBe('ok')
  const articles = await request.get('/v1/articles')
  expect(articles.status()).toBe(401)
  expect(articles.headers()['content-type']).toContain('application/json')
  expect(await articles.text()).not.toContain('<html')
  expect(baseURL).toContain('http')
})
