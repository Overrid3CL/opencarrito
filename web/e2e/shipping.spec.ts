import { expect, test } from '@playwright/test'
import { createOrg, registerUser, uniqueEmail, uniqueOrgName } from './helpers/auth'

test.describe('Despacho por zonas', () => {
  test('Crear dos zonas, activar el modo por zonas e intentar repetir una comuna', async ({ page }) => {
    await registerUser(page, uniqueEmail())
    await createOrg(page, uniqueOrgName('Tienda Despacho'))

    await page.goto('/settings/shipping')
    await expect(page.getByRole('heading', { name: 'Despacho', exact: true })).toBeVisible()
    await expect(page.locator('body')).toContainText('Aún no tienes zonas')

    // Sin zonas no se puede activar el modo por zonas.
    await page.getByLabel(/^Por zonas/).check()
    await page.getByRole('button', { name: 'Guardar modo' }).click()
    await expect(page.getByRole('alert').filter({ hasText: 'Crea al menos una zona' })).toBeVisible()

    // Zona 1: Santiago, toda la Región Metropolitana, dos tramos.
    await page.getByRole('link', { name: 'Nueva zona' }).click()
    await expect(page).toHaveURL(/\/settings\/shipping\/zones\/new$/)
    await page.getByLabel('Nombre').fill('Santiago')
    await page
      .getByRole('group', { name: 'Metropolitana de Santiago' })
      .getByLabel('Toda la región')
      .check()
    await page.getByLabel('Hasta (gramos)').fill('1000')
    await page.getByLabel('Precio').fill('2990')
    await page.getByRole('button', { name: 'Agregar tarifa' }).click()
    await page.locator('#rate-max-1').fill('5000')
    await page.locator('#rate-price-1').fill('4990')
    await page.getByRole('button', { name: 'Crear zona' }).click()
    await expect(page).toHaveURL(/\/settings\/shipping$/)
    const santiago = page.getByRole('row').filter({ hasText: 'Santiago' })
    await expect(santiago).toContainText('Metropolitana de Santiago (toda la región)')
    await expect(santiago).toContainText('hasta 1 kg $2.990 · hasta 5 kg $4.990')

    // Zona 2: Valparaíso, algunas comunas, un tramo sin límite.
    await page.getByRole('link', { name: 'Nueva zona' }).click()
    await page.getByLabel('Nombre').fill('Costa')
    await page.getByRole('group', { name: 'Valparaíso' }).getByLabel('Algunas comunas').check()
    await page.getByLabel('Viña del Mar').check()
    await page.getByLabel('Hasta (gramos)').fill('')
    await page.getByLabel('Sin límite de peso').check()
    await page.getByLabel('Precio').fill('7990')
    await page.getByRole('button', { name: 'Crear zona' }).click()
    const costa = page.getByRole('row').filter({ hasText: 'Costa' })
    await expect(costa).toContainText('1 comuna de Valparaíso')
    await expect(costa).toContainText('sin límite $7.990')

    // Repetir una comuna ya usada: el error nombra la zona que la tiene.
    await page.getByRole('link', { name: 'Nueva zona' }).click()
    await page.getByLabel('Nombre').fill('Repetida')
    await page.getByRole('group', { name: 'Valparaíso' }).getByLabel('Algunas comunas').check()
    await page.getByLabel('Viña del Mar').check()
    await page.getByLabel('Hasta (gramos)').fill('1000')
    await page.getByLabel('Precio').fill('100')
    await page.getByRole('button', { name: 'Crear zona' }).click()
    await expect(page.getByRole('alert').filter({ hasText: 'Viña del Mar ya está en la zona Costa.' })).toBeVisible()
    await expect(page).toHaveURL(/\/settings\/shipping\/zones\/new$/)

    // Activar el modo por zonas ahora sí funciona.
    await page.goto('/settings/shipping')
    await page.getByLabel(/^Por zonas/).check()
    await page.getByRole('button', { name: 'Guardar modo' }).click()
    await expect(page.getByLabel(/^Por zonas/)).toBeChecked()
    await expect(page.getByRole('button', { name: 'Guardar modo' })).toBeDisabled()

    // Con el modo por zonas no se deja eliminar la última zona.
    await costa.getByRole('button', { name: 'Eliminar' }).click()
    await page.getByRole('button', { name: 'Eliminar zona' }).click()
    await expect(page.getByRole('row').filter({ hasText: 'Costa' })).toHaveCount(0)
    await page.getByRole('row').filter({ hasText: 'Santiago' }).getByRole('button', { name: 'Eliminar' }).click()
    await page.getByRole('button', { name: 'Eliminar zona' }).click()
    await expect(page.getByRole('alert').filter({ hasText: 'No puedes eliminar la última zona' })).toBeVisible()
  })
})
