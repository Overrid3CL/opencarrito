import { expect, test } from '@playwright/test'
import { setupOrg } from './helpers/auth'
import { createClient, uniqueClientName } from './helpers/clients'

test.describe('Clientes', () => {
  test('crear cliente — happy path', async ({ page }) => {
    await setupOrg(page)
    const name = uniqueClientName('Empresa Test')

    await page.goto('/clients/create')
    await page.getByLabel(/nombre/i).first().fill(name)
    await page.getByLabel(/teléfono/i).first().fill('+56912345678')
    await page.getByRole('button', { name: 'Crear cliente' }).click()

    // Create redirects to the clients list; verify client appears there
    await expect(page).toHaveURL(/\/clients$/)
    await expect(page.locator('body')).toContainText(name)
  })

  test('listar clientes muestra el cliente creado', async ({ page }) => {
    await setupOrg(page)
    const name = uniqueClientName('Lista Test')
    await createClient(page, name)

    await page.goto('/clients')

    await expect(page.locator('body')).toContainText(name)
  })

  test('editar cliente — cambio de nombre reflejado', async ({ page }) => {
    await setupOrg(page)
    const original = uniqueClientName('Original')
    const clientId = await createClient(page, original)

    await page.goto(`/clients/${clientId}/edit`)
    const nameInput = page.getByLabel(/nombre/i).first()
    await nameInput.clear()
    const updated = uniqueClientName('Editado')
    await nameInput.fill(updated)
    await page.getByRole('button', { name: 'Guardar cambios' }).click()

    await expect(page).toHaveURL(/\/clients\/(?!create)[^/]+$/)
    await expect(page.locator('body')).toContainText(updated)
  })

  test('archivar y restaurar cliente', async ({ page }) => {
    await setupOrg(page)
    const name = uniqueClientName('Archivo Test')
    const clientId = await createClient(page, name)

    await page.goto(`/clients/${clientId}`)

    // Open "Acciones" dropdown and archive
    await page.getByRole('button', { name: 'Acciones', exact: true }).click()
    await page.getByRole('menuitem', { name: 'Archivar cliente' }).click()
    await page.getByRole('dialog').getByRole('button', { name: 'Archivar' }).click()

    await page.waitForLoadState('networkidle')
    // Banner "Este cliente está archivado" confirms archived state
    await expect(page.locator('body')).toContainText(/está archivado/i)

    // Restore
    await page.getByRole('button', { name: 'Restaurar' }).click()
    await page.waitForLoadState('networkidle')
    // Banner disappears and Restaurar button is gone when active
    await expect(page.locator('body')).not.toContainText(/está archivado/i)
    await expect(page.getByRole('button', { name: 'Restaurar' })).not.toBeVisible()
  })
})
