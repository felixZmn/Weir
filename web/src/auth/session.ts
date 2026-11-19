export type RefreshUser = { refresh_token?: string | null }

export async function handleAccessTokenExpiring(deps: {
  getUser: () => Promise<RefreshUser | null>
  signinSilent: () => Promise<unknown>
  removeUser: () => Promise<void>
  busy: { current: boolean }
}): Promise<void> {
  if (deps.busy.current) return
  const user = await deps.getUser()
  if (!user?.refresh_token) return
  deps.busy.current = true
  try {
    await deps.signinSilent()
  } catch {
    await deps.removeUser()
  } finally {
    deps.busy.current = false
  }
}

export async function handleAccessTokenExpired(
  removeUser: () => Promise<void>,
  once: { current: boolean },
): Promise<void> {
  if (once.current) return
  once.current = true
  await removeUser()
}

export async function signOut(deps: {
  endSessionEndpoint?: string | null
  signoutRedirect: () => Promise<void>
  removeUser: () => Promise<void>
}): Promise<void> {
  if (deps.endSessionEndpoint) {
    await deps.signoutRedirect()
    return
  }
  await deps.removeUser()
}

export function stripAuthParams(href = window.location.href): string {
  const url = new URL(href)
  url.searchParams.delete('code')
  url.searchParams.delete('state')
  url.searchParams.delete('session_state')
  return url.pathname + url.search + url.hash
}
