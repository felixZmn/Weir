import { useEffect, useState } from 'react'

export type Breakpoint = 'wide' | 'medium' | 'narrow'

export function breakpointFor(width: number): Breakpoint {
  if (width >= 1280) return 'wide'
  if (width >= 768) return 'medium'
  return 'narrow'
}

export function useBreakpoint(): Breakpoint {
  const [width, setWidth] = useState(() => (typeof window === 'undefined' ? 1280 : window.innerWidth))
  useEffect(() => {
    const onResize = () => setWidth(window.innerWidth)
    window.addEventListener('resize', onResize)
    const observer = new ResizeObserver(onResize)
    observer.observe(document.documentElement)
    return () => {
      window.removeEventListener('resize', onResize)
      observer.disconnect()
    }
  }, [])
  return breakpointFor(width)
}
