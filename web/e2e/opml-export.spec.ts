import { readFile } from 'node:fs/promises'
import { expect, test } from '@playwright/test'
import { signInThroughIssuer } from './session-setup'

test('export OPML', async ({ page }) => {
  await signInThroughIssuer(page)
  await page.getByRole('button', { name: 'Account' }).click()
  const downloadPromise = page.waitForEvent('download')
  await page.getByRole('menuitem', { name: 'Export OPML' }).click()
  const download = await downloadPromise
  expect(download.suggestedFilename()).toBe('weir-subscriptions.opml')
  const text = await readFile(await download.path(), 'utf8')
  expect(text.startsWith('<opml version="2.0">')).toBe(true)
  await expect(page.getByText('Subscriptions exported')).toBeVisible()
  await expect(page.getByText('Subscriptions exported')).not.toContainText('fetch')
})
