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

  test('flujo completo: registro → org → trial → inicio', async ({ page }) => {
    const email = uniqueEmail()

    await registerUser(page, email)
    await createOrg(page, uniqueOrgName('Empresa Test'))

    await expect(page).toHaveURL(/\/$|\/orders|\/catalog/)
  })

  test('org aparece en la interfaz tras completar onboarding', async ({ page }) => {
    const email = uniqueEmail()
    const orgName = uniqueOrgName('Taller Demo')

    await registerUser(page, email)
    await createOrg(page, orgName)

    // The org name should appear somewhere in the sidebar/header
    await expect(page.locator('body')).toContainText(orgName)
  })

  // Test de login incorrecto eliminado: con AUTH_DRIVER=dev no hay contraseñas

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

    await expect(page).toHaveURL(/\/$|\/orders|\/catalog/)
  })

  test('logout via UI redirige a /login', async ({ page }) => {
    const email = uniqueEmail()
    await registerUser(page, email)
    await createOrg(page, uniqueOrgName('Logout UI Test'))

    // Tras el onboarding — usar el menú del usuario para cerrar sesión
    await logoutViaUI(page)

    await expect(page).toHaveURL(/\/login/)
  })
})
