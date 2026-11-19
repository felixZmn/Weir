import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ArticlePane } from './article-pane'

describe('article pane', () => {
  it('prompts and does not patch when nothing is selected', () => {
    const onChange = vi.fn()
    render(<ArticlePane article={null} onChange={onChange} />)
    expect(screen.getByText(/choose an article/i)).toBeTruthy()
    expect(onChange).not.toHaveBeenCalled()
  })
})
