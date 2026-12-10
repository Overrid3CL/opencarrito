import { expect, test } from '@playwright/test'
import { createOrg, registerUser, uniqueEmail, uniqueOrgName } from './helpers/auth'

test.describe('Pedidos', () => {
  test('Sin pedidos: con el login de desarrollo, el listado vacío explica el widget y enlaza a Configuración → Tienda', async ({
    page,
  }) => {
    const email = uniqueEmail()
    await registerUser(page, email)
    await createOrg(page, uniqueOrgName('Tienda Pedidos'))

    await page.getByRole('link', { name: 'Pedidos', exact: true }).click()
    await expect(page).toHaveURL(/\/orders$/)
    await expect(page.locator('body')).toContainText('Instala el widget')
    await expect(page.getByRole('link', { name: 'Configuración → Tienda' })).toHaveAttribute(
      'href',
      '/settings/store',
    )

    await page.goto('/orders?mode=test')
    await expect(page.locator('body')).toContainText(
      'Estos pedidos son de prueba. No son ventas reales.',
    )
    await expect(page.locator('body')).toContainText('Instala el widget')
    await expect(page.getByRole('link', { name: 'Configuración → Tienda' })).toHaveAttribute(
      'href',
      '/settings/store',
    )
  })
})
