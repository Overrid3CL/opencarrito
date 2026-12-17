import { expect, test } from '@playwright/test'
import {
  addProduct,
  continueFromCart,
  fillDetails,
  loginPanel,
  openCart,
  pay,
  shadow,
} from './helpers'

const API_URL = process.env.E2E_API_URL || 'http://127.0.0.1:8080'

async function setInvoiceOption(page: import('@playwright/test').Page, on: boolean) {
  await loginPanel(page)
  await page.goto(`${API_URL}/settings/store`)
  const option = page.getByRole('checkbox', { name: 'Ofrecer factura en el checkout' })
  if (on) await option.check()
  else await option.uncheck()
  await page.getByRole('button', { name: 'Guardar', exact: true }).click()
  await page.waitForLoadState('networkidle')
}

/** Espera el `POST /orders` del widget y devuelve su cuerpo. */
function orderRequest(page: import('@playwright/test').Page) {
  return page
    .waitForRequest(
      (request) => request.method() === 'POST' && new URL(request.url()).pathname === '/api/public/v1/orders',
    )
    .then((request) => request.postDataJSON() as Record<string, unknown>)
}

test.describe('factura', () => {
  test('Compra eligiendo Factura: datos en el detalle del pedido y filtro en la lista', async ({ page }) => {
    await setInvoiceOption(page, true)

    await page.goto('/')
    await addProduct(page, 'Cuaderno de lino')
    await openCart(page)
    await continueFromCart(page)
    const root = shadow(page)
    await expect(root.locator('h2.oc-step-title', { hasText: 'Datos' })).toBeVisible()
    await root.getByLabel('Correo').fill('comprador@ejemplo.cl')
    await root.getByLabel('Nombre').fill('Comprador Demo')
    const pickup = root.getByLabel(/Retiro en tienda/)
    if (await pickup.count()) await pickup.check()

    const documentType = root.getByRole('group', { name: 'Tipo de documento' })
    await expect(documentType.getByRole('radio', { name: 'Boleta' })).toBeChecked()
    await documentType.getByRole('radio', { name: 'Factura' }).check()
    // Con campos vacíos no avanza y el foco va al primer campo inválido.
    await root.getByRole('button', { name: 'Continuar' }).click()
    await expect(root.getByLabel('Razón social')).toBeFocused()

    await root.getByLabel('Razón social').fill('Comercial Andes SpA')
    await root.getByLabel('RUT de la empresa').fill('76.543.210-3')
    await root.getByLabel('Giro').fill('Venta al por menor')
    const invoice = root.getByRole('group', { name: 'Datos de factura' })
    await invoice.getByLabel('Dirección').fill('Av. Apoquindo 4500')
    await invoice.getByLabel('Región').selectOption('RM')
    await expect(invoice.getByLabel('Comuna')).toBeEnabled()
    await invoice.getByLabel('Comuna').selectOption('Providencia')
    await root.getByRole('button', { name: 'Continuar' }).click()

    await expect(root.locator('h2.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    const sent = orderRequest(page)
    await pay(page)
    expect((await sent).invoice).toMatchObject({ business_name: 'Comercial Andes SpA', rut: '76543210-3' })
    await page.getByRole('button', { name: 'Aprobar' }).click()
    await expect(root.getByText('¡Gracias por tu compra!')).toBeVisible({ timeout: 30_000 })
    const orderNumber = (await root.getByText(/Pedido N\.º \d+/).innerText()).match(/\d+/)?.[0]
    expect(orderNumber).toBeTruthy()

    // El comerciante ve los datos en el detalle y filtra la lista.
    await loginPanel(page)
    await page.goto(`${API_URL}/orders?mode=test`)
    await page.getByRole('link', { name: String(orderNumber), exact: true }).click()
    const card = page.getByRole('region', { name: 'Datos de factura' })
    await expect(card).toContainText('Comercial Andes SpA')
    await expect(card).toContainText('76.543.210-3')
    await expect(card).toContainText('Venta al por menor')
    await expect(card).toContainText('Av. Apoquindo 4500')
    await expect(card).toContainText('Providencia')

    await page.goto(`${API_URL}/orders?mode=test&invoice=1`)
    await expect(page.getByRole('link', { name: String(orderNumber), exact: true })).toBeVisible()

    await setInvoiceOption(page, false)
  })

  test('Compra con Boleta: el pedido no lleva datos de factura', async ({ page }) => {
    await setInvoiceOption(page, true)

    await page.goto('/')
    await addProduct(page, 'Cuaderno de lino')
    await openCart(page)
    await continueFromCart(page)
    const root = shadow(page)
    await expect(
      root.getByRole('group', { name: 'Tipo de documento' }).getByRole('radio', { name: 'Boleta' }),
    ).toBeChecked()
    await fillDetails(page, { method: 'pickup' })

    await expect(root.locator('h2.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    const sent = orderRequest(page)
    await pay(page)
    expect(await sent).not.toHaveProperty('invoice')
    await page.getByRole('button', { name: 'Aprobar' }).click()
    await expect(root.getByText('¡Gracias por tu compra!')).toBeVisible({ timeout: 30_000 })
    const orderNumber = (await root.getByText(/Pedido N\.º \d+/).innerText()).match(/\d+/)?.[0]
    expect(orderNumber).toBeTruthy()

    await loginPanel(page)
    await page.goto(`${API_URL}/orders?mode=test`)
    await page.getByRole('link', { name: String(orderNumber), exact: true }).click()
    await expect(page.getByRole('heading', { name: 'Entrega' })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Datos de factura' })).toHaveCount(0)

    await setInvoiceOption(page, false)
  })
})
