# Opencarrito

Carrito de compras de código abierto para Chile. Se agrega a cualquier sitio con
un `<script>` y atributos HTML, sin migrar el sitio a otra plataforma.

> **Estado: en construcción.** Ya corre el panel de administración; el carrito todavía no.

```html
<button class="opencarrito-add-item"
        data-item-id="polera-negra"
        data-item-name="Polera negra"
        data-item-price="12990">
  Agregar al carrito
</button>
```

## Qué va a hacer

- Carrito y checkout que viven en tu sitio (Astro, HTML plano o lo que uses).
- Cobro en pesos chilenos con pasarelas locales. La primera es Flow.
- Precios validados en el servidor contra un catálogo que tu sitio publica al compilar.
- Panel para ver pedidos y configurar la tienda.
- Autoalojable. Licencia MIT.

## Documentos

| Documento | Para qué |
|---|---|
| [docs/PRD.md](docs/PRD.md) | Qué se construye, para quién y qué queda fuera |
| [docs/adr/](docs/adr/README.md) | Decisiones de arquitectura y sus razones |
| [docs/ejecucion.md](docs/ejecucion.md) | Orden de trabajo, dependencias y reparto |
| [docs/contracts/](docs/contracts/) | Contratos congelados de la API |
| [openspec/changes/](openspec/changes/) | Un change por unidad de trabajo |
| [AGENTS.md](AGENTS.md) | Reglas para quien escribe código, humano o agente |

## Desarrollo

Requisitos:

- Go 1.26.11 (directiva `go` de `go.mod`)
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

### Compilar el widget

El widget de Opencarrito (`opencarrito.js`) se compila desde `packages/widget`:

```bash
bun install
bun run build:packages
```

Esto genera `static/widget/opencarrito.js`, que el servidor sirve en `/static/widget/opencarrito.js`.

Para ejecutar los tests de los paquetes:

```bash
bun run test:packages
bun run lint:packages
```

## Licencia

[MIT](LICENSE).
