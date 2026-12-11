import { expect, test } from '@playwright/test'
import {
  addProduct,
  continueFromCart,
  fillDetails,
  loginPanel,
  openCart,
  pay,
  shadow,
  waitForWidget,
} from './helpers'

const API_URL = process.env.E2E_API_URL || 'http://127.0.0.1:8080'

test.describe('tienda de ejemplo', () => {
  test('Compra aprobada', async ({ page }) => {
    await page.goto('/')
    await addProduct(page, 'Cuaderno de lino')
    await openCart(page)

    await shadow(page)
      .getByRole('button', { name: 'Aumentar cantidad de Cuaderno de lino' })
      .click()
    await expect(shadow(page).locator('.oc-qty')).toHaveText('2')

    const quoteRequests: string[] = []
    page.on('request', (req) => {
      if (req.method() === 'POST' && req.url().includes('/api/public/v1/quotes')) {
        quoteRequests.push(req.url())
      }
    })

    await continueFromCart(page)
    await fillDetails(page, { method: 'delivery' })
    await expect(shadow(page).locator('.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    await expect(shadow(page).getByRole('button', { name: /^Pagar / })).toBeVisible()
    expect(quoteRequests.length).toBeGreaterThan(0)
    await pay(page)

    await page.getByRole('button', { name: 'Aprobar' }).click()
    await expect(shadow(page).getByText('¡Gracias por tu compra!')).toBeVisible({
      timeout: 30_000,
    })
    const orderText = await shadow(page).getByText(/Pedido N\.º \d+/).innerText()
    const orderNumber = orderText.match(/\d+/)?.[0]
    expect(orderNumber).toBeTruthy()

    await expect(page.locator('.opencarrito-items-count')).toHaveText('0')

    await loginPanel(page)
    await page.goto(`${API_URL}/orders?mode=test`)
    const orderRow = page
      .getByRole('row')
      .filter({ has: page.getByRole('link', { name: String(orderNumber), exact: true }) })
    await expect(orderRow).toBeVisible()
    await expect(orderRow).toContainText('Pagado')
  })


  test('Rechazo y reintento', async ({ page }) => {
    await page.goto('/')
    await addProduct(page, 'Lápiz de carbón')
    await openCart(page)
    await continueFromCart(page)
    await fillDetails(page, { method: 'delivery' })
    await pay(page)

    await page.getByRole('button', { name: 'Rechazar' }).click()
    await expect(shadow(page).getByText('El pago no se completó')).toBeVisible({
      timeout: 30_000,
    })
    await expect(page.locator('.opencarrito-items-count')).not.toHaveText('0')

    await shadow(page).getByRole('button', { name: 'Intentar de nuevo' }).click()
    await expect(shadow(page).locator('.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    await pay(page)
    await page.getByRole('button', { name: 'Aprobar' }).click()
    await expect(shadow(page).getByText('¡Gracias por tu compra!')).toBeVisible({
      timeout: 30_000,
    })
    const orderText = await shadow(page).getByText(/Pedido N\.º \d+/).innerText()
    const orderNumber = orderText.match(/\d+/)?.[0]
    expect(orderNumber).toBeTruthy()

    await loginPanel(page)
    await page.goto(`${API_URL}/orders?mode=test`)
    await page.getByRole('link', { name: String(orderNumber), exact: true }).click()
    await expect(page.locator('body')).toContainText('Intento 1')
    await expect(page.locator('body')).toContainText('Intento 2')
  })

  test('Precio manipulado', async ({ page }) => {
    await page.goto('/')
    await waitForWidget(page)
    await page.evaluate(() => {
      const button = document.querySelector<HTMLButtonElement>(
        '.opencarrito-add-item[data-item-id="cuaderno-lino"]',
      )
      if (button) button.setAttribute('data-item-price', '1')
    })
    await addProduct(page, 'Cuaderno de lino')
    await openCart(page)
    await continueFromCart(page)
    await fillDetails(page, { method: 'delivery' })

    // Escenario «Precio local distinto del catálogo»: el Resumen usa el
    // catálogo del servidor sin pasar por «Los precios cambiaron».
    await expect(shadow(page).locator('.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    await expect(shadow(page).getByText('Los precios cambiaron')).toHaveCount(0)
    // Catálogo: 8990 + despacho 3990 = 12980
    await expect(shadow(page).getByRole('button', { name: 'Pagar $12.980' })).toBeVisible()
    await pay(page)

    await page.getByRole('button', { name: 'Aprobar' }).click()
    await expect(shadow(page).getByText('¡Gracias por tu compra!')).toBeVisible({
      timeout: 30_000,
    })
    const orderText = await shadow(page).getByText(/Pedido N\.º \d+/).innerText()
    const orderNumber = orderText.match(/\d+/)?.[0]
    expect(orderNumber).toBeTruthy()

    await loginPanel(page)
    await page.goto(`${API_URL}/orders?mode=test`)
    await page.getByRole('link', { name: String(orderNumber), exact: true }).click()
    await expect(page.locator('body')).toContainText('$12.980')
  })

  test('Botón inventado', async ({ page }) => {
    await page.goto('/')
    await waitForWidget(page)
    await page.evaluate(() => {
      const button = document.createElement('button')
      button.className = 'opencarrito-add-item'
      button.setAttribute('data-item-id', 'producto-fantasma')
      button.setAttribute('data-item-name', 'Producto fantasma')
      button.setAttribute('data-item-price', '1000')
      button.textContent = 'Inventado'
      document.body.appendChild(button)
    })
    await page.getByRole('button', { name: 'Inventado' }).click()
    await openCart(page)
    await continueFromCart(page)

    const paymentRequests: string[] = []
    page.on('request', (req) => {
      if (req.url().includes('/payments')) paymentRequests.push(req.url())
    })
    const quoteResponsePromise = page.waitForResponse(
      (res) =>
        res.request().method() === 'POST' &&
        res.url().includes('/api/public/v1/quotes'),
    )

    await fillDetails(page, { method: 'delivery' })

    const quoteResponse = await quoteResponsePromise
    expect(quoteResponse.status()).toBe(422)
    const body = (await quoteResponse.json()) as { error?: { code?: string } }
    expect(body.error?.code).toBe('cart_invalid')
    expect(paymentRequests).toEqual([])

    // Escenario «El carrito no se puede vender»: cart_invalid en cotización.
    await expect(shadow(page).getByText('Ya no está disponible')).toBeVisible()
    await expect(shadow(page).getByRole('button', { name: 'Actualizar carrito' })).toBeVisible()
    await expect(shadow(page).getByRole('button', { name: /^Pagar / })).toHaveCount(0)
  })
})


test.describe('opciones de producto', () => {
  test('Compra con opciones elegidas en el carrito', async ({ page }) => {
    await page.goto('/')
    await addProduct(page, 'Bolso de lona')
    await openCart(page)

    const root = shadow(page)
    await root.getByLabel('Tamaño').selectOption('Grande')
    await root.getByLabel('Color').selectOption('Grafito')
    // 14990 + 3000 + 1000
    await expect(root.locator('[data-oc-subtotal]')).toHaveText('$18.990')

    await continueFromCart(page)
    await fillDetails(page, { method: 'delivery' })
    await expect(root.locator('.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    await expect(root.getByText('Tamaño: Grande · Color: Grafito')).toBeVisible()
    // 18990 + despacho 3990
    await expect(root.getByRole('button', { name: 'Pagar $22.980' })).toBeVisible()
    await pay(page)

    await page.getByRole('button', { name: 'Aprobar' }).click()
    await expect(root.getByText('¡Gracias por tu compra!')).toBeVisible({ timeout: 30_000 })
    const orderText = await root.getByText(/Pedido N\.º \d+/).innerText()
    const orderNumber = orderText.match(/\d+/)?.[0]
    expect(orderNumber).toBeTruthy()

    await loginPanel(page)
    await page.goto(`${API_URL}/orders?mode=test`)
    await page.getByRole('link', { name: String(orderNumber), exact: true }).click()
    await expect(page.locator('body')).toContainText('Tamaño: Grande · Color: Grafito')
    await expect(page.locator('body')).toContainText('$18.990')
  })

  test('Continuar no avanza con una opción sin elegir', async ({ page }) => {
    await page.goto('/')
    await addProduct(page, 'Bolso de lona')
    await openCart(page)

    const root = shadow(page)
    await root.getByLabel('Tamaño').selectOption('Chico')
    await continueFromCart(page)

    await expect(root.getByText('Elige las opciones de cada producto')).toBeVisible()
    await expect(root.getByLabel('Color')).toBeFocused()
    await expect(root.getByRole('dialog', { name: 'Carrito de compras' })).toBeVisible()
    await expect(root.locator('h2.oc-step-title', { hasText: 'Datos' })).toHaveCount(0)

    await root.getByLabel('Color').selectOption('Natural')
    await continueFromCart(page)
    await expect(root.locator('h2.oc-step-title', { hasText: 'Datos' })).toBeVisible()
  })
})
