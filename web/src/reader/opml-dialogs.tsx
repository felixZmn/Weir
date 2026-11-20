import { useEffect, useState } from 'react'
import { Button, Group, Modal } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { useQueryClient } from '@tanstack/react-query'
import { api, apiErrorMessage, type OpmlPreview } from '../api/client'

export function ImportOpmlDialog({
  preview,
  error,
  onClose,
}: {
  preview: OpmlPreview | null
  error: string
  onClose: () => void
}) {
  const client = useQueryClient()
  const [busy, setBusy] = useState(false)
  const [confirmError, setConfirmError] = useState('')
  useEffect(() => {
    setConfirmError('')
    setBusy(false)
  }, [preview, error])
  const opened = preview != null || error !== ''
  const shownError = friendlyImportError(confirmError || error)
  async function confirm() {
    if (!preview || busy) return
    setBusy(true)
    setConfirmError('')
    try {
      const result = await api.importOpml(preview.plan)
      notifications.show({ message: `Imported ${result.feedsAdded} feeds` })
      void client.invalidateQueries({ queryKey: ['folders'] })
      void client.invalidateQueries({ queryKey: ['subscriptions'] })
      onClose()
    } catch (err) {
      setConfirmError(apiErrorMessage(err))
      void client.invalidateQueries({ queryKey: ['folders'] })
      void client.invalidateQueries({ queryKey: ['subscriptions'] })
    } finally {
      setBusy(false)
    }
  }
  const folders = preview?.plan.folders ?? []
  return (
    <Modal opened={opened} onClose={busy ? () => undefined : onClose} title="Import OPML" size="md">
      {shownError ? (
        <p className="opml-error" role="alert">
          {shownError}
        </p>
      ) : null}
      {preview ? (
        <>
          <p className="opml-lead">This adds to your library. Feeds you already follow stay as they are.</p>
          <div className="opml-stats">
            <Stat value={preview.feedsToAdd} label="Feeds to add" />
            <Stat value={preview.feedsAlreadyFollowed} label="Already followed" />
            <Stat value={preview.foldersToCreate} label="New folders" />
            <Stat value={preview.outlinesSkipped} label="Skipped" />
          </div>
          {folders.length > 0 && folders.length <= 8 ? <p className="opml-folders">{folders.join(', ')}</p> : null}
          <Group justify="flex-end" mt="lg">
            <Button variant="default" onClick={onClose} disabled={busy}>
              Cancel
            </Button>
            <Button onClick={() => void confirm()} loading={busy}>
              Import
            </Button>
          </Group>
        </>
      ) : null}
    </Modal>
  )
}

function Stat({ value, label }: { value: number; label: string }) {
  return (
    <div className="opml-stat">
      <strong>{value}</strong>
      <span>{label}</span>
    </div>
  )
}

function friendlyImportError(message: string): string {
  if (/upstream request timeout/i.test(message)) {
    return 'The import took too long, so nothing was added. Try again.'
  }
  return message
}
