import { expect, test } from '@playwright/test'
import { createOrg, registerUser, uniqueEmail, uniqueOrgName } from './helpers/auth'

test.describe('Catálogo', () => {
  test('Catálogo vacío: explica que se sincroniza desde el sitio y enlaza a API keys', async ({ page }) => {
    const email = uniqueEmail()
    await registerUser(page, email)
    await createOrg(page, uniqueOrgName('Tienda Catálogo'))

    await page.getByRole('link', { name: 'Catálogo', exact: true }).click()
    await expect(page).toHaveURL(/\/catalog/)
    await expect(page.locator('body')).toContainText('se sincroniza desde tu sitio')
    await expect(page.getByRole('link', { name: 'Configuración → API keys' })).toHaveAttribute(
      'href',
      '/settings/api-keys',
    )
  })
})
