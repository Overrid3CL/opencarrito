# Tasks

## 1. Verificar la API de Astro

- [x] 1.1 Leer la referencia oficial de la Integration API y anotar en el PR los
      tres puntos del «Paso 0» de `design.md`, con enlaces y la versión de Astro.
      Si no puedes abrir la documentación, detente y dilo en el issue.

## 2. Integración (`packages/astro`)

- [x] 2.1 Esqueleto del paquete, `package.json`, `tsconfig.json`, vitest.
- [x] 2.2 `src/options.ts` y test: escenarios «Clave mal formada» y «URL inválida».
- [x] 2.3 `src/snippet.ts` y test: los valores van con `JSON.stringify`; una
      `apiUrl` con comillas no rompe el script.
- [x] 2.4 `src/scan.ts` y test con HTML en `fixtures/`: «URL relativas», «URL
      relativa sin `site`», «Precio mal escrito».
- [x] 2.5 `src/merge.ts` y test: «Productos en varias páginas», «Mismo producto
      con dos precios», «Diferencias que no importan», orden por `id`.
- [x] 2.6 `src/sync.ts` y test con un servidor HTTP local de prueba: los cinco
      escenarios de «Sincronización del catálogo» y que ningún mensaje contiene la clave.
- [x] 2.7 `src/index.ts`. Test de integración: compilar un sitio Astro mínimo en
      un directorio temporal y comprobar «Sitio compilado», «Formato del catálogo»
      y «Búsqueda en el resultado».

## 3. Datos de demostración

- [ ] 3.1 `internal/platform/seed/shopdemo/` y test contra Postgres: «Primera
      ejecución», «Segunda ejecución», «Producción».
- [ ] 3.2 `cmd/seed-shop-demo/main.go`; `.gitignore`; objetivo en `Makefile`.

## 4. Sitio de ejemplo

- [ ] 4.1 `examples/astro-basic`: configuración, datos, layout, portada y páginas
      de producto.
- [ ] 4.2 Páginas `pruebas/hostil` y `pruebas/marca`.
- [ ] 4.3 Comprobar el escenario «Compilación del ejemplo» a mano y pegar la
      salida del build en el PR.

## 5. Prueba de punta a punta

- [ ] 5.1 `playwright.config.ts`, `e2e/helpers.ts`.
- [ ] 5.2 `e2e/shop.spec.ts`: «Compra aprobada», «Rechazo y reintento», «Precio
      manipulado», «Botón inventado».
- [ ] 5.3 `e2e/styles.spec.ts`: «Página hostil» y «Color de marca».
- [ ] 5.4 Job `e2e-shop` en `.github/workflows/ci.yml` y objetivo `e2e-shop` en `Makefile`.
- [ ] 5.5 `web/e2e/payments.spec.ts` tiene un `test.skip` cuando falta
      `OPENCARRITO_SECRETS_KEY`: en local la prueba de Pagos no corre y nadie
      lo nota. `web/playwright.config.ts` MUST generar una clave al azar
      (32 bytes en base64) cuando la variable no viene, y el `test.skip` se
      quita. El paso «Clave maestra para las pruebas de Pagos» de `ci.yml`
      deja de hacer falta y se elimina.

## 6. Documentación

- [ ] 6.1 `docs/guia-astro.md` y enlace desde `README.md`. Actualizar en
      `README.md` el estado del proyecto: F1a completa.

## 7. Listo

- [ ] 7.1 Desde la raíz: `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 7.2 `make lint && make test`.
- [ ] 7.3 `make e2e-shop` en local, en verde. Pegar el resumen de Playwright en el PR.
- [ ] 7.4 `grep -rniE "snipcart" packages/ examples/ docs/guia-astro.md` no devuelve nada.
- [ ] 7.5 `git status --short` no muestra `examples/astro-basic/.env` ni
      `.opencarrito/` (deben estar ignorados).
- [ ] 7.6 `openspec validate f1a-10-astro --strict`.
- [ ] 7.7 CI en verde, incluido `e2e-shop`.
