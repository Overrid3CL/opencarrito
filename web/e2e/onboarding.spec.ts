import { expect, test } from '@playwright/test'
import {
  clearSession,
  createOrg,
  loginUser,
  logoutViaUI,
  registerUser,
  uniqueEmail,
  uniqueOrgName,
} from './helpers/auth'

test.describe('Onboarding — registro + org + trial', () => {
  test('registro nuevo usuario llega al formulario de org', async ({ page }) => {
    const email = uniqueEmail()
    await registerUser(page, email)
    await expect(page).toHaveURL(/\/onboarding\/organization/)
    await expect(page.locator('h1, h2').first()).toContainText('espacio de trabajo')
  })

  test('flujo completo: registro → org → trial → /clients', async ({ page }) => {
    const email = uniqueEmail()

    await registerUser(page, email)
    await createOrg(page, uniqueOrgName('Empresa Test'))

    await expect(page).toHaveURL(/\/clients/)
  })

  test('org aparece en la interfaz tras completar onboarding', async ({ page }) => {
    const email = uniqueEmail()
    const orgName = uniqueOrgName('Taller Demo')

    await registerUser(page, email)
    await createOrg(page, orgName)

    // The org name should appear somewhere in the sidebar/header
    await expect(page.locator('body')).toContainText(orgName)
  })

  test('login incorrecto muestra error', async ({ page }) => {
    await page.goto('/login')
    await page.fill('#email', 'noexiste@test.local')
    await page.fill('#password', 'wrongpassword')
    await page.click('button[type="submit"]')

    await expect(page.locator('body')).toContainText(/[Cc]orreo|contraseña|credenciales|incorrectos/)
  })

  test('usuario sin sesión en / es redirigido a /login', async ({ page }) => {
    const email = uniqueEmail()

    await registerUser(page, email)
    await createOrg(page, uniqueOrgName('Session Test'))

    // Clear cookies simulates logout/session expiry
    await clearSession(page)
    await page.goto('/')

    await expect(page).toHaveURL(/\/login/)
  })

  test('login con cuenta existente que ya tiene org va al dashboard', async ({ page }) => {
    const email = uniqueEmail()

    await registerUser(page, email)
    await createOrg(page, uniqueOrgName('Org Re-login'))

    await clearSession(page)
    await loginUser(page, email)

    await expect(page).toHaveURL(/\/(clients|$)/)
  })

  test('logout via UI redirige a /login', async ({ page }) => {
    const email = uniqueEmail()
    await registerUser(page, email)
    await createOrg(page, uniqueOrgName('Logout UI Test'))

    // Now on /clients — use the sidebar user menu to logout
    await logoutViaUI(page)

    await expect(page).toHaveURL(/\/login/)
  })
})
