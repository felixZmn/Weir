import { createTheme } from '@mantine/core'

const terracotta = [
  '#f8ebe6',
  '#f0d2c6',
  '#e4b39f',
  '#d89479',
  '#cc7b5b',
  '#c4654a',
  '#b85a40',
  '#a44d36',
  '#8c412e',
  '#6e3324',
] as const

export const theme = createTheme({
  primaryColor: 'terracotta',
  primaryShade: 5,
  colors: { terracotta: [...terracotta] },
  white: '#ffffff',
  black: '#2c2a26',
  fontFamily: 'ui-sans-serif, system-ui, "Segoe UI", sans-serif',
  headings: { fontFamily: 'ui-sans-serif, system-ui, "Segoe UI", sans-serif' },
  defaultRadius: 8,
  other: {
    ivory: '#f6f1e7',
    cardShadow: '0 1px 2px rgba(44, 42, 38, 0.08)',
  },
  components: {
    Modal: { defaultProps: { radius: 8, shadow: 'xs' } },
    Drawer: { defaultProps: { radius: 8, shadow: 'xs' } },
    Menu: { defaultProps: { shadow: 'xs', radius: 8 } },
    Tooltip: { defaultProps: { radius: 8 } },
    Paper: { defaultProps: { radius: 8 } },
  },
})
