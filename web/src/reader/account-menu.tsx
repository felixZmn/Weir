import { useRef, useState } from 'react'
import { Menu } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { useAuth } from 'react-oidc-context'
import { DownloadSimpleIcon, SignOutIcon, UploadSimpleIcon } from '@phosphor-icons/react'
import { api, apiErrorMessage, type OpmlPreview } from '../api/client'
import { useUserManager } from '../auth/provider'
import { signOut } from '../auth/session'
import { AccountPortrait } from './account-portrait'
import { ImportOpmlDialog } from './opml-dialogs'

export function AccountMenu() {
  const auth = useAuth()
  const manager = useUserManager()
  const username = signedInName(auth.user?.profile)
  const fileRef = useRef<HTMLInputElement>(null)
  const [preview, setPreview] = useState<OpmlPreview | null>(null)
  const [importError, setImportError] = useState('')

  async function onSignOut() {
    const metadata = await manager.metadataService.getMetadata()
    await signOut({
      endSessionEndpoint: metadata.end_session_endpoint,
      signoutRedirect: () => manager.signoutRedirect(),
      removeUser: () => manager.removeUser(),
    })
  }

  async function onExport() {
    try {
      const blob = await api.exportOpml()
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = 'weir-subscriptions.opml'
      link.click()
      URL.revokeObjectURL(url)
      notifications.show({ message: 'Subscriptions exported' })
    } catch (err) {
      notifications.show({ color: 'red', message: apiErrorMessage(err) })
    }
  }

  async function onFile(file: File | undefined) {
    if (!file) return
    setPreview(null)
    setImportError('')
    try {
      setPreview(await api.previewOpml(file))
    } catch (err) {
      setImportError(apiErrorMessage(err))
    }
  }

  return (
    <>
      <input
        ref={fileRef}
        type="file"
        accept=".opml,.xml"
        hidden
        onChange={(event) => {
          const file = event.currentTarget.files?.[0]
          event.currentTarget.value = ''
          void onFile(file)
        }}
      />
      <Menu trapFocus position="bottom-end" offset={6}>
        <Menu.Target>
          <button type="button" className="icon-button account-button" aria-label="Account">
            <AccountPortrait profile={auth.user?.profile} />
          </button>
        </Menu.Target>
        <Menu.Dropdown>
          <div className="account-menu-name" title={username}>
            {username}
          </div>
          <Menu.Divider />
          <Menu.Item
            leftSection={<UploadSimpleIcon weight="regular" />}
            onClick={() => fileRef.current?.click()}
          >
            Import OPML
          </Menu.Item>
          <Menu.Item leftSection={<DownloadSimpleIcon weight="regular" />} onClick={() => void onExport()}>
            Export OPML
          </Menu.Item>
          <Menu.Divider />
          <Menu.Item leftSection={<SignOutIcon weight="regular" />} onClick={() => void onSignOut()}>
            Sign out
          </Menu.Item>
        </Menu.Dropdown>
      </Menu>
      <ImportOpmlDialog
        preview={preview}
        error={importError}
        onClose={() => {
          setPreview(null)
          setImportError('')
        }}
      />
    </>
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
