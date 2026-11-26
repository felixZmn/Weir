import { useState } from 'react'
import { Menu } from '@mantine/core'
import { useQueryClient } from '@tanstack/react-query'
import { notifications } from '@mantine/notifications'
import { DotsThreeIcon, FolderIcon, FolderOpenIcon, FolderPlusIcon, ListBulletsIcon, PlusIcon, RssIcon, StarIcon } from '@phosphor-icons/react'
import { api, apiErrorMessage, type Folder, type Subscription } from '../api/client'
import { feedLabel } from '../lib/feed-label'
import { readExpanded, writeExpanded } from '../lib/presentation'
import type { Selection, SmartView } from '../lib/selection'
import { FeedIcon } from './feed-icon'
import { AddFeedDialog, ConfirmDialog, CreateFolderDialog, EditFeedDialog, MoveFeedDialog, RenameFolderDialog } from './folder-feed-dialogs'

const smartViews: { id: SmartView; label: string; icon: typeof RssIcon }[] = [
  { id: 'all', label: 'All articles', icon: ListBulletsIcon },
  { id: 'unread', label: 'Unread', icon: RssIcon },
  { id: 'starred', label: 'Starred', icon: StarIcon },
]

export function SmartViews({
  selection,
  onSmartView,
  rail = false,
}: {
  selection: Selection
  onSmartView: (view: SmartView) => void
  rail?: boolean
}) {
  return (
    <nav aria-label="Smart views" className={rail ? 'rail' : undefined}>
      {smartViews.map((view) => {
        const Icon = view.icon
        const current = !selection.feed && !selection.folder && selection.view === view.id
        return (
          <button
            key={view.id}
            type="button"
            className="tree-button"
            aria-current={current ? 'page' : undefined}
            aria-label={view.label}
            onClick={() => onSmartView(view.id)}
          >
            <Icon weight="regular" />
            {rail ? null : ` ${view.label}`}
          </button>
        )
      })}
    </nav>
  )
}

export function LibraryNav({
  selection,
  folders,
  subscriptions,
  onSmartView,
  onSelectFeed,
  onSelectFolder,
  onFeedAddressChanged,
}: {
  selection: Selection
  folders: Folder[]
  subscriptions: Subscription[]
  onSmartView: (view: SmartView) => void
  onSelectFeed: (id: string) => void
  onSelectFolder: (id: string) => void
  onFeedAddressChanged: (id: string) => void
}) {
  const client = useQueryClient()
  const [createFolder, setCreateFolder] = useState(false)
  const [addFeed, setAddFeed] = useState<string | null | false>(false)
  const [rename, setRename] = useState<Folder | null>(null)
  const [editFeed, setEditFeed] = useState<Subscription | null>(null)
  const [move, setMove] = useState<string | null>(null)
  const [deleteFolder, setDeleteFolder] = useState<Folder | null>(null)
  const [unsubscribe, setUnsubscribe] = useState<Subscription | null>(null)
  const [expandedVersion, setExpandedVersion] = useState(0)
  const folderIds = folders.map((folder) => folder.id)
  const expanded = readExpanded(folderIds)
  void expandedVersion

  function refresh() {
    void client.invalidateQueries({ queryKey: ['folders'] })
    void client.invalidateQueries({ queryKey: ['subscriptions'] })
    void client.invalidateQueries({ queryKey: ['articles'] })
    void client.invalidateQueries({ queryKey: ['article'] })
  }

  function toggle(id: string) {
    const next = expanded.includes(id) ? expanded.filter((item) => item !== id) : [...expanded, id]
    writeExpanded(next)
    setExpandedVersion((value) => value + 1)
  }

  const labeled = subscriptions
    .map((subscription) => ({ subscription, label: feedLabel(subscription, subscriptions) }))
    .sort((a, b) => a.label.localeCompare(b.label))
  const orderedFolders = [...folders].sort((a, b) => a.name.localeCompare(b.name))
  const unfiled = labeled.filter((item) => !item.subscription.folderId)

  return (
    <div className="nav-block">
      <div className="nav-scroll">
      <SmartViews selection={selection} onSmartView={onSmartView} />
      {orderedFolders.length === 0 ? (
        <section>
          <h2>Feeds</h2>
          {labeled.map((item) => (
            <FeedRow
              key={item.subscription.id}
              label={item.label}
              feedName={item.subscription.feedName}
              iconHash={item.subscription.iconHash}
              selected={selection.feed === item.subscription.id}
              onSelect={() => onSelectFeed(item.subscription.id)}
              onEdit={() => setEditFeed(item.subscription)}
              onMove={() => setMove(item.subscription.id)}
              onUnsubscribe={() => setUnsubscribe(item.subscription)}
            />
          ))}
        </section>
      ) : (
        <>
          {orderedFolders.map((folder) => {
            const open = expanded.includes(folder.id)
            return (
              <section key={folder.id}>
                <div className="tree-row">
                  <button
                    type="button"
                    className="icon-button folder-toggle"
                    aria-expanded={open}
                    aria-label={`${open ? 'Collapse' : 'Expand'} ${folder.name}`}
                    onClick={() => toggle(folder.id)}
                  >
                    {open ? <FolderOpenIcon weight="regular" /> : <FolderIcon weight="regular" />}
                  </button>
                  <button
                    type="button"
                    className="grow folder-name"
                    aria-current={selection.folder === folder.id ? 'page' : undefined}
                    title={folder.name}
                    onClick={() => onSelectFolder(folder.id)}
                  >
                    <span className="name-line">{folder.name}</span>
                  </button>
                  <FolderMenu
                    onAdd={() => setAddFeed(folder.id)}
                    onEdit={() => setRename(folder)}
                    onDelete={() => setDeleteFolder(folder)}
                  />
                </div>
                {open &&
                  labeled
                    .filter((item) => item.subscription.folderId === folder.id)
                    .map((item) => (
                      <FeedRow
                        key={item.subscription.id}
                        nested
                        label={item.label}
                        feedName={item.subscription.feedName}
                        iconHash={item.subscription.iconHash}
                        selected={selection.feed === item.subscription.id}
                        onSelect={() => onSelectFeed(item.subscription.id)}
                        onEdit={() => setEditFeed(item.subscription)}
                        onMove={() => setMove(item.subscription.id)}
                        onUnsubscribe={() => setUnsubscribe(item.subscription)}
                      />
                    ))}
              </section>
            )
          })}
          {unfiled.length > 0 && (
            <section>
              <h2>Unfiled</h2>
              {unfiled.map((item) => (
                <FeedRow
                  key={item.subscription.id}
                  label={item.label}
                  feedName={item.subscription.feedName}
                  iconHash={item.subscription.iconHash}
                  selected={selection.feed === item.subscription.id}
                  onSelect={() => onSelectFeed(item.subscription.id)}
                  onEdit={() => setEditFeed(item.subscription)}
                  onMove={() => setMove(item.subscription.id)}
                  onUnsubscribe={() => setUnsubscribe(item.subscription)}
                />
              ))}
            </section>
          )}
        </>
      )}
      </div>
      <div className="nav-actions">
        <button type="button" className="icon-button" aria-label="Create folder" title="Create folder" onClick={() => setCreateFolder(true)}>
          <FolderPlusIcon weight="regular" aria-hidden />
        </button>
        <button type="button" className="icon-button" aria-label="Add feed" title="Add feed" onClick={() => setAddFeed(null)}>
          <PlusIcon weight="regular" aria-hidden />
        </button>
      </div>
      <CreateFolderDialog opened={createFolder} onClose={() => setCreateFolder(false)} onCreated={refresh} />
      <AddFeedDialog
        opened={addFeed !== false}
        onClose={() => setAddFeed(false)}
        folders={folders}
        initialFolderId={typeof addFeed === 'string' ? addFeed : null}
        onAdded={(id) => {
          onSelectFeed(id)
          refresh()
        }}
      />
      <RenameFolderDialog key={rename?.id ?? 'rename'} folder={rename} onClose={() => setRename(null)} onRenamed={refresh} />
      <EditFeedDialog
        key={editFeed?.id ?? 'edit-feed'}
        subscription={editFeed}
        folders={folders}
        onClose={() => setEditFeed(null)}
        onSaved={(updated) => {
          const previous = editFeed?.feedName
          refresh()
          if (previous && updated.feedName !== previous) onFeedAddressChanged(updated.id)
        }}
      />
      <MoveFeedDialog subscriptionId={move} folders={folders} onClose={() => setMove(null)} onMoved={refresh} />
      <ConfirmDialog
        opened={deleteFolder != null}
        title="Delete folder"
        body="Feeds in this folder stay in your library and become unfiled."
        confirmLabel="Delete"
        onClose={() => setDeleteFolder(null)}
        onConfirm={async () => {
          if (!deleteFolder) return
          try {
            const selected = selection.folder === deleteFolder.id
            await api.deleteFolder(deleteFolder.id)
            notifications.show({ message: 'Folder deleted' })
            if (selected) onSmartView('all')
            refresh()
          } catch (err) {
            notifications.show({ color: 'red', message: apiErrorMessage(err) })
          } finally {
            setDeleteFolder(null)
          }
        }}
      />
      <ConfirmDialog
        opened={unsubscribe != null}
        title="Unsubscribe"
        body={unsubscribe ? `Unsubscribe from ${feedLabel(unsubscribe, subscriptions)}?` : ''}
        confirmLabel="Unsubscribe"
        onClose={() => setUnsubscribe(null)}
        onConfirm={async () => {
          if (!unsubscribe) return
          try {
            const selected = selection.feed === unsubscribe.id
            await api.deleteSubscription(unsubscribe.id)
            notifications.show({ message: 'Unsubscribed' })
            if (selected) onSmartView('all')
            refresh()
          } catch (err) {
            notifications.show({ color: 'red', message: apiErrorMessage(err) })
          } finally {
            setUnsubscribe(null)
          }
        }}
      />
    </div>
  )
}

function FolderMenu({ onAdd, onEdit, onDelete }: { onAdd: () => void; onEdit: () => void; onDelete: () => void }) {
  return (
    <Menu trapFocus>
      <Menu.Target>
        <button type="button" className="icon-button" aria-label="Folder actions" onClick={(event) => event.stopPropagation()}>
          <DotsThreeIcon weight="regular" />
        </button>
      </Menu.Target>
      <Menu.Dropdown>
        <Menu.Item onClick={onAdd}>Add feed</Menu.Item>
        <Menu.Item onClick={onEdit}>Edit</Menu.Item>
        <Menu.Item onClick={onDelete}>Delete</Menu.Item>
      </Menu.Dropdown>
    </Menu>
  )
}

function FeedRow({
  label,
  feedName,
  iconHash,
  selected,
  nested = false,
  onSelect,
  onEdit,
  onMove,
  onUnsubscribe,
}: {
  label: string
  feedName: string
  iconHash?: string
  selected: boolean
  nested?: boolean
  onSelect: () => void
  onEdit: () => void
  onMove: () => void
  onUnsubscribe: () => void
}) {
  return (
    <div className={nested ? 'tree-row nested' : 'tree-row'}>
      <button type="button" className="grow" aria-current={selected ? 'page' : undefined} title={label} onClick={onSelect}>
        <FeedIcon feedName={feedName} iconHash={iconHash} /> <span className="name-line">{label}</span>
      </button>
      <Menu trapFocus>
        <Menu.Target>
          <button type="button" className="icon-button" aria-label={`Feed actions ${label}`}>
            <DotsThreeIcon weight="regular" />
          </button>
        </Menu.Target>
        <Menu.Dropdown>
          <Menu.Item onClick={onEdit}>Edit</Menu.Item>
          <Menu.Item onClick={onMove}>Move</Menu.Item>
          <Menu.Item onClick={onUnsubscribe}>Unsubscribe</Menu.Item>
        </Menu.Dropdown>
      </Menu>
    </div>
  )
}
