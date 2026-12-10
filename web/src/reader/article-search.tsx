import { useEffect, useRef, useState, type FormEvent } from 'react'

const DEBOUNCE_MS = 250

export function ArticleSearch({
  scopeLabel,
  onQueryChange,
}: {
  scopeLabel: string
  onQueryChange: (effectiveQ: string) => void
}) {
  const [value, setValue] = useState('')
  const inputRef = useRef<HTMLInputElement>(null)
  const onQueryChangeRef = useRef(onQueryChange)
  onQueryChangeRef.current = onQueryChange

  useEffect(() => {
    const trimmed = value.trim()
    const timer = window.setTimeout(() => {
      onQueryChangeRef.current(trimmed)
    }, DEBOUNCE_MS)
    return () => window.clearTimeout(timer)
  }, [value])

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      const target = event.target
      if (isEditableTarget(target)) {
        if (event.key === 'Escape' && target === inputRef.current) {
          event.preventDefault()
          inputRef.current?.blur()
        }
        return
      }
      if (event.key === '/') {
        event.preventDefault()
        inputRef.current?.focus()
      }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [])

  function onInput(event: FormEvent<HTMLInputElement>) {
    setValue(event.currentTarget.value)
  }

  const placeholder = `Search in ${scopeLabel}`

  return (
    <input
      ref={inputRef}
      type="text"
      className="article-search"
      role="searchbox"
      value={value}
      onInput={onInput}
      onKeyDown={(event) => {
        if (event.key === 'Escape') {
          event.preventDefault()
          event.currentTarget.blur()
        }
      }}
      placeholder={placeholder}
      aria-label="Search articles"
      autoComplete="off"
      spellCheck={false}
    />
  )
}

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  if (target.isContentEditable) return true
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT'
}
