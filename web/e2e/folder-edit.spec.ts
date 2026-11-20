import { expect, test } from '@playwright/test'
import { signInThroughIssuer } from './session-setup'

test('edit a folder name', async ({ page }) => {
  await signInThroughIssuer(page)
  await page.setViewportSize({ width: 1280, height: 900 })
  const folder = `Edit ${Date.now()}`
  const other = `Other ${Date.now()}`
  await page.getByRole('button', { name: 'Create folder' }).click()
  await page.getByLabel('Name').fill(folder)
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  await expect(page.getByText('Folder created')).toBeVisible()
  await page.getByRole('button', { name: 'Create folder' }).click()
  await page.getByLabel('Name').fill(other)
  await page.getByRole('button', { name: 'Create', exact: true }).click()
  await expect(page.getByText('Folder created').last()).toBeVisible()

  await page.getByRole('button', { name: 'Folder actions' }).first().click()
  await expect(page.getByRole('menuitem', { name: 'Edit' })).toBeVisible()
  await expect(page.getByRole('menuitem', { name: 'Rename' })).toHaveCount(0)
  await page.getByRole('menuitem', { name: 'Edit' }).click()
  const dialog = page.getByRole('dialog', { name: 'Edit folder' })
  await dialog.getByLabel('Name').fill(`${folder} typed`)
  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: 'Folder actions' }).first().click()
  await page.getByRole('menuitem', { name: 'Edit' }).click()
  await expect(dialog.getByLabel('Name')).toHaveValue(folder)

  await dialog.getByLabel('Name').fill(`${folder} next`)
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Folder updated')).toBeVisible()
  await expect(page.getByText(`${folder} next`)).toBeVisible()

  await page.getByRole('button', { name: 'Folder actions' }).first().click()
  await page.getByRole('menuitem', { name: 'Edit' }).click()
  await dialog.getByLabel('Name').fill(other)
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog.getByText('name already used')).toBeVisible()
  await expect(dialog).toBeVisible()

  await page.setViewportSize({ width: 320, height: 700 })
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)
  expect(overflow).toBe(true)
  await page.keyboard.press('Escape')
})
