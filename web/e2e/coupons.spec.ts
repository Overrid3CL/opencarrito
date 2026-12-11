import { expect, test } from '@playwright/test'
import { createOrg, registerUser, uniqueEmail, uniqueOrgName } from './helpers/auth'

test.describe('Cupones', () => {
  test('Crear un cupón, verlo en la lista, deshabilitarlo y ver errores por campo', async ({ page }) => {
    await registerUser(page, uniqueEmail())
    await createOrg(page, uniqueOrgName('Tienda Cupones'))

    await page.getByRole('link', { name: 'Cupones', exact: true }).click()
    await expect(page).toHaveURL(/\/coupons$/)
    await expect(page.locator('body')).toContainText('Aún no tienes cupones')

    await page.getByRole('link', { name: 'Nuevo cupón' }).click()
    await expect(page).toHaveURL(/\/coupons\/new$/)

    // Porcentaje fuera de rango: el servidor marca el campo.
    await page.getByLabel('Código').fill('verano10')
    await page.getByLabel('Porcentaje (1 a 100)').fill('150')
    await page.getByRole('button', { name: 'Crear cupón' }).click()
    await expect(page.getByRole('alert').filter({ hasText: 'porcentaje' })).toBeVisible()

    await page.getByLabel('Porcentaje (1 a 100)').fill('10')
    await page.getByLabel('Usos máximos (opcional)').fill('100')
    await page.getByRole('button', { name: 'Crear cupón' }).click()

    await expect(page).toHaveURL(/\/coupons$/)
    const row = page.getByRole('row').filter({ hasText: 'VERANO10' })
    await expect(row).toContainText('10 %')
    await expect(row).toContainText('0 de 100')
    await expect(row).toContainText('Activo')

    await row.getByRole('button', { name: 'Deshabilitar' }).click()
    await expect(row).toContainText('Deshabilitado')
    await expect(row.getByRole('button', { name: 'Habilitar' })).toBeVisible()

    // Código repetido.
    await page.getByRole('link', { name: 'Nuevo cupón' }).click()
    await page.getByLabel('Código').fill('VERANO10')
    await page.getByLabel('Porcentaje (1 a 100)').fill('5')
    await page.getByRole('button', { name: 'Crear cupón' }).click()
    await expect(page.getByRole('alert').filter({ hasText: 'Ya existe un cupón con ese código' })).toBeVisible()
  })
})
