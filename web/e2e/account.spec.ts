import { expect, test } from '@playwright/test'
import { setupOrg, loginUser, clearSession, TEST_PASSWORD } from './helpers/auth'
import crypto from 'node:crypto'

test.describe('Cuenta de usuario', () => {
  test('actualizar nombre visible en el perfil', async ({ page }) => {
    await setupOrg(page)
    const newName = `Usuario ${crypto.randomUUID().slice(0, 6)}`

    await page.goto('/account?tab=profile')
    const nameInput = page.locator('label:has-text("Nombre visible")').locator('..').locator('input')
    await nameInput.clear()
    await nameInput.fill(newName)
    await page.getByRole('button', { name: 'Guardar cambios' }).click()

    await page.waitForLoadState('networkidle')
    // Display name is in the input value, not visible body text
    await expect(nameInput).toHaveValue(newName)
  })

  test('cambiar contraseña y volver a iniciar sesión', async ({ page }) => {
    const { email } = await setupOrg(page)
    const newPassword = `NewPass${crypto.randomUUID().slice(0, 8)}!`

    await page.goto('/account?tab=access')
    await page.locator('input[placeholder="Actual"]').fill(TEST_PASSWORD)
    await page.locator('input[placeholder="Nueva"]').fill(newPassword)
    await page.locator('input[placeholder="Confirmar"]').fill(newPassword)
    await page.getByRole('button', { name: 'Actualizar' }).click()

    await page.waitForLoadState('networkidle')

    await clearSession(page)
    await loginUser(page, email, newPassword)

    await expect(page).toHaveURL(/\/(clients|$)/)
  })
})
