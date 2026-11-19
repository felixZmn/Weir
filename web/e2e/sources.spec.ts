import { expect, test } from '@playwright/test'
import { signInThroughIssuer } from './session-setup'

test('manage folders and feeds', async ({ page }) => {
  await signInThroughIssuer(page)
  await page.setViewportSize({ width: 1280, height: 900 })
  const folder = `Folder ${Date.now()}`
  await page.getByRole('button', { name: 'Create folder' }).click()
  await page.getByLabel('Name').fill(folder)
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  await expect(page.getByText('Folder created')).toBeVisible()

  await page.getByRole('button', { name: 'Add feed' }).first().click()
  await page.getByLabel('Feed URL').fill('https://example.com/weir-e2e.xml')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  await expect(page.getByText('Feed added')).toBeVisible()

  await page.getByRole('button', { name: 'Feed actions example.com' }).click()
  await page.getByRole('menuitem', { name: 'Move' }).click()
  await page.getByRole('button', { name: 'Unfiled' }).click()
  await expect(page.getByText('Feed moved')).toBeVisible()

  await page.getByRole('button', { name: 'Folder actions' }).click()
  await page.getByRole('menuitem', { name: 'Delete' }).click()
  await expect(page.getByText('Feeds in this folder stay in your library and become unfiled.')).toBeVisible()
  await page.getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText('Folder deleted')).toBeVisible()
  await expect(page.getByText('All articles').first()).toBeVisible()

  await page.getByRole('button', { name: 'Add feed' }).first().click()
  await page.getByLabel('Feed URL').fill('not a url')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  await expect(page.getByText(/invalid feed url/i)).toBeVisible()
  await page.keyboard.press('Escape')

  await page.getByRole('button', { name: 'Create folder' }).click()
  await page.getByLabel('Name').fill(folder)
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  await page.getByRole('button', { name: 'Create folder' }).click()
  await page.getByLabel('Name').fill(folder)
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  await expect(page.getByText(/duplicate|unique|exists/i)).toBeVisible()
})
