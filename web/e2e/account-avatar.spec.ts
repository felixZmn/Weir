import { expect, test, type Page } from '@playwright/test'
import { seedItem, storeAcceptedUser } from './session-setup'

const portraitA = dataImage('<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4"><rect width="8" height="4" fill="#c45c26"/></svg>')
const portraitB = dataImage('<svg xmlns="http://www.w3.org/2000/svg" width="4" height="8"><rect width="4" height="8" fill="#2c2a26"/></svg>')
const httpsPortrait = 'https://idp.example/a.png'
const png = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
)

test('shows the signed-in portrait in the account button', async ({ page }) => {
  const violations = await watchViolations(page)
  await storeAcceptedUser(page, { username: 'reader-a', profile: { preferred_username: 'reader-a', picture: portraitA } })
  await expectPortrait(page, portraitA)
  await expect(page.getByText('All articles').first()).toBeVisible()

  const button = page.getByRole('button', { name: 'Account' })
  await button.click()
  await expect(page.getByText('reader-a')).toBeVisible()
  await expect(page.getByText('Import OPML')).toBeVisible()
  await expect(page.getByText('Export OPML')).toBeVisible()
  await expect(page.getByText('Sign out')).toBeVisible()
  await page.keyboard.press('Escape')

  await focusAccountButton(page)
  await page.keyboard.press('Enter')
  await expect(page.getByText('reader-a')).toBeVisible()
  await expect(button).toHaveAttribute('aria-label', 'Account')

  await page.reload()
  await expectPortrait(page, portraitA)

  await page.getByRole('button', { name: 'Add feed' }).first().click()
  await page.getByLabel('Feed URL').fill(`https://example.com/avatar-${Date.now()}.xml`)
  const created = page.waitForResponse((response) => response.url().includes('/v1/subscriptions') && response.request().method() === 'POST')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  const subscription = await (await created).json()
  seedItem(subscription.feedName, 'Avatar story', '<p>Portrait stays</p>', 'https://example.com/avatar-story')
  await page.reload()
  await page.getByText('Avatar story').click()
  await expect(page).toHaveURL(/article=/)
  await expectPortrait(page, portraitA)

  for (const width of [1280, 320]) {
    await page.setViewportSize({ width, height: 800 })
    const box = await page.locator('.account-button').boundingBox()
    expect(Math.round(box?.width ?? 0)).toBe(32)
    expect(Math.round(box?.height ?? 0)).toBe(32)
    const overflows = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth + 1)
    expect(overflows).toBe(false)
  }

  await expect(page.locator('link[rel="icon"][href="/favicon.svg"]')).toHaveCount(1)
  const outside = await page.locator('.account-portrait').evaluateAll((nodes) => nodes.filter((node) => !node.closest('.account-button')).length)
  expect(outside).toBe(0)
  expect(await violations()).toEqual([])
})

test('loads an https portrait without a page-policy violation', async ({ page }) => {
  const violations = await watchViolations(page)
  await page.route(httpsPortrait, (route) => route.fulfill({ status: 200, contentType: 'image/png', body: png }))
  await storeAcceptedUser(page, {
    username: 'reader-https',
    profile: { preferred_username: 'reader-https', picture: httpsPortrait },
  })
  await expectPortrait(page, httpsPortrait)
  expect(await violations()).toEqual([])
})

test('never keeps a previous account portrait', async ({ page }) => {
  test.setTimeout(120_000)
  for (let i = 0; i < 10; i++) {
    const current = i % 2 === 0 ? portraitA : portraitB
    const previous = current === portraitA ? portraitB : portraitA
    const username = i % 2 === 0 ? 'reader-a' : 'reader-b'
    await storeAcceptedUser(page, {
      username,
      profile: { sub: username, preferred_username: username, picture: current },
    })
    await expectPortrait(page, current)
    await expect(page.locator('img.account-portrait-image')).toHaveCount(1)
    const srcs = await page.locator('img').evaluateAll((nodes) => nodes.map((node) => node.getAttribute('src')))
    expect(srcs).not.toContain(previous)
  }
  await page.evaluate(() => localStorage.clear())
  await page.reload()
  await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Account' })).toHaveCount(0)
  await expect(page.locator('.account-portrait')).toHaveCount(0)
})

test('falls back when the portrait is missing or invalid', async ({ page }) => {
  await storeAcceptedUser(page, { username: 'reader-none', profile: { preferred_username: 'reader-none' } })
  await expectFallback(page, 'reader-none')
  await storeAcceptedUser(page, {
    username: 'reader-broken',
    profile: { preferred_username: 'reader-broken', picture: 'data:image/png;base64,AAAA' },
  })
  await expectFallback(page, 'reader-broken')
})

test('reflects a changed or removed picture on the next session', async ({ page }) => {
  const subject = 'reader-a'
  await storeAcceptedUser(page, { username: subject, profile: { sub: subject, preferred_username: subject, picture: portraitA } })
  await expectPortrait(page, portraitA)
  await storeAcceptedUser(page, { username: subject, profile: { sub: subject, preferred_username: subject, picture: portraitB } })
  await expectPortrait(page, portraitB)
  const srcs = await page.locator('img').evaluateAll((nodes) => nodes.map((node) => node.getAttribute('src')))
  expect(srcs).not.toContain(portraitA)
  await storeAcceptedUser(page, { username: subject, profile: { sub: subject, preferred_username: subject } })
  await expect(page.locator('.account-button svg')).toBeVisible()
  await expect(page.locator('img.account-portrait-image')).toHaveCount(0)
})

function dataImage(svg: string) {
  return `data:image/svg+xml;base64,${Buffer.from(svg).toString('base64')}`
}

async function watchViolations(page: Page) {
  await page.addInitScript(() => {
    const list: string[] = []
    addEventListener('securitypolicyviolation', (event) => {
      list.push(`${event.violatedDirective} ${event.blockedURI}`)
    })
    Object.assign(window, { __cspViolations: list })
  })
  return () => page.evaluate(() => (window as unknown as { __cspViolations?: string[] }).__cspViolations ?? [])
}

async function expectPortrait(page: Page, src: string) {
  const image = page.locator('.account-button img.account-portrait-image')
  await expect(image).toHaveAttribute('src', src)
  const portrait = page.locator('.account-button .account-portrait')
  await expect(portrait).toHaveAttribute('data-portrait-state', 'image')
  const box = await portrait.boundingBox()
  expect(Math.round(box?.width ?? 0)).toBe(24)
  expect(Math.round(box?.height ?? 0)).toBe(24)
  await expect(image).toHaveCSS('object-fit', 'cover')
  const radius = await image.evaluate((node) => getComputedStyle(node).borderRadius)
  expect(radius === '50%' || radius === '12px').toBe(true)
  await expect(portrait).toHaveCSS('background-color', 'rgb(228, 220, 207)')
}

async function expectFallback(page: Page, name: string) {
  await expect(page.locator('.account-button svg')).toBeVisible()
  await expect(page.locator('img.account-portrait-image')).toHaveCount(0)
  await page.getByRole('button', { name: 'Account' }).click()
  await expect(page.getByText(name)).toBeVisible()
  await expect(page.getByText('Import OPML')).toBeVisible()
  await expect(page.getByText('Export OPML')).toBeVisible()
  await expect(page.getByText('Sign out')).toBeVisible()
  await page.keyboard.press('Escape')
}

async function focusAccountButton(page: Page) {
  const button = page.getByRole('button', { name: 'Account' })
  for (let i = 0; i < 30; i++) {
    if (await button.evaluate((node) => node === document.activeElement)) return
    await page.keyboard.press('Tab')
  }
  await button.focus()
}
