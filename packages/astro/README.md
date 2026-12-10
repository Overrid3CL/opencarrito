# `@opencarrito/astro`

Integración de Astro para [Opencarrito](https://github.com/Overrid3CL/opencarrito):
inserta el widget en todas las páginas y sincroniza el catálogo al compilar.

## Instalación

```bash
npm install @opencarrito/astro
```

También con `pnpm add @opencarrito/astro` o `bun add @opencarrito/astro`.

## Uso mínimo

```js
import { defineConfig } from 'astro/config'
import opencarrito from '@opencarrito/astro'

export default defineConfig({
  site: 'https://mitienda.cl',
  integrations: [
    opencarrito({
      publicKey: 'pk_test_…',
      apiUrl: 'https://carrito.ejemplo.cl',
    }),
  ],
})
```

La guía completa está en
[`docs/guia-astro.md`](https://github.com/Overrid3CL/opencarrito/blob/main/docs/guia-astro.md)
del repositorio.

## Licencia

MIT
