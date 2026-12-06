# Design

## Context

- `packages/core` ya tiene `parseItemAttributes` (de `f1a-08`): la integración
  usa **esa** función, de modo que el build y el widget aplican la misma regla.
- `PUT /api/v1/catalog` existe desde `f1a-02`.
- La pasarela simulada (`f1a-04`) y el login de desarrollo (`f0-02`) permiten
  una prueba completa sin servicios externos.
- El workspace raíz ya declara `examples/*` (`f0-03`).

## Goals / Non-Goals

**Goals:**
- Que un sitio Astro quede integrado con tres líneas de configuración.
- Que un precio mal escrito o contradictorio rompa el build, no la venta.
- Una prueba automática que recorra F1a completa.

**Non-Goals:**
- Soportar páginas SSR: lo que no está en el HTML compilado no entra al catálogo.
- Publicar en npm.

## Decisions

### Paso 0: confirmar la API de integraciones de Astro

Antes de escribir código, leer la referencia oficial «Astro Integration API»
de la versión estable actual y anotar en el PR, con enlace:

- el nombre y los argumentos del hook que corre al terminar el build y cómo
  entrega el directorio de salida;
- cómo se inserta un script en todas las páginas (`injectScript` y sus etapas);
- cómo se lee `site` de la configuración.

Este documento asume `astro:config:setup` (con `injectScript` y `config`) y
`astro:build:done` (con `dir` como `URL` y `logger`). Si la documentación dice
otra cosa, se sigue la documentación y se avisa en el PR. Fijar en
`package.json` la versión mayor de Astro con la que se probó.

### `packages/astro`

```
package.json        name: @opencarrito/astro, private, type: module
                    peerDependencies: astro
                    dependencies: @opencarrito/core (workspace), node-html-parser
tsconfig.json
src/index.ts        export default function opencarrito(options): AstroIntegration
src/options.ts      validación de opciones
src/snippet.ts      texto del script que se inserta
src/scan.ts         HTML → productos
src/merge.ts        productos por id, detección de contradicciones
src/sync.ts         PUT /api/v1/catalog
src/*.test.ts
fixtures/           HTML de prueba
```

```ts
export type OpencarritoOptions = {
  publicKey: string                       // pk_test_… | pk_live_…
  apiUrl: string                          // https://carrito.ejemplo.cl
  sync?: 'auto' | 'required' | 'off'      // por defecto 'auto'
  secretKeyEnv?: string                   // por defecto 'OPENCARRITO_SECRET_KEY'
}
```

**`snippet.ts`** — función pura que devuelve el código que se inserta en `<head>`:

```js
window.OpencarritoSettings = { publicKey: "…", apiUrl: "…" };
(function () {
  var s = document.createElement("script");
  s.async = true;
  s.src = "…/static/widget/opencarrito.js";
  document.head.appendChild(s);
})();
```

Los valores se insertan con `JSON.stringify` (nunca concatenando texto).

**`scan.ts`** — funciones puras, sin sistema de archivos:

```ts
export type Found = { file: string; item: Item }
export type ScanProblem = { file: string; id?: string; problems: ItemProblem[] }

/** Extrae los botones de un documento HTML. file solo se usa para los mensajes. */
export function scanHtml(html: string, file: string, site: string | undefined): { found: Found[]; problems: ScanProblem[] }
```

- `node-html-parser`: `root.querySelectorAll('.opencarrito-add-item')`, leer
  los ocho atributos `data-item-*` y pasarlos a `parseItemAttributes`.
- `url` e `image`: si son absolutas se dejan; si son relativas se resuelven con
  `new URL(valor, site)`; relativas sin `site` → problema.
- `data-item-quantity` se valida pero no entra al catálogo.

**`merge.ts`:**

```ts
export type Conflict = { id: string; field: 'name' | 'price' | 'maxQuantity'; values: { file: string; value: string }[] }

export function mergeFound(found: Found[]): { products: CatalogProduct[]; conflicts: Conflict[] }
```

Ordena `found` por `file` y luego por posición; el primero de cada `id` aporta
`url`, `image` y `description`. Salida ordenada por `id`.

**`index.ts`:**

- En `astro:config:setup`: validar opciones (fallo → `throw new Error('[opencarrito] …')`),
  guardar `config.site`, insertar el fragmento.
- En `astro:build:done`: recorrer `dir` recursivamente (`node:fs/promises`),
  leer cada `.html`, `scanHtml`, `mergeFound`.
  - Problemas o conflictos → imprimir todos y `throw` (el build falla).
  - Sin productos → advertencia y terminar.
  - Escribir `.opencarrito/catalog.json` (`{ "products": [...] }`, con sangría de 2).
  - Sincronizar según `sync`.

**`sync.ts`:** `fetch(apiUrl + '/api/v1/catalog', { method: 'PUT', headers: { Authorization: 'Bearer ' + key, 'Content-Type': 'application/json' }, body })`
con tiempo máximo de 30 segundos. Respuesta distinta de 200 → error con el
estado HTTP y `error.code`. El mensaje nunca incluye la clave.

Forma de `CatalogProduct` (la del cuerpo de `PUT /api/v1/catalog`):
`{ id, name, price, url?, image_url?, description?, max_quantity? }`. Nota: el
atributo `data-item-image` se envía como `image_url`.

### `examples/astro-basic`

```
package.json           private; scripts: dev, build, preview, e2e
astro.config.mjs       site: 'http://localhost:4321', integrations: [opencarrito({…})]
.env.example
src/data/products.ts   tres productos inventados para el ejemplo
src/layouts/Base.astro cabecera con <button class="opencarrito-checkout">Carrito (<span class="opencarrito-items-count">0</span>)</button>
src/components/BuyButton.astro
src/pages/index.astro
src/pages/productos/[id].astro   getStaticPaths desde products.ts
src/pages/pruebas/hostil.astro   página con estilos agresivos, para la prueba de aislamiento
src/pages/pruebas/marca.astro    página con --oc-color-primary
playwright.config.ts
e2e/shop.spec.ts
e2e/styles.spec.ts
e2e/helpers.ts
```

- Configuración por entorno: `PUBLIC_OPENCARRITO_KEY`, `OPENCARRITO_API_URL`.
  `astro.config.mjs` las lee con `loadEnv` de Vite.
- Productos de ejemplo: nombres y textos propios, sin imágenes de terceros
  (rectángulos SVG generados en el propio componente).
- Sin frameworks de interfaz ni CSS de terceros: HTML y unas pocas reglas propias.

### `cmd/seed-shop-demo`

`cmd/seed-shop-demo/main.go` + `internal/platform/seed/shopdemo/shopdemo.go`.
Modelo de estructura: `cmd/seed-tenant-demo/main.go`.

```go
package shopdemo

type Result struct {
	UserEmail      string // demo@opencarrito.test
	OrgID, OrgName string // "Tienda Demo"
	TestKey        string // pk_test_…
	LiveKey        string
	APIKey         string // secret; only returned, never logged
}

// Run is idempotent. It refuses to run when cfg.IsProduction().
func Run(ctx context.Context, db *sql.DB, cfg config.Config) (Result, error)
```

Pasos, usando los servicios de las features (no SQL suelto):

1. Usuario con `auth` `FindOrCreateDevUser("demo@opencarrito.test")`.
2. Organización «Tienda Demo» del usuario como `owner`, si no existe (el mismo
   camino que usa el onboarding de la base).
3. `store.Service.Ensure` y `Update`: nombre «Tienda Demo», correo de avisos
   `ventas@opencarrito.test`, despacho 3990, retiro habilitado con
   instrucciones «Lunes a viernes de 10 a 18».
4. API key `read_write` llamada «seed-shop-demo»: revocar la anterior con ese
   nombre y crear una nueva (el valor solo se conoce al crearla).
5. `main.go` escribe `examples/astro-basic/.env` (ruta configurable con
   `--env-file`) con permisos `0600`:

   ```
   PUBLIC_OPENCARRITO_KEY=pk_test_…
   OPENCARRITO_API_URL=http://localhost:8080
   OPENCARRITO_SECRET_KEY=…
   ```

   y registra con `slog` el correo y la organización, **nunca** la API key.

`.gitignore`: `/examples/*/.env` y `/examples/*/.opencarrito/`.

### Prueba de punta a punta

`examples/astro-basic/playwright.config.ts`:

- `webServer` con dos entradas: el servidor Go (`go run ./cmd/api` desde la
  raíz, puerto 8080, con las variables de abajo) y `astro preview` en el 4321.
- `globalSetup`: `go run ./cmd/migrate` (como hace `web/playwright.config.ts`),
  `go run ./cmd/seed-shop-demo`, `bun run build` del ejemplo.
- Un solo worker; los escenarios comparten la tienda de demostración.

Variables del servidor: las del job `e2e` actual más `AUTH_DRIVER=dev`,
`MAIL_DRIVER=log`, `JOBS_ENABLED=true`, `PUBLIC_API_RATE_LIMIT_PER_MIN=1000`,
`PUBLIC_ORDER_RATE_LIMIT_PER_MIN=1000`, y una `OPENCARRITO_SECRETS_KEY` de
prueba generada en el propio workflow con `openssl rand -base64 32`.

`e2e/helpers.ts`:

- `shadow(page)`: `page.locator('#opencarrito-root')` — los localizadores de
  Playwright atraviesan el shadow root abierto.
- `loginPanel(page)`: `http://localhost:8080/login` con el correo de demostración.
- `fillDetails(page, { method })`.

Los escenarios de `specs/tienda-de-ejemplo/spec.md` se implementan uno a uno;
el nombre de cada `test(...)` cita el escenario.

Los correos no se comprueban aquí: que un pago aprobado encola exactamente dos
mensajes ya lo prueba el test de integración en Go de `f1a-06-correos`.

### CI

Job nuevo `e2e-shop` en `.github/workflows/ci.yml`, copia del job `e2e` con:
`bun install --frozen-lockfile` en la raíz, `bun run build:packages`,
instalación de Chromium, y `bun run e2e` en `examples/astro-basic`. Mismas
condiciones de ejecución que `e2e`.

`Makefile`: objetivos `seed-shop-demo` y `e2e-shop`.

### Guía

`docs/guia-astro.md`: instalación paso a paso para un comerciante — crear la
tienda, agregar el dominio, crear la API key, configurar la integración,
escribir un botón (tabla de atributos), compilar, probar con la clave de
prueba, pasar a la clave real. Enlazada desde `README.md`.

### Archivos

- **Crea:** `packages/astro/**`, `examples/astro-basic/**`,
  `cmd/seed-shop-demo/main.go`, `internal/platform/seed/shopdemo/{shopdemo.go,shopdemo_test.go}`,
  `docs/guia-astro.md`.
- **Modifica:** `.github/workflows/ci.yml`, `Makefile`, `.gitignore`, `bun.lock`,
  `README.md`.

## Risks / Trade-offs

- **API de Astro supuesta, no verificada:** por eso el paso 0.
- **Solo páginas estáticas:** un producto que solo aparece en una página SSR no
  llega al catálogo y no se puede vender. Documentado en la guía.
- **Catálogo y despliegue no son atómicos:** el catálogo se sincroniza al
  terminar el build, antes de que el sitio nuevo esté publicado. Durante ese
  intervalo un precio puede diferir; el comprador ve «Los precios cambiaron».
- **La prueba de punta a punta es lenta** (compila Go, Astro y abre un
  navegador). Corre solo en pull requests hacia `main`, igual que `e2e`.
- **Datos de demostración compartidos entre escenarios:** se evita la
  interferencia con un solo worker y usando el número de pedido de cada compra.
