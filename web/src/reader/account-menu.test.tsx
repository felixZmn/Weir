import { MantineProvider } from '@mantine/core'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AccountMenu } from './account-menu'

const auth = vi.hoisted(() => ({
  profile: { sub: 'a', picture: 'https://idp.example/a.png', preferred_username: 'reader-a' } as {
    sub?: string
    picture?: string
    preferred_username?: string
  },
}))

vi.mock('react-oidc-context', () => ({
  useAuth: () => ({ user: { profile: auth.profile } }),
}))

vi.mock('../auth/provider', () => ({
  useUserManager: () => ({
    metadataService: { getMetadata: vi.fn() },
    signoutRedirect: vi.fn(),
    removeUser: vi.fn(),
  }),
}))

function renderMenu() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  function tree(node: ReactNode = <AccountMenu />) {
    return (
      <MantineProvider>
        <QueryClientProvider client={client}>{node}</QueryClientProvider>
      </MantineProvider>
    )
  }
  const view = render(tree())
  return { ...view, rerender: () => view.rerender(tree()) }
}

describe('AccountMenu portrait', () => {
  afterEach(() => {
    cleanup()
  })

  beforeEach(() => {
    auth.profile = { sub: 'a', picture: 'https://idp.example/a.png', preferred_username: 'reader-a' }
    window.matchMedia = vi.fn().mockReturnValue({
      matches: false,
      media: '',
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
      dispatchEvent: () => false,
    })
    class Observer {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
    vi.stubGlobal('ResizeObserver', Observer)
  })

  it('shows the provider portrait inside the account button', () => {
    const { getByRole } = renderMenu()
    const button = getByRole('button', { name: 'Account' })
    const image = button.querySelector('img.account-portrait-image')
    expect(image?.getAttribute('src')).toBe('https://idp.example/a.png')
    expect(button.querySelector('svg')).toBeTruthy()
    fireEvent.load(image!)
    expect(button.querySelector('svg')).toBeNull()
  })

  it('replaces the portrait when the signed-in profile changes', () => {
    const { getByRole, rerender } = renderMenu()
    const button = getByRole('button', { name: 'Account' })
    fireEvent.load(button.querySelector('img')!)

    auth.profile = { sub: 'b', picture: 'https://idp.example/b.png', preferred_username: 'reader-b' }
    rerender()
    const next = getByRole('button', { name: 'Account' }).querySelector('img')
    expect(next?.getAttribute('src')).toBe('https://idp.example/b.png')
    expect(getByRole('button', { name: 'Account' }).innerHTML).not.toContain('https://idp.example/a.png')
  })
})
