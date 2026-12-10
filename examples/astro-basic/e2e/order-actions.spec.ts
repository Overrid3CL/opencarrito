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

async function buyApproved(page: import('@playwright/test').Page, product: string) {
  await page.goto('/')
  await addProduct(page, product)
  await openCart(page)
  await continueFromCart(page)
  await fillDetails(page, { method: 'delivery' })
  await pay(page)
  await page.getByRole('button', { name: 'Aprobar' }).click()
  await expect(shadow(page).getByText('¡Gracias por tu compra!')).toBeVisible({
    timeout: 30_000,
  })
  const orderText = await shadow(page).getByText(/Pedido N\.º \d+/).innerText()
  const orderNumber = orderText.match(/\d+/)?.[0]
  expect(orderNumber).toBeTruthy()
  return String(orderNumber)
}

test.describe('acciones de pedido', () => {
  test('marca como despachado con seguimiento y cancela otro', async ({ page }) => {
    const fulfilledNumber = await buyApproved(page, 'Cuaderno de lino')

    await loginPanel(page)
    await page.goto(`${API_URL}/orders?mode=test`)
    await page.getByRole('link', { name: fulfilledNumber, exact: true }).click()

    await page.getByRole('button', { name: 'Marcar como despachado' }).click()
    await page.getByLabel('Número de seguimiento').fill('TRK-ACCIONES-1')
    await page.getByRole('button', { name: 'Marcar como despachado' }).last().click()
    await expect(page.getByText('Entrega marcada')).toBeVisible()

    const detail = page
      .locator('section')
      .filter({ has: page.getByRole('heading', { name: 'Entrega', exact: true }) })
    await expect(detail).toContainText('Despachado')
    await expect(detail).toContainText('TRK-ACCIONES-1')

    await page.goto(`${API_URL}/orders?mode=test&fulfillment=fulfilled`)
    const fulfilledRow = page
      .getByRole('row')
      .filter({ has: page.getByRole('link', { name: fulfilledNumber, exact: true }) })
    await expect(fulfilledRow).toBeVisible()
    await expect(fulfilledRow).toContainText('Despachado')

    const cancelledNumber = await buyApproved(page, 'Lápiz de carbón')
    await page.goto(`${API_URL}/orders?mode=test`)
    await page.getByRole('link', { name: cancelledNumber, exact: true }).click()
    await page.getByRole('button', { name: 'Cancelar pedido' }).click()
    await page.getByLabel('Motivo (opcional)').fill('Sin stock')
    await page.getByRole('button', { name: 'Cancelar pedido' }).last().click()
    await expect(page.getByText('Pedido cancelado')).toBeVisible()

    const cancelledSection = page
      .locator('section')
      .filter({ has: page.getByRole('heading', { name: 'Entrega', exact: true }) })
    await expect(cancelledSection).toContainText('Cancelado')
    await expect(cancelledSection).toContainText('Sin stock')
  })
})
