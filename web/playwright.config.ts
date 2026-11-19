import { defineConfig } from '@playwright/test'

const baseURL = process.env.WEIR_BASE_URL || 'http://127.0.0.1:8080'

export default defineConfig({
  testDir: './e2e',
  timeout: 60_000,
  use: { baseURL },
  webServer: {
    command: 'node -e "setInterval(() => {}, 1000)"',
    url: `${baseURL}/healthz`,
    reuseExistingServer: true,
    timeout: 15_000,
  },
})
