import { expect, test } from '@playwright/test'
import { seedItem, signInThroughIssuer } from './session-setup'

test('header search filters articles by scope', async ({ page }) => {
  test.setTimeout(120_000)
  await signInThroughIssuer(page)
  await page.setViewportSize({ width: 1280, height: 900 })

  const stamp = Date.now()
  const folder = `News ${stamp}`
  await page.getByRole('button', { name: 'Create folder' }).click()
  await page.getByLabel('Name').fill(folder)
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  await expect(page.getByText('Folder created')).toBeVisible()

  await page.getByRole('button', { name: 'Add feed' }).first().click()
  const feedURL = `https://example.com/search-${stamp}.xml`
  await page.getByLabel('Feed URL').fill(feedURL)
  const created = page.waitForResponse(
    (response) => response.url().includes('/v1/subscriptions') && response.request().method() === 'POST',
  )
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  const subscription = (await (await created).json()) as { id: string; feedName: string }
  await expect(page.getByText('Feed added')).toBeVisible()

  await page.getByRole('button', { name: 'Feed actions example.com' }).click()
  await page.getByRole('menuitem', { name: 'Move' }).click()
  await page.getByRole('dialog', { name: 'Move feed' }).getByRole('combobox', { name: 'Folder' }).click()
  await page.getByRole('option', { name: folder }).click()
  await page.getByRole('button', { name: 'Move', exact: true }).click()
  await expect(page.getByText('Feed moved')).toBeVisible()

  for (let i = 0; i < 20; i++) {
    seedItem(subscription.feedName, `Filler ${stamp}-${i}`, `<p>body ${i}</p>`, `https://example.com/f-${i}`)
  }
  seedItem(subscription.feedName, `UniqueNeedle ${stamp}`, '<p>special</p>', `https://example.com/needle`)
  seedItem(subscription.feedName, `OpenMe ${stamp}`, '<p>open pane</p>', `https://example.com/open`)

  await page.getByRole('button', { name: 'Add feed' }).first().click()
  await page.getByLabel('Feed URL').fill(`https://example.net/other-${stamp}.xml`)
  const otherCreated = page.waitForResponse(
    (response) => response.url().includes('/v1/subscriptions') && response.request().method() === 'POST',
  )
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  const other = (await (await otherCreated).json()) as { feedName: string }
  await expect(page.getByText('Feed added')).toBeVisible()
  seedItem(other.feedName, `UniqueNeedle ${stamp}`, '<p>other feed</p>', `https://example.com/other-needle`)

  await page.reload()
  await page.getByRole('button', { name: folder, exact: true }).click()

  const search = page.getByRole('searchbox', { name: 'Search articles' })
  await expect(search).toBeVisible()
  const box = await search.boundingBox()
  const header = await page.locator('.shell-header').boundingBox()
  expect(box && header).toBeTruthy()
  if (box && header) {
    const centerX = header.x + header.width / 2
    expect(Math.abs(box.x + box.width / 2 - centerX)).toBeLessThan(24)
  }
  await expect(search).toHaveAttribute('placeholder', `Search in ${folder}`)

  const started = Date.now()
  await search.fill(`UniqueNeedle ${stamp}`)
  await expect(page.getByTestId('article-row')).toHaveCount(1, { timeout: 2000 })
  expect(Date.now() - started).toBeLessThan(2000)
  await expect(page.getByText(`UniqueNeedle ${stamp}`)).toBeVisible()
  await expect(page.getByText(`OpenMe ${stamp}`)).toHaveCount(0)

  await search.fill('')
  await expect(page.getByText(`OpenMe ${stamp}`)).toBeVisible({ timeout: 2000 })
  await page.getByText(`OpenMe ${stamp}`).click()
  await expect(page).toHaveURL(/article=/)
  const articleURL = page.url()
  await search.fill(`nomatch-${stamp}-zzz`)
  await expect(page.getByText('No articles match your search.')).toBeVisible({ timeout: 2000 })
  expect(page.url()).toBe(articleURL)

  await search.fill('')
  await expect(page.getByText('No articles match your search.')).toHaveCount(0)
  await expect(page.getByTestId('article-row').first()).toBeVisible({ timeout: 2000 })

  await page.getByRole('button', { name: 'example.com', exact: true }).click()
  await expect(search).toHaveAttribute('placeholder', /Search in example\.com/)
  await search.fill(`UniqueNeedle ${stamp}`)
  await expect(page.getByTestId('article-row')).toHaveCount(1, { timeout: 2000 })

  await page.getByRole('button', { name: 'Unread', exact: true }).click()
  await expect(search).toHaveAttribute('placeholder', 'Search in Unread')
  await expect(search).toHaveValue(`UniqueNeedle ${stamp}`)
  await expect(page.getByTestId('article-row').first()).toBeVisible({ timeout: 2000 })

  await page.locator('.list-header').click()
  await page.keyboard.press('/')
  await expect(search).toBeFocused({ timeout: 1000 })
  expect(await search.inputValue()).toBe(`UniqueNeedle ${stamp}`)

  await search.press('Escape')
  await expect(search).not.toBeFocused()
  await expect(search).toHaveValue(`UniqueNeedle ${stamp}`)

  for (const width of [1280, 900, 320] as const) {
    await page.setViewportSize({ width, height: 800 })
    await expect(search).toBeVisible()
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)
    expect(overflow).toBe(true)
    await expect(page.getByRole('button', { name: 'Account' })).toBeVisible()
  }
})
