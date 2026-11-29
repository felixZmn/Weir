import { execFileSync } from 'node:child_process'
import { createHash, randomBytes } from 'node:crypto'
import { expect, type Page } from '@playwright/test'
import { User, UserManager, WebStorageStateStore, type IdTokenClaims } from 'oidc-client-ts'

const baseURL = process.env.WEIR_BASE_URL || 'http://127.0.0.1:8080'

export async function discovery() {
  const config = await (await fetch(`${baseURL}/v1/config`)).json() as { issuer: string; clientId: string; audience: string }
  const document = await (await fetch(`${config.issuer.replace(/\/$/, '')}/.well-known/openid-configuration`)).json() as {
    authorization_endpoint?: string
    token_endpoint?: string
    jwks_uri?: string
    end_session_endpoint?: string
  }
  for (const key of ['authorization_endpoint', 'token_endpoint', 'jwks_uri', 'end_session_endpoint'] as const) {
    if (!document[key]) throw new Error(`discovery missing ${key}`)
  }
  return { config, document }
}

export async function signInThroughIssuer(page: Page, username = `reader-${Date.now()}-${Math.floor(Math.random() * 100000)}`) {
  const { document } = await discovery()
  await page.goto('/')
  await page.getByRole('button', { name: 'Sign in' }).click()
  await page.waitForURL((url) => url.href.startsWith(new URL(document.authorization_endpoint!).origin))
  const input = page.locator('input[name="username"], input[type="text"], input[type="email"]').first()
  if (await input.count()) {
    await input.fill(username)
  }
  const submit = page.locator('button[type="submit"], input[type="submit"]').first()
  if (await submit.count()) await submit.click()
  else await page.getByRole('button').first().click()
  await page.waitForURL((url) => url.href.startsWith(baseURL))
  await expect(page.getByText('All articles').first()).toBeVisible()
}

async function issueToken(username = 'reader') {
  const { config, document } = await discovery()
  const verifier = randomBytes(32).toString('base64url')
  const challenge = createHash('sha256').update(verifier).digest('base64url')
  const redirect = `${baseURL}/`
  const authorize = new URL(document.authorization_endpoint!)
  authorize.searchParams.set('response_type', 'code')
  authorize.searchParams.set('client_id', config.clientId)
  authorize.searchParams.set('redirect_uri', redirect)
  authorize.searchParams.set('scope', 'openid profile email offline_access')
  authorize.searchParams.set('state', 'store-user')
  authorize.searchParams.set('code_challenge', challenge)
  authorize.searchParams.set('code_challenge_method', 'S256')
  const login = await fetch(authorize, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams({ username }),
    redirect: 'manual',
  })
  const location = login.headers.get('location')
  if (!location) throw new Error('login did not return to the reader')
  const code = new URL(location).searchParams.get('code')
  if (!code) throw new Error('login did not return a code')
  const token = await fetch(document.token_endpoint!, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams({
      grant_type: 'authorization_code',
      code,
      client_id: config.clientId,
      redirect_uri: redirect,
      code_verifier: verifier,
    }),
  })
  if (!token.ok) throw new Error(await token.text())
  return { config, issued: await token.json() as { access_token: string; refresh_token?: string; id_token?: string; expires_in?: number } }
}

export async function storeAcceptedUser(page: Page, options?: { username?: string; profile?: Record<string, unknown> }) {
  const username = options?.username ?? 'reader'
  const { config, issued } = await issueToken(username)
  await page.goto('/')
  const store = {
    get length() {
      return page.evaluate(() => window.localStorage.length)
    },
    async clear() {
      await page.evaluate(() => window.localStorage.clear())
    },
    async key(index: number) {
      return page.evaluate((i) => window.localStorage.key(i), index)
    },
    async getItem(key: string) {
      return page.evaluate((name) => window.localStorage.getItem(name), key)
    },
    async setItem(key: string, value: string) {
      await page.evaluate(([name, item]) => window.localStorage.setItem(name, item), [key, value] as const)
    },
    async removeItem(key: string) {
      await page.evaluate((name) => window.localStorage.removeItem(name), key)
    },
  }
  const userManager = new UserManager({
    authority: config.issuer,
    client_id: config.clientId,
    redirect_uri: `${baseURL}/`,
    post_logout_redirect_uri: `${baseURL}/`,
    automaticSilentRenew: false,
    silent_redirect_uri: '',
    userStore: new WebStorageStateStore({ store }),
  })
  const now = Math.floor(Date.now() / 1000)
  const profile = {
    sub: username,
    iss: config.issuer,
    aud: config.audience,
    exp: now + 3600,
    iat: now,
    ...options?.profile,
  } as IdTokenClaims
  await userManager.storeUser(
    new User({
      access_token: issued.access_token,
      token_type: 'Bearer',
      refresh_token: issued.refresh_token,
      id_token: issued.id_token,
      expires_at: now + (issued.expires_in ?? 3600),
      profile,
    }),
  )
  await page.reload()
  await expect(page.getByText('All articles').first()).toBeVisible()
  return issued.access_token
}

export function seedItem(feedName: string, title: string, html: string, link: string) {
  const quote = (value: string) => value.replace(/'/g, "''")
  const sql = `INSERT INTO items (feed_id, item_key, title, link, published_at, content_html) VALUES ('weir/${quote(feedName)}', '${quote(title)}', '${quote(title)}', '${quote(link)}', NOW(), '${quote(html)}')`
  execFileSync('docker', ['exec', '-i', 'weir-e2e-pg', 'psql', '-U', 'weir', '-d', 'weir', '-c', sql], { stdio: 'inherit' })
}
