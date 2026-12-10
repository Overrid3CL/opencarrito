import { expect, test } from '@playwright/test'
import { setupOrg } from './helpers/auth'

test.describe('Pagos', () => {
  test('guarda y habilita Flow en modo de prueba; el modo real no ofrece Habilitar', async ({
    page,
  }) => {
    test.skip(
      !process.env.OPENCARRITO_SECRETS_KEY,
      'OPENCARRITO_SECRETS_KEY es obligatoria para guardar credenciales',
    )

    await setupOrg(page)
    await page.goto('/settings/payments')
    await expect(page.getByRole('heading', { name: 'Pagos', exact: true })).toBeVisible()

    const testForm = page.locator('form').filter({ hasText: 'Modo de prueba' }).first()
    await expect(testForm).toBeVisible()
    await testForm.getByLabel('API Key').fill('e2e-test-api-key-aaaa')
    await testForm.getByLabel('Secret Key').fill('e2e-test-secret-key-bbbb')
    await testForm.getByRole('button', { name: 'Guardar credenciales' }).click()

    await expect(testForm.getByText(/Configurado/)).toBeVisible()
    await expect(testForm.getByLabel('API Key')).toHaveValue('')
    await expect(testForm.getByLabel('Secret Key')).toHaveValue('')

    await testForm.getByRole('button', { name: 'Habilitar' }).click()
    await expect(testForm.getByText(/Habilitada/)).toBeVisible()

    const liveForm = page.locator('form').filter({ hasText: 'Modo real' }).first()
    await expect(liveForm).toContainText(
      'El modo real se podrá habilitar cuando esta pasarela esté verificada con una compra de prueba.',
    )
    await expect(liveForm.getByRole('button', { name: 'Habilitar' })).toHaveCount(0)
  })
})
