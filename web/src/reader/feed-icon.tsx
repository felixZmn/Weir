import { useEffect, useState } from 'react'
import { RssIcon } from '@phosphor-icons/react'
import { api } from '../api/client'

const blobs = new Map<string, string>()

function key(feedName: string, iconHash: string) {
  return `${feedName}\0${iconHash}`
}

export function FeedIcon({ feedName, iconHash }: { feedName: string; iconHash?: string }) {
  const cached = iconHash ? blobs.get(key(feedName, iconHash)) : undefined
  const [src, setSrc] = useState<string | undefined>(cached)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    if (!iconHash) return
    const id = key(feedName, iconHash)
    const hit = blobs.get(id)
    if (hit) {
      setSrc(hit)
      setFailed(false)
      return
    }
    let cancel = false
    api
      .feedIcon(feedName)
      .then((blob) => {
        const url = URL.createObjectURL(blob)
        blobs.set(id, url)
        if (!cancel) {
          setSrc(url)
          setFailed(false)
        }
      })
      .catch(() => {
        if (!cancel) setFailed(true)
      })
    return () => {
      cancel = true
    }
  }, [feedName, iconHash])

  if (!iconHash || failed || !src) return <RssIcon weight="regular" aria-hidden />
  return <img className="feed-icon" alt="" aria-hidden src={src} />
}
