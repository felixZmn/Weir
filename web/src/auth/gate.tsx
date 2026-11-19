import type { ReactNode } from 'react'
import { useAuth } from 'react-oidc-context'

export function Gate({ children }: { children: ReactNode }) {
  const auth = useAuth()
  if (auth.isLoading) return <p>Loading…</p>
  if (!auth.isAuthenticated) {
    return (
      <main className="sign-in">
        <h1>Weir</h1>
        <p>Sign in to read your library.</p>
        <button type="button" onClick={() => void auth.signinRedirect()}>
          Sign in
        </button>
      </main>
    )
  }
  return children
}
