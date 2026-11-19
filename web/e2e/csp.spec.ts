import { expect, test } from '@playwright/test'
import { signInThroughIssuer } from './session-setup'

test('csp allows the reader chrome', async ({ page }) => {
  const violations: string[] = []
  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      ;(window as unknown as { __csp?: string[] }).__csp = (window as unknown as { __csp?: string[] }).__csp || []
      ;(window as unknown as { __csp: string[] }).__csp.push(`${event.violatedDirective} ${event.blockedURI}`)
    })
  })
  await signInThroughIssuer(page)
  const csp = (await page.request.get('/')).headers()['content-security-policy']
  expect(csp).toContain("script-src 'self'")
  expect(csp).toMatch(/style-src 'self' 'nonce-/)
  expect(csp).not.toContain('unsafe-inline')
  expect(csp).not.toContain('unsafe-eval')

  await page.setViewportSize({ width: 1280, height: 800 })
  await page.getByRole('button', { name: 'Account' }).click().catch(async () => {
    await page.getByRole('button').last().click()
  })
  await page.keyboard.press('Escape')
  await page.setViewportSize({ width: 320, height: 700 })
  await page.getByRole('button', { name: 'Navigation' }).click()
  await page.getByRole('button', { name: 'Create folder' }).click()
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(1)
  violations.push(...(await page.evaluate(() => (window as unknown as { __csp?: string[] }).__csp || [])))
  expect(violations).toEqual([])
})
