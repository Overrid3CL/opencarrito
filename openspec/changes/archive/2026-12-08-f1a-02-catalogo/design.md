# Design

## Context

La base ya tiene la API `/api/v1` autenticada con API keys
(`internal/feature/apikey`, `internal/feature/apiv1`), con límite por clave, el
sobre de errores y un test que compara rutas con `docs/openapi.yaml`. Este
change agrega un recurso a esa API; no crea una superficie nueva.

## Goals / Non-Goals

**Goals:**
- Sincronización atómica, idempotente y segura ante concurrencia.
- Una función de lectura por lote para crear pedidos.

**Non-Goals:**
- Paginación de `GET /api/v1/catalog` (máximo 5000 productos).
- Historial de precios.

## Decisions

### Migración `310_catalog.sql`

En `internal/feature/catalog/migrations/310_catalog.sql`. Esquema congelado:

```sql
CREATE TABLE IF NOT EXISTS catalog_products (
    org_id       TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    product_id   TEXT        NOT NULL,
    name         TEXT        NOT NULL,
    price        BIGINT      NOT NULL CHECK (price BETWEEN 1 AND 999999999999),
    currency     TEXT        NOT NULL DEFAULT 'CLP' CHECK (currency = 'CLP'),
    url          TEXT        NOT NULL DEFAULT '',
    image_url    TEXT        NOT NULL DEFAULT '',
    description  TEXT        NOT NULL DEFAULT '',
    max_quantity INTEGER     CHECK (max_quantity IS NULL OR max_quantity BETWEEN 1 AND 999),
    archived_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (org_id, product_id)
);

CREATE TABLE IF NOT EXISTS catalog_syncs (
    id             TEXT        PRIMARY KEY,
    org_id         TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    api_key_id     TEXT,
    created_count  INTEGER     NOT NULL,
    updated_count  INTEGER     NOT NULL,
    unchanged_count INTEGER    NOT NULL,
    archived_count INTEGER     NOT NULL,
    total_count    INTEGER     NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_catalog_syncs_org ON catalog_syncs(org_id, created_at DESC);
```

El catálogo es compartido entre modo de prueba y real (ADR-0003): no lleva `livemode`.

### `internal/feature/catalog` — interfaz para otras features

```go
package catalog

const (
	PermView    = "catalog.view"
	MaxProducts = 5000
)

type Product struct {
	ID          string
	Name        string
	Price       amount.Minor
	URL         string
	ImageURL    string
	Description string
	MaxQuantity *int       // nil = sin tope propio
	ArchivedAt  *time.Time // nil = activo
	UpdatedAt   time.Time
}

type SyncResult struct {
	Created, Updated, Unchanged, Archived, Total int
}

// Sync replaces the active catalog of sc.OrgID. products must already be valid.
func (s *Service) Sync(ctx context.Context, sc scope.Scope, products []Product) (SyncResult, error)

// List returns the catalog ordered by product id.
func (s *Service) List(ctx context.Context, orgID string, includeArchived bool) ([]Product, error)

// FindActive returns the ACTIVE products among ids, keyed by id.
// Unknown or archived ids are simply absent from the map.
func (s *Service) FindActive(ctx context.Context, orgID string, ids []string) (map[string]Product, error)
```

`FindActive` queda congelada: la usa `f1a-03-pedidos`.

### Algoritmo de `Sync`

Todo dentro de **una** transacción:

1. `SELECT pg_advisory_xact_lock(hashtext('catalog:' || $1))` con el `org_id`.
   Serializa las sincronizaciones de una misma organización.
2. Leer todos los productos de la organización (activos y archivados) a un mapa.
3. Clasificar en Go cada producto recibido: **nuevo** (no existe), **cambiado**
   (existe y difiere en algún campo, o estaba archivado) o **igual**.
4. Insertar los nuevos y actualizar los cambiados en lotes de 500 filas con
   `INSERT … ON CONFLICT (org_id, product_id) DO UPDATE SET …, archived_at = NULL, updated_at = $now`.
   Los iguales no se tocan (así `updated_at` solo cambia cuando hay un cambio real).
5. Archivar: `UPDATE catalog_products SET archived_at = $now, updated_at = $now WHERE org_id = $1 AND archived_at IS NULL AND product_id <> ALL($2)`.
   Para pasar listas a SQL sigue el patrón que ya usa la base (busca `ANY(` en `internal/`).
6. Insertar la fila de `catalog_syncs` (`api_key_id` = `sc.APIKeyID`).

### API

En `internal/feature/apiv1`:

- `routes.go`: `r.Get("/catalog", h.GetCatalog)` y, dentro del grupo con
  `apikey.RequireWrite`, `r.Put("/catalog", h.PutCatalog)`.
- `handler.go`: `NewHandler(clients *client.Service, catalog CatalogService)`,
  donde `CatalogService` es una interfaz local con `Sync` y `List`.
- `handler_catalog.go` y `request_catalog.go` (archivos nuevos).

Cuerpo de `PUT`:

```json
{
  "products": [
    {
      "id": "polera-negra",
      "name": "Polera negra",
      "price": 12990,
      "url": "https://polerasnunoa.cl/productos/polera-negra",
      "image_url": "https://polerasnunoa.cl/img/polera-negra.jpg",
      "description": "Algodón, corte regular.",
      "max_quantity": 5
    }
  ]
}
```

Obligatorios: `id`, `name`, `price`. El resto es opcional.

- Lectura: `http.MaxBytesReader` con 5 MiB (constante propia; **no** uses
  `maxBodyBytes` de `request.go`, que es 1 MiB). Si se supera → 413 `payload_too_large`.
- `json.Decoder` con `DisallowUnknownFields()`. JSON mal formado → 400 con
  `httpx.WriteAPIBadRequest`. Campo desconocido → 422 `validation_failed`.
- `price` se decodifica a `amount.Minor` (su `UnmarshalJSON` ya rechaza
  decimales y textos) y luego se exige `>= 1`.
- `id`: expresión `^[A-Za-z0-9._:-]{1,100}$`.
- `url`, `image_url`: vacío, o `url.Parse` con esquema `http`/`https`, host no
  vacío y largo ≤ 2000.
- Se devuelven como máximo 50 errores en `fields`; las claves tienen la forma
  `products[3].price`. Mensajes en español.

Respuestas:

```json
// PUT 200
{ "data": { "created": 2, "updated": 0, "unchanged": 0, "archived": 0, "total": 2 } }

// GET 200
{ "data": [ { "id": "polera-negra", "name": "Polera negra", "price": 12990, "currency": "CLP",
              "url": "…", "image_url": "…", "description": "…", "max_quantity": 5,
              "archived_at": null, "updated_at": "2026-12-06T12:00:00Z" } ],
  "total": 1 }
```

Se usa el envoltorio `dataResponse` que ya existe en `apiv1/dto.go`. Los
escenarios del spec que citan el cuerpo de `PUT` se refieren al contenido de `data`.

Documentar ambas operaciones en `docs/openapi.yaml` (lo exige
`TestRoutesMatchOpenAPI`) y en `docs/api.md`.

### Panel

- Permiso `catalog.view` (`Label: "Ver el catálogo"`, `Group: "catalog"`,
  `GroupLabel: "Catálogo"`), en `legacyAdminKeys` **y** `legacyMemberKeys`.
- Ruta `GET /catalog` en el grupo con organización activa (donde hoy se monta
  `client.RegisterRoutes`), con `appmw.RequirePermission(catalog.PermView)`.
- Página `web/pages/Catalog/Index.tsx`. Parámetros de URL: `q` (búsqueda),
  `status` (`active` por defecto, `archived`, `all`), `page`. 50 por página,
  filtrado y paginado en SQL (`ILIKE` sobre `name` y `product_id`). Reutiliza
  `web/components/list-page` y `list-pagination.tsx`.
- Precio con el formato `$12.990`: función `formatCLP(n: number): string` en
  `web/lib/clp.ts` (nueva, con test; no uses `web/lib/money.ts`).
- Ítem «Catálogo» en el menú lateral, visible con `catalog.view`. Sigue cómo
  está definido «Clientes» (busca `/clients` en `web/lib/nav-groups.ts`,
  `web/components/app-sidebar.tsx` e `internal/platform/httpx/nav.go`).

### Archivos

- **Crea:** `internal/feature/catalog/{catalog.go,model.go,permissions.go,repository.go,repository_postgres.go,service.go,handler.go,dto.go,routes.go}`
  con sus `_test.go`, `isolation_test.go`, `migrations/310_catalog.sql`,
  `internal/feature/apiv1/{handler_catalog.go,request_catalog.go,catalog_test.go}`,
  `web/pages/Catalog/Index.tsx`, `web/lib/clp.ts`, `web/lib/clp.test.ts`.
- **Modifica:** `internal/feature/apiv1/{routes.go,handler.go}`,
  `docs/openapi.yaml`, `docs/api.md`, y los archivos compartidos del `proposal.md`.

## Risks / Trade-offs

- **Reemplazo completo:** un build defectuoso que publique la mitad de los
  productos archiva la otra mitad. Mitigación: la lista vacía se rechaza y el
  panel muestra el resultado de la última sincronización. Volver a sincronizar lo corrige.
- **Bloqueo por organización:** dos builds simultáneos esperan uno al otro. Con
  5000 productos la sincronización dura menos de unos segundos.
- **`hashtext` puede colisionar entre organizaciones:** solo causa una espera
  innecesaria, nunca un resultado incorrecto.
