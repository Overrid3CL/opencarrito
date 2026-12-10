import { randomBytes } from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig, devices } from '@playwright/test'

const rootDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..')
const exampleDir = path.dirname(fileURLToPath(import.meta.url))
const SHOP_URL = process.env.E2E_SHOP_URL || 'http://127.0.0.1:4321'
const API_URL = process.env.E2E_API_URL || 'http://127.0.0.1:8080'

const secretsKey =
  process.env.OPENCARRITO_SECRETS_KEY || randomBytes(32).toString('base64')
process.env.OPENCARRITO_SECRETS_KEY = secretsKey

const serverEnv: Record<string, string> = {
  APP_ENV: process.env.APP_ENV || 'development',
  PORT: process.env.PORT || '8080',
  AUTH_DRIVER: 'dev',
  DB_HOST: process.env.DB_HOST || '127.0.0.1',
  DB_PORT: process.env.DB_PORT || '5432',
  DB_DATABASE: process.env.DB_DATABASE || 'opencarrito_test',
  DB_USERNAME: process.env.DB_USERNAME || 'postgres',
  DB_PASSWORD: process.env.DB_PASSWORD || 'toor',
  SESSION_SECRET: process.env.SESSION_SECRET || 'e2e-shop-session-secret-32bytes!',
  CSRF_SECRET: process.env.CSRF_SECRET || 'e2e-shop-csrf-secret-32byteslong!',
  MAIL_DRIVER: 'log',
  JOBS_ENABLED: 'true',
  MULTITENANT: 'true',
  STORAGE_DRIVER: 'local',
  APP_BASE_URL: API_URL,
  PUBLIC_API_RATE_LIMIT_PER_MIN: '1000',
  PUBLIC_ORDER_RATE_LIMIT_PER_MIN: '1000',
  OPENCARRITO_SECRETS_KEY: secretsKey,
}

const serverBinary = fs.existsSync(path.join(rootDir, 'server'))
  ? './server'
  : 'go run ./cmd/api'

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: 1,
  reporter: process.env.CI ? 'github' : 'list',
  timeout: 90_000,
  globalSetup: './e2e/global-setup.ts',

  use: {
    baseURL: SHOP_URL,
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },

  projects: [
    {
      name: 'chromium',
      use: {
        ...devices['Desktop Chrome'],
        launchOptions: {
          executablePath: process.env.PLAYWRIGHT_EXECUTABLE_PATH,
          args: ['--no-sandbox', '--disable-setuid-sandbox'],
        },
      },
    },
  ],

  webServer: [
    {
      command: serverBinary,
      cwd: rootDir,
      url: `${API_URL}/login`,
      reuseExistingServer: !process.env.CI,
      timeout: 180_000,
      env: serverEnv,
    },
    {
      // Playwright arranca webServer antes de globalSetup; este comando hace
      // migrate + seed + build y luego preview (ver e2e/serve-preview.mjs).
      command: 'bun ./e2e/serve-preview.mjs',
      cwd: exampleDir,
      url: SHOP_URL,
      reuseExistingServer: !process.env.CI,
      timeout: 300_000,
      env: {
        ...serverEnv,
        E2E_API_URL: API_URL,
      },
    },
  ],
})
