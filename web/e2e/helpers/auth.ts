import crypto from 'node:crypto'
import type { Page } from '@playwright/test'

let _counter = 0
function shortId(): string {
  return `${Date.now()}${++_counter}`
}

export function uniqueEmail(): string {
  return `e2e+${crypto.randomUUID()}@test.local`
}

export function uniqueOrgName(prefix = 'Org E2E'): string {
  return `${prefix} ${shortId()}`
}

export const TEST_PASSWORD = 'test1234'

export async function registerUser(page: Page, email: string, password = TEST_PASSWORD) {
  await page.goto('/register')
  await page.fill('#email', email)
  await page.fill('#password', password)
  await page.click('button[type="submit"]')
  await page.waitForLoadState('networkidle')
}

export async function loginUser(page: Page, email: string, password = TEST_PASSWORD) {
  await page.goto('/login')
  await page.fill('#email', email)
  await page.fill('#password', password)
  await page.click('button[type="submit"]')
}

export async function createOrg(page: Page, orgName: string) {
  await page.waitForURL('**/onboarding/organization')
  await page.fill('input[name="name"]', orgName)
  await page.click('button[type="submit"]')
  await page.waitForURL('**/clients**')
}

/** Simulates logout by clearing session cookies (equivalent to session invalidation). */
export async function clearSession(page: Page) {
  await page.context().clearCookies()
  // Navigate to a blank page to prevent Inertia from reacting to cookie removal
  await page.goto('about:blank')
}

export async function setupOrg(page: Page): Promise<{ email: string; orgName: string }> {
  const email = uniqueEmail()
  const orgName = uniqueOrgName()
  await registerUser(page, email)
  await createOrg(page, orgName)
  return { email, orgName }
}

/** Logout via the sidebar user dropdown UI (requires a page with the main sidebar). */
export async function logoutViaUI(page: Page) {
  // Ensure we're on a page with the sidebar
  await page.waitForLoadState('networkidle')

  // Click the user menu trigger (DropdownMenuTrigger wrapping the sidebar footer button)
  // The trigger has aria-haspopup="menu" when it's a Radix DropdownMenu trigger
  const trigger = page.locator('[aria-haspopup="menu"]').last()
  await trigger.waitFor({ state: 'visible', timeout: 5000 })
  await trigger.click()

  // Wait for the Radix dropdown content portal to appear
  const logoutItem = page.locator('[role="menuitem"]:has-text("Cerrar sesión")')
  await logoutItem.waitFor({ state: 'visible', timeout: 5000 })
  await logoutItem.click()

  await page.waitForURL(/\/login/, { timeout: 10000 })
}
