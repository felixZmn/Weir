import { useEffect, useRef, useState } from 'react'
import { UserIcon } from '@phosphor-icons/react'

export type PortraitProfile = {
  sub?: string
  iss?: string
  picture?: unknown
}

const DATA_IMAGE = /^data:image\//i

export function portraitSrc(profile: PortraitProfile | null | undefined): string | undefined {
  const picture = profile?.picture
  if (typeof picture !== 'string') return undefined
  const trimmed = picture.trim()
  if (!trimmed) return undefined
  if (DATA_IMAGE.test(trimmed)) return trimmed

  const resolved = parseAbsolute(trimmed) ?? resolveRelative(trimmed, profile?.iss)
  if (!resolved || (resolved.protocol !== 'http:' && resolved.protocol !== 'https:')) return undefined
  return resolved.href
}

export function AccountPortrait({ profile }: { profile?: PortraitProfile | null }) {
  const src = portraitSrc(profile)
  return <PortraitFace key={`${profile?.sub ?? ''}\0${src ?? ''}`} src={src} />
}

function PortraitFace({ src }: { src: string | undefined }) {
  const [failed, setFailed] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const imageRef = useRef<HTMLImageElement>(null)

  useEffect(() => {
    const img = imageRef.current
    if (!img) return
    if (img.complete && img.naturalWidth > 0) setLoaded(true)
    else if (img.complete && img.naturalWidth === 0) setFailed(true)
  }, [src])

  const state = !src || failed ? 'fallback' : loaded ? 'image' : 'loading'
  return (
    <span className="account-portrait" data-portrait-state={state}>
      {state !== 'image' && <UserIcon weight="regular" aria-hidden />}
      {src && !failed && (
        <img
          ref={imageRef}
          className="account-portrait-image"
          src={src}
          alt=""
          aria-hidden="true"
          referrerPolicy="no-referrer"
          onLoad={() => setLoaded(true)}
          onError={() => setFailed(true)}
        />
      )}
    </span>
  )
}

function parseAbsolute(value: string): URL | undefined {
  if (!/^[a-z][a-z\d+\-.]*:/i.test(value)) return undefined
  try {
    return new URL(value)
  } catch {
    return undefined
  }
}

function resolveRelative(picture: string, iss: unknown): URL | undefined {
  const base = issuerBase(iss)
  if (base === 'malformed') return undefined
  try {
    return new URL(picture, base ?? `${window.location.origin}/`)
  } catch {
    return undefined
  }
}

function issuerBase(iss: unknown): string | 'malformed' | undefined {
  if (iss == null) return undefined
  if (typeof iss !== 'string') return 'malformed'
  const trimmed = iss.trim()
  if (!trimmed) return undefined
  try {
    const url = new URL(trimmed)
    if (url.protocol !== 'http:' && url.protocol !== 'https:') return 'malformed'
    if (!url.pathname.endsWith('/')) url.pathname = `${url.pathname}/`
    return url.href
  } catch {
    return 'malformed'
  }
}
