import { randomBytes } from 'node:crypto'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig, devices } from '@playwright/test'

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:8080'
const skipServer = process.env.E2E_SKIP_SERVER === '1'

// Use pre-built binary if available (CI), otherwise fall back to go run
const rootDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../')
const serverBinary = fs.existsSync(path.join(rootDir, 'server')) ? './server' : 'go run ./cmd/api'

const secretsKey =
  process.env.OPENCARRITO_SECRETS_KEY || randomBytes(32).toString('base64')

const serverEnv: Record<string, string> = {
  APP_ENV: process.env.APP_ENV || 'development',
  PORT: process.env.PORT || '8080',
  AUTH_DRIVER: process.env.AUTH_DRIVER || 'dev',
  DB_HOST: process.env.DB_HOST || '127.0.0.1',
  DB_PORT: process.env.DB_PORT || '5432',
  DB_DATABASE: process.env.DB_DATABASE || 'opencarrito_test',
  DB_USERNAME: process.env.DB_USERNAME || 'postgres',
  DB_PASSWORD: process.env.DB_PASSWORD || 'toor',
  SESSION_SECRET: process.env.SESSION_SECRET || 'e2e-test-session-secret-32bytes!!',
  CSRF_SECRET: process.env.CSRF_SECRET || 'e2e-test-csrf-secret-32byteslong!',
  MAIL_DRIVER: process.env.MAIL_DRIVER || 'log',
  MULTITENANT: process.env.MULTITENANT || 'true',
  STORAGE_DRIVER: process.env.STORAGE_DRIVER || 'local',
  APP_BASE_URL: process.env.APP_BASE_URL || 'http://localhost:8080',
  OPENCARRITO_SECRETS_KEY: secretsKey,
}

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: 1,
  reporter: process.env.CI ? 'github' : 'list',
  timeout: 30_000,

  use: {
    baseURL: BASE_URL,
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

  webServer: skipServer
    ? undefined
    : {
        command: serverBinary,
        cwd: rootDir,
        url: BASE_URL,
        reuseExistingServer: !process.env.CI,
        timeout: 120_000,
        env: serverEnv,
      },
})
