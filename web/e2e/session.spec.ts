import { expect, test } from '@playwright/test'
import { signInThroughIssuer, storeAcceptedUser } from './session-setup'

test('authorize and callback shows the library', async ({ page }) => {
  await signInThroughIssuer(page)
  await expect(page.getByRole('button', { name: 'Sign in' })).toHaveCount(0)
})

test('storeUser restores a session without writing the storage key', async ({ page }) => {
  await storeAcceptedUser(page)
  await page.reload()
  await expect(page.getByText('All articles').first()).toBeVisible()
})
