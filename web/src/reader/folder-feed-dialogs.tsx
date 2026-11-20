import { useEffect, useState } from 'react'
import { Button, Modal, Select, TextInput } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { api, apiErrorMessage, type Folder, type Subscription } from '../api/client'

export function CreateFolderDialog({
  opened,
  onClose,
  onCreated,
}: {
  opened: boolean
  onClose: () => void
  onCreated: (folder: Folder) => void
}) {
  const [name, setName] = useState('')
  const [error, setError] = useState('')
  async function submit() {
    if (!name.trim()) {
      setError('Enter a name')
      return
    }
    try {
      const folder = await api.createFolder(name.trim())
      notifications.show({ message: 'Folder created' })
      setName('')
      setError('')
      onCreated(folder)
      onClose()
    } catch (err) {
      setError(apiErrorMessage(err))
    }
  }
  return (
    <Modal opened={opened} onClose={onClose} title="Create folder">
      <TextInput label="Name" value={name} onChange={(event) => setName(event.currentTarget.value)} error={error} />
      <Button mt="md" onClick={() => void submit()}>
        Create
      </Button>
    </Modal>
  )
}

export function AddFeedDialog({
  opened,
  onClose,
  folders,
  initialFolderId,
  onAdded,
}: {
  opened: boolean
  onClose: () => void
  folders: Folder[]
  initialFolderId?: string | null
  onAdded: (subscriptionId: string, alreadyFollowed: boolean) => void
}) {
  const [url, setUrl] = useState('')
  const [folderId, setFolderId] = useState<string | null>(initialFolderId ?? null)
  const [error, setError] = useState('')
  useEffect(() => {
    if (opened) setFolderId(initialFolderId ?? null)
  }, [opened, initialFolderId])
  async function submit() {
    try {
      const body: { url: string; folderId?: string } = { url: url.trim() }
      if (folderId) body.folderId = folderId
      const result = await api.createSubscription(body)
      const already = result.status === 200
      notifications.show({
        message: already ? 'This feed is already in your library' : 'Feed added',
      })
      setUrl('')
      setError('')
      onAdded(result.subscription.id, already)
      onClose()
    } catch (err) {
      setError(apiErrorMessage(err))
    }
  }
  return (
    <Modal opened={opened} onClose={onClose} title="Add feed">
      <TextInput label="Feed URL" value={url} onChange={(event) => setUrl(event.currentTarget.value)} error={error} />
      <Select
        mt="sm"
        label="Folder"
        value={folderId}
        onChange={setFolderId}
        data={[{ value: '', label: 'Unfiled' }, ...folders.map((folder) => ({ value: folder.id, label: folder.name }))]}
        clearable
      />
      <Button mt="md" onClick={() => void submit()}>
        Add
      </Button>
    </Modal>
  )
}

export function RenameFolderDialog({
  folder,
  onClose,
  onRenamed,
}: {
  folder: Folder | null
  onClose: () => void
  onRenamed: () => void
}) {
  const [name, setName] = useState(folder?.name ?? '')
  const [error, setError] = useState('')
  async function submit() {
    if (!folder) return
    try {
      await api.renameFolder(folder.id, name.trim())
      notifications.show({ message: 'Folder updated' })
      onRenamed()
      onClose()
    } catch (err) {
      setError(apiErrorMessage(err))
    }
  }
  return (
    <Modal opened={folder != null} onClose={onClose} title="Edit folder">
      <TextInput label="Name" value={name} onChange={(event) => setName(event.currentTarget.value)} error={error} />
      <Button mt="md" mr="sm" variant="default" onClick={onClose}>
        Cancel
      </Button>
      <Button mt="md" onClick={() => void submit()}>
        Save
      </Button>
    </Modal>
  )
}

export function MoveFeedDialog({
  subscriptionId,
  folders,
  onClose,
  onMoved,
}: {
  subscriptionId: string | null
  folders: Folder[]
  onClose: () => void
  onMoved: () => void
}) {
  const [folderId, setFolderId] = useState<string | null>(null)
  async function submit(next: string | null) {
    if (!subscriptionId) return
    await api.moveSubscription(subscriptionId, next)
    notifications.show({ message: 'Feed moved' })
    onMoved()
    onClose()
  }
  return (
    <Modal opened={subscriptionId != null} onClose={onClose} title="Move feed">
      <Select
        label="Folder"
        value={folderId}
        onChange={setFolderId}
        data={folders.map((folder) => ({ value: folder.id, label: folder.name }))}
      />
      <Button mt="md" mr="sm" onClick={() => void submit(folderId)}>
        Move
      </Button>
      <Button mt="md" variant="default" onClick={() => void submit(null)}>
        Unfiled
      </Button>
      <Button mt="md" ml="sm" variant="default" onClick={onClose}>
        Cancel
      </Button>
    </Modal>
  )
}

export function EditFeedDialog({
  subscription,
  folders,
  onClose,
  onSaved,
}: {
  subscription: Subscription | null
  folders: Folder[]
  onClose: () => void
  onSaved: (subscription: Subscription) => void
}) {
  const [name, setName] = useState(subscription?.title ?? '')
  const [url, setUrl] = useState(subscription?.url ?? '')
  const [website, setWebsite] = useState(subscription?.website ?? '')
  const [folderId, setFolderId] = useState(subscription?.folderId ?? '')
  const [error, setError] = useState('')
  async function submit() {
    if (!subscription) return
    try {
      const updated = await api.patchSubscription(subscription.id, {
        title: name.trim(),
        url: url.trim(),
        website: website.trim(),
        folderId: folderId ? folderId : null,
      })
      notifications.show({ message: 'Feed updated' })
      onSaved(updated)
      onClose()
    } catch (err) {
      setError(apiErrorMessage(err))
    }
  }
  return (
    <Modal opened={subscription != null} onClose={onClose} title="Edit feed">
      <TextInput
        label="Name"
        description="Leave empty to use the address"
        value={name}
        onChange={(event) => setName(event.currentTarget.value)}
      />
      <TextInput mt="sm" label="Feed address" value={url} onChange={(event) => setUrl(event.currentTarget.value)} />
      <TextInput mt="sm" label="Site address" value={website} onChange={(event) => setWebsite(event.currentTarget.value)} />
      <Select
        mt="sm"
        label="Folder"
        value={folderId}
        onChange={(value) => setFolderId(value ?? '')}
        data={[{ value: '', label: 'Unfiled' }, ...folders.map((folder) => ({ value: folder.id, label: folder.name }))]}
      />
      {error ? <p role="alert">{error}</p> : null}
      <Button mt="md" mr="sm" variant="default" onClick={onClose}>
        Cancel
      </Button>
      <Button mt="md" onClick={() => void submit()}>
        Save
      </Button>
    </Modal>
  )
}

export function ConfirmDialog({
  opened,
  title,
  body,
  confirmLabel,
  onClose,
  onConfirm,
}: {
  opened: boolean
  title: string
  body: string
  confirmLabel: string
  onClose: () => void
  onConfirm: () => Promise<void>
}) {
  return (
    <Modal opened={opened} onClose={onClose} title={title}>
      <p>{body}</p>
      <Button variant="default" mr="sm" onClick={onClose}>
        Cancel
      </Button>
      <Button
        color="red"
        onClick={() => {
          void onConfirm()
        }}
      >
        {confirmLabel}
      </Button>
    </Modal>
  )
}
