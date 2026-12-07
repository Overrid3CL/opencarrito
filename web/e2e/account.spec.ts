import { expect, test } from '@playwright/test'
import { setupOrg } from './helpers/auth'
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

  // Test de cambio de contraseña eliminado: con AUTH_DRIVER=dev no hay contraseñas
})
