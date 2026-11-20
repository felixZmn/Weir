import { expect, test } from '@playwright/test'
import { signInThroughIssuer } from './session-setup'

test('import OPML', async ({ page }) => {
  await signInThroughIssuer(page)
  await page.setViewportSize({ width: 1280, height: 900 })
  const stamp = Date.now()
  const folder = `Imported ${stamp}`
  const xml = `<?xml version="1.0"?><opml version="2.0"><body><outline text="${folder}" title="${folder}"><outline text="One" title="One" type="rss" xmlUrl="https://example.com/imported-${stamp}.xml"/></outline></body></opml>`

  await chooseOpml(page, 'feeds.opml', xml)
  const dialog = page.getByRole('dialog', { name: 'Import OPML' })
  await expect(dialog.locator('.opml-stat', { hasText: 'Feeds to add' })).toContainText('1')
  await expect(dialog.locator('.opml-stat', { hasText: 'Already followed' })).toContainText('0')
  await expect(dialog.locator('.opml-stat', { hasText: 'New folders' })).toContainText('1')
  await expect(dialog.locator('.opml-stat', { hasText: 'Skipped' })).toContainText('0')
  await page.keyboard.press('Escape')
  await expect(page.getByText(folder)).toHaveCount(0)

  await chooseOpml(page, 'feeds.opml', xml)
  await dialog.getByRole('button', { name: 'Import' }).click()
  await expect(page.getByText('Imported 1 feeds')).toBeVisible()
  await expect(page.getByText('Imported 1 feeds')).not.toContainText('fetch')
  await expect(page.getByText(folder)).toBeVisible()

  await chooseOpml(page, 'bad.opml', 'not xml')
  await expect(page.getByText('file is not an OPML subscription list')).toBeVisible()

  await page.setViewportSize({ width: 320, height: 700 })
  const fits = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)
  expect(fits).toBe(true)
  await page.keyboard.press('Escape')
})

async function chooseOpml(page: import('@playwright/test').Page, name: string, body: string) {
  await page.getByRole('button', { name: 'Account' }).click()
  const chooser = page.waitForEvent('filechooser')
  await page.getByRole('menuitem', { name: 'Import OPML' }).click()
  await (await chooser).setFiles({ name, mimeType: 'text/x-opml', buffer: Buffer.from(body) })
}
