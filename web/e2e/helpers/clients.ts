import crypto from 'node:crypto'
import type { Page } from '@playwright/test'

export function uniqueClientName(prefix = 'Cliente E2E'): string {
  return `${prefix} ${crypto.randomUUID().slice(0, 8)}`
}

/** Creates a client and returns the client ID extracted from the list page link. */
export async function createClient(page: Page, name: string): Promise<string> {
  await page.goto('/clients/create')
  await page.getByLabel(/nombre/i).first().fill(name)
  // Primary contact requires at least phone or email
  await page.getByLabel(/teléfono/i).first().fill('+56912345678')
  await page.getByRole('button', { name: 'Crear cliente' }).click()
  // Create redirects to /clients list; extract ID from the link for this client
  await page.waitForURL('**/clients')
  const link = page.locator(`a[href^="/clients/"]:has-text("${name}")`)
  const href = await link.first().getAttribute('href')
  return href!.split('/clients/')[1]
}
