import { expect, type Locator, type Page } from '@playwright/test'

const API_URL = process.env.E2E_API_URL || 'http://127.0.0.1:8080'
const DEMO_EMAIL = 'demo@opencarrito.test'

/** Localizador del host del widget; Playwright atraviesa el shadow root abierto. */
export function shadow(page: Page): Locator {
  return page.locator('#opencarrito-root')
}

export async function waitForWidget(page: Page) {
  await page.waitForFunction(
    () => Boolean((window as { Opencarrito?: { ready?: boolean } }).Opencarrito?.ready),
  )
}

export async function openCart(page: Page) {
  // Dialog del panel: un solo nodo con ese nombre; no depende del instante
  // en que el encabezado y el paso puedan compartir el mismo título.
  const dialog = shadow(page).getByRole('dialog', { name: 'Carrito de compras' })
  if (await dialog.isVisible().catch(() => false)) return
  await page.locator('button.opencarrito-checkout').click()
  await expect(dialog).toBeVisible()
}

export async function addProduct(page: Page, name?: string) {
  await waitForWidget(page)
  if (name) {
    const card = page.locator('li').filter({ hasText: name }).first()
    if (await card.count()) {
      await card.getByRole('button', { name: 'Agregar al carrito' }).click()
      return
    }
  }
  await page.getByRole('button', { name: 'Agregar al carrito' }).first().click()
}

export async function loginPanel(page: Page) {
  await page.goto(`${API_URL}/login`)
  await page.getByLabel('Correo electrónico').fill(DEMO_EMAIL)
  await page.locator('button[type="submit"]').click()
  await page.waitForURL((url) => !url.pathname.includes('/login'))
}

export async function fillDetails(
  page: Page,
  opts: { method: 'delivery' | 'pickup' },
) {
  const root = shadow(page)
  // Esperar el título del paso (no el del encabezado del panel): ambos dicen
  // «Datos» y getByRole('heading') falla por modo estricto cuando ya cargó.
  await expect(root.locator('h2.oc-step-title', { hasText: 'Datos' })).toBeVisible()
  await root.getByLabel('Correo').fill('comprador@ejemplo.cl')
  await root.getByLabel('Nombre').fill('Comprador Demo')
  await root.getByLabel('Teléfono (opcional)').fill('+56912345678')
  await root.getByLabel('RUT (opcional)').fill('11.111.111-1')

  if (opts.method === 'delivery') {
    const delivery = root.getByLabel(/Despacho a domicilio/)
    if (await delivery.count()) {
      await delivery.check()
    }
    await root.getByLabel('Dirección').fill('Av. Providencia 123')
    // La comuna es una lista que depende de la región: primero la región, y la comuna
    // se elige cuando la lista de comunas ya cargó.
    await root.getByLabel('Región').selectOption('RM')
    await expect(root.getByLabel('Comuna')).toBeEnabled()
    await root.getByLabel('Comuna').selectOption('Providencia')
  } else {
    const pickup = root.getByLabel(/Retiro en tienda/)
    if (await pickup.count()) {
      await pickup.check()
    }
  }

  await root.getByRole('button', { name: 'Continuar' }).click()
}

export async function continueFromCart(page: Page) {
  await shadow(page).getByRole('button', { name: 'Continuar' }).click()
}

export async function pay(page: Page) {
  await shadow(page).getByRole('button', { name: /^Pagar / }).click()
}
