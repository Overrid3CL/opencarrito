import { expect, test } from '@playwright/test'
import {
  addProduct,
  continueFromCart,
  openCart,
  shadow,
  waitForWidget,
} from './helpers'

test.describe('estilos del widget', () => {
  test('Página hostil', async ({ page }) => {
    await page.goto('/')
    await addProduct(page)
    await openCart(page)
    const baselineBtn = shadow(page).getByRole('button', { name: 'Continuar' })
    await expect(baselineBtn).toBeVisible()
    const baselineFontSize = await baselineBtn.evaluate(
      (el) => getComputedStyle(el).fontSize,
    )

    await page.goto('/pruebas/hostil')
    await waitForWidget(page)

    // display:none en el documento no debe impedir los listeners del widget.
    await page.evaluate(() => {
      document.querySelector('.opencarrito-add-item')?.dispatchEvent(
        new MouseEvent('click', { bubbles: true, cancelable: true }),
      )
    })
    await expect(page.locator('.opencarrito-items-count')).not.toHaveText('0')

    await page.evaluate(() => {
      document.querySelector('.opencarrito-checkout')?.dispatchEvent(
        new MouseEvent('click', { bubbles: true, cancelable: true }),
      )
    })

    const continueBtn = shadow(page).getByRole('button', { name: 'Continuar' })
    await expect(continueBtn).toBeVisible()
    const fontSize = await continueBtn.evaluate((el) => getComputedStyle(el).fontSize)
    expect(fontSize).toBe(baselineFontSize)
    expect(fontSize).not.toBe('40px')
  })


  test('Color de marca', async ({ page }) => {
    await page.goto('/pruebas/marca')
    await addProduct(page)
    await openCart(page)
    await continueFromCart(page)

    const bg = await shadow(page)
      .getByRole('button', { name: 'Continuar' })
      .evaluate((el) => getComputedStyle(el).backgroundColor)
    expect(bg).toBe('rgb(176, 0, 32)')
  })
})
