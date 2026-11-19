import { Menu } from '@mantine/core'
import { useAuth } from 'react-oidc-context'
import { SignOutIcon, UserIcon } from '@phosphor-icons/react'
import { useUserManager } from '../auth/provider'
import { signOut } from '../auth/session'

export function AccountMenu() {
  const auth = useAuth()
  const manager = useUserManager()
  const username = signedInName(auth.user?.profile)

  async function onSignOut() {
    const metadata = await manager.metadataService.getMetadata()
    await signOut({
      endSessionEndpoint: metadata.end_session_endpoint,
      signoutRedirect: () => manager.signoutRedirect(),
      removeUser: () => manager.removeUser(),
    })
  }

  return (
    <Menu trapFocus position="bottom-end" offset={6}>
      <Menu.Target>
        <button type="button" className="icon-button account-button" aria-label="Account">
          <UserIcon weight="regular" aria-hidden />
        </button>
      </Menu.Target>
      <Menu.Dropdown>
        <div className="account-menu-name" title={username}>
          {username}
        </div>
        <Menu.Divider />
        <Menu.Item leftSection={<SignOutIcon weight="regular" />} onClick={() => void onSignOut()}>
          Sign out
        </Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}

function signedInName(profile: { preferred_username?: string; name?: string; email?: string } | undefined): string {
  const username = profile?.preferred_username?.trim()
  if (username) return username
  const name = profile?.name?.trim()
  if (name) return name
  const email = profile?.email?.trim()
  if (email) return email
  return 'Account'
}
