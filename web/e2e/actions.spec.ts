import { expect, test } from '@playwright/test'
import { seedItem, signInThroughIssuer } from './session-setup'

test('article actions stay in the reader', async ({ page, context }) => {
  await signInThroughIssuer(page)
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.getByRole('button', { name: 'Add feed' }).first().click()
  await page.getByLabel('Feed URL').fill(`https://example.com/actions-${Date.now()}.xml`)
  const created = page.waitForResponse((response) => response.url().includes('/v1/subscriptions') && response.request().method() === 'POST')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  const response = await created
  const subscription = await response.json()
  seedItem(
    subscription.feedName,
    'Hostile',
    '<p>Saved text</p><a href="https://example.com/story">Outside</a><script>window.__xss=1</script><a href="javascript:alert(1)">bad</a>',
    'https://example.com/original',
  )
  await page.reload()
  await page.getByText('Hostile').click()
  await expect(page).toHaveURL(/article=/)
  const articleURL = page.url()
  const popup = context.waitForEvent('page')
  await page.locator('.article-body a', { hasText: 'Outside' }).click()
  const opened = await popup
  expect(opened.url()).toContain('example.com/story')
  expect(page.url()).toBe(articleURL)
  expect(await page.evaluate(() => (window as unknown as { __xss?: number }).__xss)).toBeUndefined()

  await page.route('**/v1/articles/*/state', (route) => route.fulfill({ status: 500, body: '{"error":"nope"}' }))
  await page.locator('.reader-toolbar').getByRole('button', { name: 'Star', exact: true }).click()
  await expect(page.getByText('Could not update the article')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Article actions' })).toHaveCount(0)
})
