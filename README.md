# Opencarrito

Carrito de compras de código abierto para Chile. Se agrega a cualquier sitio con
un `<script>` y atributos HTML, sin migrar el sitio a otra plataforma.

> **Estado: F1a casi completa + webhooks.** Funcionan el panel, el catálogo, el
> widget, el checkout, los correos, los pedidos, los webhooks firmados
> (`order.paid`) y la integración Astro, con una tienda de ejemplo y una prueba
> de punta a punta sobre la pasarela de prueba. **Todavía no se puede cobrar de
> verdad:** falta verificar Flow con una compra en su ambiente de pruebas, y
> hasta entonces el modo real queda bloqueado.

```html
<button class="opencarrito-add-item"
        data-item-id="polera-negra"
        data-item-name="Polera negra"
        data-item-price="12990">
  Agregar al carrito
</button>
```

## Qué hace

- Carrito y checkout que viven en tu sitio (Astro, HTML plano o lo que uses).
- Cobro en pesos chilenos con pasarelas locales. La primera es Flow.
- Precios validados en el servidor contra un catálogo que tu sitio publica al compilar.
- Panel para ver pedidos, cancelarlos, marcar la entrega y configurar la tienda.
- Webhook firmado a tu sistema cuando un pedido se paga ([docs/webhooks.md](docs/webhooks.md)).
- Autoalojable. Licencia MIT.

## Documentos

| Documento | Para qué |
|---|---|
| [docs/PRD.md](docs/PRD.md) | Qué se construye, para quién y qué queda fuera |
| [docs/guia-astro.md](docs/guia-astro.md) | Integrar Opencarrito en un sitio Astro |
| [docs/webhooks.md](docs/webhooks.md) | Recibir avisos firmados de pedidos pagados |
| [docs/adr/](docs/adr/README.md) | Decisiones de arquitectura y sus razones |
| [docs/ejecucion.md](docs/ejecucion.md) | Orden de trabajo, dependencias y reparto |
| [docs/contracts/](docs/contracts/) | Contratos congelados de la API |
| [openspec/changes/](openspec/changes/) | Un change por unidad de trabajo |
| [AGENTS.md](AGENTS.md) | Reglas para quien escribe código, humano o agente |

## Desarrollo

Requisitos:

- Go 1.26.12 (directiva `go` de `go.mod`)
- bun 1.3.11 (`packageManager` en `package.json`)
- PostgreSQL 16

```bash
cp .env.example .env
# Agrega AUTH_DRIVER=dev al .env para desarrollo sin WorkOS
echo "AUTH_DRIVER=dev" >> .env
# En desarrollo OPENCARRITO_SECRETS_KEY es opcional. En producción es obligatoria
# (32 bytes en base64: openssl rand -base64 32) para cifrar las credenciales de Flow.
make migrate
go run ./cmd/api
make dev-web
```

### Compilar los paquetes

```bash
bun install
bun run build:packages
```

Eso genera:

- `static/widget/opencarrito.js` y `static/widget/opencarrito-checkout.js` (el
  widget, en dos archivos que el servidor sirve en `/static/widget/`: la
  entrada, que toda página carga, y el checkout, que la entrada descarga cuando
  hace falta; ver [ADR-0014](docs/adr/0014-widget-en-dos-archivos.md));
- `packages/astro/dist/` (la integración de Astro).

Dentro de este repositorio, `examples/astro-basic` (y cualquier sitio del
workspace) resuelve `@opencarrito/astro` desde `dist/`. Hay que ejecutar
`bun run build:packages` antes de `astro dev` o `astro build` en el ejemplo.

Para ejecutar los tests de los paquetes:

```bash
bun run test:packages
bun run lint:packages
```

### Tienda de ejemplo (Astro)

```bash
bun run build:packages
make seed-shop-demo
cd examples/astro-basic && bun run build && bun run preview
```

La prueba de punta a punta:

```bash
make e2e-shop
```

## Licencia

[MIT](LICENSE).
