# Guía: integrar Opencarrito en un sitio Astro

Esta guía es para quien administra una tienda y quiere cobrar desde un sitio
Astro estático. Opencarrito inserta el widget en todas las páginas y mantiene el
catálogo del servidor igual a los botones de compra del HTML compilado.

## 1. Crea la tienda en el panel

1. Entra al panel de Opencarrito e inicia sesión.
2. Completa el onboarding si es tu primera organización.
3. Ve a **Configuración → Tienda**:
   - nombre público;
   - correo de avisos;
   - despacho y/o retiro.
4. Copia la **clave publicable de prueba** (`pk_test_…`).

## 2. Agrega el dominio del sitio

En **Configuración → Tienda → Dominios**, agrega el host de tu sitio
(por ejemplo `mitienda.cl`). En modo de prueba, `localhost` ya está permitido.

## 3. Crea una API key de escritura

1. Ve a **Configuración → API keys**.
2. Crea una clave con alcance `read_write`.
3. Copia el valor completo una sola vez; no se vuelve a mostrar.
4. Guárdalo como secreto del proceso de compilación (`OPENCARRITO_SECRET_KEY`),
   nunca en el repositorio ni en el HTML del sitio.

## 4. Instala la integración

`@opencarrito/astro` **todavía no está publicado en npm**; `bun add
@opencarrito/astro` no lo encuentra. Por ahora la integración solo se puede usar
desde una copia de este repositorio, con el sitio dentro del workspace igual que
`examples/astro-basic`. En el `package.json` del sitio:

```json
{
  "dependencies": {
    "@opencarrito/astro": "workspace:*",
    "astro": "^7.0.0",
    "vite": "^8.4.0"
  }
}
```

`vite` va declarado porque `astro.config.mjs` importa `loadEnv` de ahí. Después,
`bun install` en la raíz del repositorio.

En `astro.config.mjs`:

```js
import { defineConfig } from 'astro/config'
import { loadEnv } from 'vite'
import opencarrito from '@opencarrito/astro'

const env = loadEnv(process.env.NODE_ENV ?? 'development', process.cwd(), '')

export default defineConfig({
  site: 'https://mitienda.cl',
  integrations: [
    opencarrito({
      publicKey: env.PUBLIC_OPENCARRITO_KEY,
      apiUrl: env.OPENCARRITO_API_URL,
      // sync: 'auto' | 'required' | 'off'  (por defecto 'auto')
    }),
  ],
})
```

Variables de entorno (archivo `.env` local o secretos de CI):

```
PUBLIC_OPENCARRITO_KEY=pk_test_…
OPENCARRITO_API_URL=https://carrito.ejemplo.cl
OPENCARRITO_SECRET_KEY=…          # solo en el build; nunca en el navegador
```

Declara siempre `site` en la configuración de Astro: las URLs relativas de los
botones se resuelven contra ese valor.

## 5. Escribe un botón de compra

```html
<button
  class="opencarrito-add-item"
  data-item-id="polera-negra"
  data-item-name="Polera negra"
  data-item-price="12990"
  data-item-url="/productos/polera-negra"
  data-item-description="Algodón peinado"
  data-item-quantity="1"
  data-item-max-quantity="5"
>
  Agregar al carrito
</button>
```

| Atributo | Obligatorio | Notas |
|---|---|---|
| `data-item-id` | sí | Identificador estable (letras, números, `. _ : -`) |
| `data-item-name` | sí | Hasta 200 caracteres |
| `data-item-price` | sí | Entero en pesos, sin puntos ni decimales |
| `data-item-url` | no | Absoluta o relativa a `site` |
| `data-item-image` | no | Absoluta o relativa a `site` |
| `data-item-description` | no | Hasta 1000 caracteres |
| `data-item-quantity` | no | Solo afecta al carrito del comprador; no entra al catálogo |
| `data-item-max-quantity` | no | Tope por línea (1–999) |

Para abrir el carrito:

```html
<button class="opencarrito-checkout">
  Carrito (<span class="opencarrito-items-count">0</span>)
</button>
```

## 6. Compila

```bash
bun run build
```

Al terminar, la integración:

1. Lee todos los `.html` generados.
2. Extrae los botones `.opencarrito-add-item`.
3. Falla el build si hay atributos inválidos o el mismo producto con precios
   distintos.
4. Escribe `.opencarrito/catalog.json`.
5. Con `sync: 'auto'` y `OPENCARRITO_SECRET_KEY` definida, envía el catálogo
   con `PUT /api/v1/catalog`.

## 7. Prueba con la clave de prueba

1. Sirve el sitio (`bun run preview` o tu hosting de prueba).
2. Agrega productos, completa el checkout y paga con la pasarela de prueba.
3. En el panel, revisa **Pedidos** con el filtro de modo de prueba.

## 8. Pasa a la clave real

**Aún no disponible.** Para cobrar de verdad la tienda necesita una pasarela
habilitada en modo real, y la única que existe, Flow, está bloqueada en ese modo
hasta que se verifique con una compra en su ambiente de pruebas. Con la clave
`pk_live_…` el checkout no ofrece ningún medio de pago. Cuando se desbloquee,
los pasos son:

1. Cambia `PUBLIC_OPENCARRITO_KEY` a la clave `pk_live_…`.
2. Confirma que el dominio de producción está autorizado.
3. Vuelve a compilar y desplegar.

## Límites importantes

- Solo páginas estáticas: un producto que aparece únicamente en una página SSR
  no entra al catálogo y no se puede vender.
- El catálogo se sincroniza al terminar el build, antes de que el sitio nuevo
  esté publicado. Si en ese intervalo un precio difiere, el comprador ve
  «Los precios cambiaron».

## Ejemplo de este repositorio

`examples/astro-basic` es una tienda mínima lista para desarrollo:

```bash
make migrate
make seed-shop-demo   # escribe examples/astro-basic/.env
go run ./cmd/api
cd examples/astro-basic && bun run build && bun run preview
```
