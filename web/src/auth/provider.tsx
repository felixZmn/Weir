import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { AuthProvider, useAuth } from 'react-oidc-context'
import { UserManager, WebStorageStateStore } from 'oidc-client-ts'
import { api, setAccessTokenGetter, type PublicConfig } from '../api/client'
import { handleAccessTokenExpired, handleAccessTokenExpiring, stripAuthParams } from './session'

const ManagerContext = createContext<UserManager | null>(null)

export function useUserManager(): UserManager {
  const manager = useContext(ManagerContext)
  if (!manager) throw new Error('OIDC provider is not ready')
  return manager
}

export function WeirAuth({ children }: { children: ReactNode }) {
  const [config, setConfig] = useState<PublicConfig | null>(null)
  const [error, setError] = useState<string | null>(null)
  useEffect(() => {
    api.config().then(setConfig).catch(() => setError('Could not load sign-in settings'))
  }, [])
  if (error) return <p>{error}</p>
  if (!config) return <p>Loading…</p>
  return <OidcApp config={config}>{children}</OidcApp>
}

function OidcApp({ config, children }: { config: PublicConfig; children: ReactNode }) {
  const userManager = useMemo(() => {
    const origin = window.location.origin
    return new UserManager({
      authority: config.issuer,
      client_id: config.clientId,
      redirect_uri: `${origin}/`,
      post_logout_redirect_uri: `${origin}/`,
      response_type: 'code',
      scope: 'openid profile email offline_access',
      automaticSilentRenew: false,
      silent_redirect_uri: '',
      userStore: new WebStorageStateStore({ store: window.localStorage }),
    })
  }, [config.clientId, config.issuer])

  useEffect(() => {
    const busy = { current: false }
    const expiredOnce = { current: false }
    const onExpiring = () => {
      void handleAccessTokenExpiring({
        getUser: () => userManager.getUser(),
        signinSilent: () => userManager.signinSilent(),
        removeUser: () => userManager.removeUser(),
        busy,
      })
    }
    const onExpired = () => {
      void handleAccessTokenExpired(() => userManager.removeUser(), expiredOnce)
    }
    userManager.events.addAccessTokenExpiring(onExpiring)
    userManager.events.addAccessTokenExpired(onExpired)
    const params = new URLSearchParams(window.location.search)
    if (params.has('state') && !params.has('code')) {
      void userManager.signoutRedirectCallback().finally(() => {
        window.history.replaceState({}, document.title, stripAuthParams())
      })
    }
    return () => {
      userManager.events.removeAccessTokenExpiring(onExpiring)
      userManager.events.removeAccessTokenExpired(onExpired)
    }
  }, [userManager])

  return (
    <ManagerContext.Provider value={userManager}>
      <AuthProvider
        userManager={userManager}
        onSigninCallback={() => {
          window.history.replaceState({}, document.title, stripAuthParams())
        }}
      >
        <TokenBridge>{children}</TokenBridge>
      </AuthProvider>
    </ManagerContext.Provider>
  )
}

function TokenBridge({ children }: { children: ReactNode }) {
  const auth = useAuth()
  setAccessTokenGetter(() => auth.user?.access_token ?? null)
  return children
}
