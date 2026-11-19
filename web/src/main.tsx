import { MantineProvider } from '@mantine/core'
import { setNonce } from 'get-nonce'
import { Notifications } from '@mantine/notifications'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { Gate } from './auth/gate'
import { WeirAuth } from './auth/provider'
import { Shell } from './reader/shell'
import { theme } from './theme'
import '@mantine/core/styles.css'
import '@mantine/notifications/styles.css'
import './reader/shell.css'

const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
})

const initialNonce = document.querySelector('meta[name="csp-nonce"]')?.getAttribute('content') || ''
if (initialNonce) setNonce(initialNonce)

function styleNonce() {
  const value = document.querySelector('meta[name="csp-nonce"]')?.getAttribute('content') || initialNonce
  if (value) setNonce(value)
  return value
}

function App() {
  return (
    <MantineProvider theme={theme} forceColorScheme="light" getStyleNonce={styleNonce}>
      <Notifications />
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <WeirAuth>
            <Gate>
              <Shell />
            </Gate>
          </WeirAuth>
        </BrowserRouter>
      </QueryClientProvider>
    </MantineProvider>
  )
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
