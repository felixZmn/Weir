import { InMemoryWebStorage, User, UserManager, WebStorageStateStore } from 'oidc-client-ts'
import { describe, expect, it, vi } from 'vitest'
import { handleAccessTokenExpired, handleAccessTokenExpiring, signOut } from './session'

const profile = { sub: 'reader', iss: 'https://issuer.example', aud: 'weir', exp: 4_000_000_000, iat: 1 }

describe('session renewal', () => {
  it('does not refresh without a refresh token and clears a user once when the token expires', async () => {
    const signinSilent = vi.fn()
    const removeUser = vi.fn(async () => {})
    await handleAccessTokenExpiring({
      getUser: async () => ({ refresh_token: undefined }),
      signinSilent,
      removeUser,
      busy: { current: false },
    })
    expect(signinSilent).not.toHaveBeenCalled()
    const once = { current: false }
    await handleAccessTokenExpired(removeUser, once)
    await handleAccessTokenExpired(removeUser, once)
    expect(removeUser).toHaveBeenCalledTimes(1)
  })

  it('clears the user once when silent refresh fails and does not call it again', async () => {
    const removeUser = vi.fn(async () => {})
    const signinSilent = vi.fn(async () => {
      throw new Error('denied')
    })
    const busy = { current: false }
    await handleAccessTokenExpiring({
      getUser: async () => ({ refresh_token: 'old' }),
      signinSilent,
      removeUser,
      busy,
    })
    await handleAccessTokenExpiring({
      getUser: async () => null,
      signinSilent,
      removeUser,
      busy,
    })
    expect(signinSilent).toHaveBeenCalledTimes(1)
    expect(removeUser).toHaveBeenCalledTimes(1)
  })

  it('replaces a refresh token and keeps the previous one when the response omits it', () => {
    const state = {
      access_token: 'old-access',
      token_type: 'Bearer',
      profile,
      refresh_token: 'old-refresh',
      id_token: 'id-token',
    }
    const rotated = new User({ ...state, access_token: 'new-access', refresh_token: 'new-refresh' })
    expect(rotated.refresh_token).toBe('new-refresh')
    const kept = new User({ ...state, ...{ access_token: 'newer-access', token_type: 'Bearer' } })
    expect(kept.refresh_token).toBe('old-refresh')
  })

  it('signs out through the end session endpoint or locally', async () => {
    const urls: string[] = []
    const settings = {
      authority: 'https://issuer.example',
      client_id: 'weir-reader',
      redirect_uri: 'https://reader.example/',
      post_logout_redirect_uri: 'https://reader.example/',
      automaticSilentRenew: false,
      silent_redirect_uri: '',
      userStore: new WebStorageStateStore({ store: new InMemoryWebStorage() }),
      metadata: {
        issuer: 'https://issuer.example',
        authorization_endpoint: 'https://issuer.example/authorize',
        token_endpoint: 'https://issuer.example/token',
        jwks_uri: 'https://issuer.example/jwks',
        end_session_endpoint: 'https://issuer.example/logout',
      },
    }
    const manager = new UserManager(settings, {
      async prepare() {
        return {
          async navigate(params: { url: string }) {
            urls.push(params.url)
            return { url: params.url }
          },
          close() {},
        }
      },
      async callback() {},
    })
    await manager.storeUser(
      new User({
        access_token: 'access',
        token_type: 'Bearer',
        profile,
        id_token: 'header.payload.sig',
        refresh_token: 'refresh',
      }),
    )
    await manager.signoutRedirect()
    expect(urls[0]).toContain('id_token_hint=header.payload.sig')
    expect(urls[0]).toContain('post_logout_redirect_uri=')
    expect(urls[0]).not.toContain('id_token_hint=&')
    const signoutRedirect = vi.fn(async () => {})
    const removeUser = vi.fn(async () => {})
    await signOut({ endSessionEndpoint: 'https://issuer.example/logout', signoutRedirect, removeUser })
    expect(signoutRedirect).toHaveBeenCalledOnce()
    expect(removeUser).not.toHaveBeenCalled()
    await signOut({ endSessionEndpoint: '', signoutRedirect, removeUser })
    expect(removeUser).toHaveBeenCalledOnce()
    expect(signoutRedirect).toHaveBeenCalledOnce()
  })
})
