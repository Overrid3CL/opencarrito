import { expect, test } from '@playwright/test'
import { setupOrg } from './helpers/auth'
import { uniqueOrgName } from './helpers/auth'
import crypto from 'node:crypto'

test.describe('Configuración', () => {
  test('actualizar nombre de organización', async ({ page }) => {
    await setupOrg(page)
    const newName = uniqueOrgName('Org Editada')

    await page.goto('/settings/general')
    const nameInput = page.getByLabel(/nombre del espacio/i)
    await nameInput.clear()
    await nameInput.fill(newName)
    await page.getByRole('button', { name: 'Guardar cambios' }).click()

    await page.waitForLoadState('networkidle')
    // After save, verify the updated name is in the input value
    await expect(nameInput).toHaveValue(newName)
  })

  test('crear impuesto — aparece en la lista', async ({ page }) => {
    await setupOrg(page)
    const taxName = `Tax-${crypto.randomUUID().slice(0, 6)}`

    await page.goto('/settings/taxes')

    const newTaxForm = page.locator('form:has(input[placeholder="Tax"])')
    await newTaxForm.locator('input[name="name"]').fill(taxName)
    await newTaxForm.locator('input[name="percent"]').fill('21')
    await newTaxForm.getByRole('button', { name: /agregar/i }).click()
    await page.waitForLoadState('networkidle')

    // Tax name appears in a saved row input (saved rows have no placeholder attribute)
    await expect(page.locator('input[name="name"]:not([placeholder])').last()).toHaveValue(taxName)
  })

  // Escenario «Activar la opción en la tienda» de la factura.
  test('la tienda no ofrece factura por defecto; activarla se guarda y se mantiene al volver', async ({ page }) => {
    await setupOrg(page)

    await page.goto('/settings/store')
    const option = page.getByRole('checkbox', { name: 'Ofrecer factura en el checkout' })
    await expect(option).not.toBeChecked()

    await option.check()
    await page.getByRole('button', { name: 'Guardar', exact: true }).click()
    await page.waitForLoadState('networkidle')

    await page.goto('/settings/store')
    await expect(page.getByRole('checkbox', { name: 'Ofrecer factura en el checkout' })).toBeChecked()

    // Y se puede volver a apagar.
    await page.getByRole('checkbox', { name: 'Ofrecer factura en el checkout' }).uncheck()
    await page.getByRole('button', { name: 'Guardar', exact: true }).click()
    await page.waitForLoadState('networkidle')
    await page.goto('/settings/store')
    await expect(page.getByRole('checkbox', { name: 'Ofrecer factura en el checkout' })).not.toBeChecked()
  })
})
