# Proposal

## Why

El servidor necesita una fuente de precios que el comprador no pueda tocar
(ADR-0005). En F1a esa fuente es un catálogo que el comerciante sincroniza con
una API key secreta. Sin catálogo no se puede crear un pedido.

## What Changes

- Tablas `catalog_products` y `catalog_syncs`.
- `PUT /api/v1/catalog`: reemplaza el catálogo completo de la organización.
- `GET /api/v1/catalog`: lo devuelve.
- Página **Catálogo** del panel, solo lectura.
- Servicio `catalog.Service.FindActive`, que usará `f1a-03-pedidos`.

**Fuera de alcance:** editar productos desde el panel, variantes, inventario,
productos digitales, validación descargando la página (F2), herramienta de
línea de comandos (F1b).

**Depende de:** `f1a-01-tienda`.

## Capabilities

### New Capabilities

- `catalogo`: catálogo de productos de una tienda y su sincronización.

### Modified Capabilities

Ninguna.

## Impact

- Código nuevo: `internal/feature/catalog/`, `web/pages/Catalog/Index.tsx`.
- Modifica: `internal/feature/apiv1/` (rutas, handler, test de spec),
  `docs/openapi.yaml`, `docs/api.md`.
- Archivos compartidos: `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/catalog.go` y su golden,
  `internal/platform/permission/legacy.go`, `web/lib/permissions.ts`, menú lateral.
- Migración: `310`.
- Dependencias nuevas: ninguna.
- Decisiones: ADR-0003, ADR-0005.
