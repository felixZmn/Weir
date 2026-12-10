import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ArticleSearch } from './article-search'

afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

describe('ArticleSearch', () => {
  it('debounces query changes and clears to empty', async () => {
    vi.useFakeTimers()
    const onQueryChange = vi.fn()
    render(<ArticleSearch scopeLabel="News" onQueryChange={onQueryChange} />)
    const input = screen.getByRole('searchbox', { name: 'Search articles' })
    expect(input.getAttribute('placeholder')).toBe('Search in News')
    fireEvent.input(input, { target: { value: '  alpha  ' } })
    expect(onQueryChange).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(250)
    expect(onQueryChange).toHaveBeenCalledWith('alpha')
    fireEvent.input(input, { target: { value: '' } })
    await vi.advanceTimersByTimeAsync(250)
    expect(onQueryChange).toHaveBeenLastCalledWith('')
  })

  it('updates placeholder when the scope label changes', () => {
    const { rerender } = render(<ArticleSearch scopeLabel="News" onQueryChange={() => {}} />)
    expect(screen.getByRole('searchbox').getAttribute('placeholder')).toBe('Search in News')
    rerender(<ArticleSearch scopeLabel="Unread" onQueryChange={() => {}} />)
    expect(screen.getByRole('searchbox').getAttribute('placeholder')).toBe('Search in Unread')
  })

  it('focuses on / without inserting, ignores / in other inputs, Escape blurs without clearing', async () => {
    const onQueryChange = vi.fn()
    render(
      <div>
        <input aria-label="Other" />
        <ArticleSearch scopeLabel="All articles" onQueryChange={onQueryChange} />
      </div>,
    )
    const search = screen.getByRole('searchbox', { name: 'Search articles' }) as HTMLInputElement
    const other = screen.getByRole('textbox', { name: 'Other' }) as HTMLInputElement

    other.focus()
    fireEvent.keyDown(other, { key: '/', bubbles: true })
    expect(document.activeElement).toBe(other)

    fireEvent.keyDown(document.body, { key: '/', bubbles: true })
    await waitFor(() => expect(document.activeElement).toBe(search))
    expect(search.value).toBe('')

    fireEvent.input(search, { target: { value: 'keep me' } })
    fireEvent.keyDown(search, { key: 'Escape', bubbles: true })
    expect(document.activeElement).not.toBe(search)
    expect(search.value).toBe('keep me')
  })
})
