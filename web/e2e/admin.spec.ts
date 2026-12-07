import { expect, test } from '@playwright/test'
import { setupOrg } from './helpers/auth'

// El dueño de una organización (rol de organización "owner") NO es operador de la
// plataforma: el rol de plataforma (users.role = 'admin') solo se otorga con
// `make platform-admin` o SEED_USER_ROLE en desarrollo. Ver docs/admin-plataforma.md.
test.describe('Panel de plataforma (/admin)', () => {
  test('el dueño de una organización recibe 403 y no ve la entrada Administración', async ({ page }) => {
    await setupOrg(page)

    await page.goto('/')
    await expect(page.getByRole('link', { name: 'Administración' })).toHaveCount(0)

    for (const path of ['/admin', '/admin/organizations', '/admin/users']) {
      const response = await page.goto(path)
      expect(response?.status()).toBe(403)
      await expect(page.getByText(/no tienes permisos/i)).toBeVisible()
    }
  })

  test('no se puede iniciar una impersonación sin el rol de plataforma', async ({ page }) => {
    await setupOrg(page)
    const result = await page.evaluate(async () => {
      const csrf = document.cookie.match(/csrf_token=([^;]+)/)?.[1] ?? ''
      const res = await fetch('/admin/users/00000000-0000-0000-0000-000000000000/impersonate', {
        method: 'POST',
        headers: { 'X-CSRF-Token': decodeURIComponent(csrf) },
      })
      return res.status
    })
    expect(result).toBe(403)
  })
})
