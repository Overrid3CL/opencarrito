import { expect, test } from '@playwright/test'
import { addProduct, continueFromCart, loginPanel, openCart, shadow } from './helpers'

const API_URL = process.env.E2E_API_URL || 'http://127.0.0.1:8080'

/** Deja la tienda de la demo con costo fijo y sin zonas, como la dejan los demás specs. */
async function restoreFlat(page: import('@playwright/test').Page) {
  await loginPanel(page)
  await page.goto(`${API_URL}/settings/shipping`)
  await page.getByLabel(/^Costo fijo para todo Chile/).check()
  const save = page.getByRole('button', { name: 'Guardar modo' })
  if (await save.isEnabled()) await save.click()
  await page.waitForLoadState('networkidle')
  for (;;) {
    const remove = page.getByRole('button', { name: 'Eliminar', exact: true }).first()
    if (!(await remove.count())) break
    await remove.click()
    await page.getByRole('button', { name: 'Eliminar zona' }).click()
    await page.waitForLoadState('networkidle')
  }
}

test.describe('despacho por zonas', () => {
  test.afterAll(async ({ browser }) => {
    const page = await browser.newPage()
    await restoreFlat(page)
    await page.close()
  })

  test('El Resumen cobra la tarifa de la zona y una comuna sin zona vuelve a Datos', async ({ page }) => {
    // El comerciante crea una zona solo para Providencia y activa el modo por zonas.
    await loginPanel(page)
    await page.goto(`${API_URL}/settings/shipping/zones/new`)
    await page.getByLabel('Nombre').fill('Providencia')
    await page.getByRole('group', { name: 'Metropolitana de Santiago' }).getByLabel('Algunas comunas').check()
    await page.getByLabel('Providencia', { exact: true }).check()
    await page.getByLabel('Hasta (gramos)').fill('500')
    await page.getByLabel('Precio').fill('1990')
    await page.getByRole('button', { name: 'Agregar tarifa' }).click()
    await page.locator('#rate-max-1').fill('2000')
    await page.locator('#rate-price-1').fill('3490')
    await page.getByRole('button', { name: 'Crear zona' }).click()
    await expect(page.getByRole('row').filter({ hasText: 'Providencia' })).toContainText('hasta 500 g $1.990')
    await page.getByLabel(/^Por zonas/).check()
    await page.getByRole('button', { name: 'Guardar modo' }).click()
    await expect(page.getByRole('button', { name: 'Guardar modo' })).toBeDisabled()

    // El comprador elige una comuna sin zona: vuelve a Datos con el motivo.
    await page.goto('/')
    await addProduct(page, 'Cuaderno de lino')
    await openCart(page)
    await continueFromCart(page)
    const root = shadow(page)
    await expect(root.locator('h2.oc-step-title', { hasText: 'Datos' })).toBeVisible()
    await expect(root.getByText('Despacho a domicilio (se calcula según tu comuna)')).toBeVisible()
    await root.getByLabel('Correo').fill('comprador@ejemplo.cl')
    await root.getByLabel('Nombre').fill('Comprador Demo')
    await root.getByLabel('Dirección').fill('Av. Pajaritos 123')
    await root.getByLabel('Región').selectOption('RM')
    await expect(root.getByLabel('Comuna', { exact: true })).toBeEnabled()
    await root.getByLabel('Comuna', { exact: true }).selectOption('Maipú')
    await root.getByRole('button', { name: 'Continuar' }).click()
    await expect(root.getByText('No hacemos despacho a esta comuna')).toBeVisible()
    await expect(root.locator('h2.oc-step-title', { hasText: 'Datos' })).toBeVisible()

    // Con una comuna de la zona, el Resumen cobra la tarifa del tramo de 450 g.
    await root.getByLabel('Comuna', { exact: true }).selectOption('Providencia')
    await root.getByRole('button', { name: 'Continuar' }).click()
    await expect(root.locator('h2.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    await expect(root.getByText('$1.990', { exact: true })).toBeVisible()
    await expect(root.getByRole('button', { name: /^Pagar / })).toBeVisible()
  })
})
