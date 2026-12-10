import { createHash } from 'node:crypto'
import { spawnSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const exampleDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const rootDir = path.resolve(exampleDir, '../..')
const API_URL = process.env.E2E_API_URL || 'http://127.0.0.1:8080'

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
  ...(process.env.OPENCARRITO_SECRETS_KEY
    ? { OPENCARRITO_SECRETS_KEY: process.env.OPENCARRITO_SECRETS_KEY }
    : {}),
}

function run(command: string, args: string[], cwd = rootDir) {
  const result = spawnSync(command, args, {
    cwd,
    env: { ...process.env, ...serverEnv },
    encoding: 'utf8',
    stdio: 'inherit',
  })
  if (result.status !== 0) {
    throw new Error(`falló ${command} ${args.join(' ')}`)
  }
}

export default async function globalSetup() {
  run('go', ['run', './cmd/migrate'])
  run('go', [
    'run',
    './cmd/seed-shop-demo',
    `--env-file=${path.join(exampleDir, '.env')}`,
    `--api-url=${API_URL}`,
  ])
  run('bun', ['run', 'build'], exampleDir)

  const envBody = fs.readFileSync(path.join(exampleDir, '.env'), 'utf8')
  const hash = createHash('sha256').update(envBody).digest('hex').slice(0, 12)
  console.log(`[e2e-shop] seed listo (env fingerprint=${hash})`)
}
