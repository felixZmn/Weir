import { describe, expect, it } from 'vitest'
import { breakpointFor } from './breakpoints'

describe('breakpoints', () => {
  it('keeps 1280 and 768', () => {
    expect(breakpointFor(1280)).toBe('wide')
    expect(breakpointFor(1400)).toBe('wide')
    expect(breakpointFor(1279)).toBe('medium')
    expect(breakpointFor(768)).toBe('medium')
    expect(breakpointFor(767)).toBe('narrow')
    expect(breakpointFor(320)).toBe('narrow')
  })
})
