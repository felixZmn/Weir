import { expect, test } from '@playwright/test'
import { signInThroughIssuer } from './session-setup'

test('layouts keep the library on screen without horizontal scroll', async ({ page }) => {
  await signInThroughIssuer(page)

  await page.setViewportSize({ width: 1280, height: 800 })
  await expect(page.locator('[data-layout="wide"]')).toBeVisible()
  const wideNav = await page.locator('[data-col="nav"]').boundingBox()
  const wideList = await page.locator('[data-col="list"]').boundingBox()
  expect(wideNav?.width).toBeGreaterThan(270)
  expect(wideNav?.width).toBeLessThan(290)
  expect(wideList?.width).toBeGreaterThan(390)
  expect(wideList?.width).toBeLessThan(410)

  await page.setViewportSize({ width: 1000, height: 800 })
  await expect(page.locator('[data-layout="medium"]')).toBeVisible()
  const rail = await page.locator('[data-col="nav"]').boundingBox()
  const list = await page.locator('[data-col="list"]').boundingBox()
  expect(rail?.width).toBeGreaterThan(56)
  expect(rail?.width).toBeLessThan(72)
  expect(list?.width).toBeGreaterThan(350)
  expect(list?.width).toBeLessThan(370)
  await page.getByRole('button', { name: 'Navigation' }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await page.keyboard.press('Escape')

  await page.setViewportSize({ width: 390, height: 800 })
  await expect(page.locator('[data-layout="narrow"]')).toBeVisible()
  await expect(page.locator('[data-col="list"]')).toBeVisible()
  await expect(page.locator('[data-col="reader"]')).toHaveCount(0)

  await page.setViewportSize({ width: 320, height: 700 })
  await page.getByRole('button', { name: 'Navigation' }).click()
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(1)
})
