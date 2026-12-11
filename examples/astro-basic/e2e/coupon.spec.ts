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

test.describe('cupones', () => {
  test('Compra con cupón: Resumen, pedido y detalle en el panel', async ({ page }) => {
    const code = `E2E${Date.now().toString(36).toUpperCase()}`

    // El comerciante crea un cupón del 10 % desde el panel.
    await loginPanel(page)
    await page.goto(`${API_URL}/coupons/new`)
    await page.getByLabel('Código').fill(code.toLowerCase())
    await page.getByLabel('Porcentaje (1 a 100)').fill('10')
    await page.getByRole('button', { name: 'Crear cupón' }).click()
    await expect(page.getByRole('row').filter({ hasText: code })).toContainText('Activo')

    // El comprador lo aplica en el Resumen del widget.
    await page.goto('/')
    await addProduct(page, 'Cuaderno de lino')
    await openCart(page)
    await continueFromCart(page)
    await fillDetails(page, { method: 'delivery' })
    const root = shadow(page)
    await expect(root.locator('h2.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    const payButton = root.getByRole('button', { name: /^Pagar / })
    await expect(payButton).toBeVisible()
    const before = await payButton.innerText()

    await root.getByRole('button', { name: '¿Tienes un cupón?' }).click()
    await root.getByLabel('Código de cupón').fill('NOEXISTE')
    await root.getByRole('button', { name: 'Aplicar' }).click()
    await expect(root.getByText('El cupón no es válido o ya no está disponible')).toBeVisible()
    await expect(payButton).toHaveText(before)

    await root.getByLabel('Código de cupón').fill(code.toLowerCase())
    await root.getByRole('button', { name: 'Aplicar' }).click()
    await expect(root.getByText(`Descuento (${code})`)).toBeVisible()
    await expect(payButton).not.toHaveText(before)

    await pay(page)
    await page.getByRole('button', { name: 'Aprobar' }).click()
    await expect(root.getByText('¡Gracias por tu compra!')).toBeVisible({ timeout: 30_000 })
    const orderText = await root.getByText(/Pedido N\.º \d+/).innerText()
    const orderNumber = orderText.match(/\d+/)?.[0]
    expect(orderNumber).toBeTruthy()

    // El detalle del pedido en el panel muestra el descuento.
    await loginPanel(page)
    await page.goto(`${API_URL}/orders?mode=test`)
    await page.getByRole('link', { name: String(orderNumber), exact: true }).click()
    await expect(page.getByText(`Descuento (${code})`)).toBeVisible()
    await expect(page.getByText(/^−\$/).first()).toBeVisible()

    // El cupón cuenta el uso de prueba aparte.
    await page.goto(`${API_URL}/coupons`)
    await expect(page.getByRole('row').filter({ hasText: code })).toContainText('1 en modo de prueba')
  })
})
