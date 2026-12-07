# API pública `/api/v1`

API REST JSON para integrar sistemas externos con **una organización**. Se autentica con **API keys** que un propietario o administrador crea en **Configuración → API keys**. El contrato está en [`openapi.yaml`](openapi.yaml) (OpenAPI 3.1) y se sirve en `GET /api/v1/openapi.yaml` (requiere una key válida).

## Autenticación

Cabecera `Authorization: Bearer <api key>` en cada petición:

```bash
curl -H "Authorization: Bearer ak_XXXXXXXX..." https://tu-dominio.cl/api/v1/me
```

- La API **solo** acepta API keys. Las cookies de sesión del navegador se ignoran (y por eso no aplica CSRF en `/api/`).
- Formato: `ak_` + 43 caracteres (256 bits aleatorios, `crypto/rand`). El prefijo `ak_` es neutro y reconocible (útil para escáneres de secretos); no depende del nombre del producto.
- La clave completa se muestra **una sola vez**, al crearla. En la base de datos solo se guarda su hash SHA-256 y los primeros 11 caracteres (el «prefijo visible» de la pantalla). Si se pierde, se revoca y se crea otra.
- Una key pertenece a **una organización** y solo ve y modifica los datos de esa organización.
- Una key deja de funcionar al instante cuando se **revoca**, cuando **expira** (fecha opcional al crearla) o cuando la persona que la creó deja de ser propietario/administrador de la organización (`401 api_key_revoked`).
- `last_used_at` (columna «Último uso») se actualiza como máximo una vez por minuto por key.

### Quién es el «actor» de una petición

Una API key no es un usuario. Para que los servicios existentes funcionen sin cambios (claves foráneas como `clients.created_by`, registro de auditoría), el middleware presenta al servicio como usuario al **creador de la key** y marca la petición con la key concreta (`authctx.APIKey` y `scope.Scope.APIKeyID`). Consecuencias:

- Los registros creados por la API figuran a nombre del usuario que creó la key.
- Para distinguir una acción hecha por la API de una hecha por esa persona en la web, el código que audita debe mirar `scope.Scope.APIKeyID` (vacío en sesiones web).
- El rol de organización de una petición de API es el pseudo-rol `api_key` (nunca `owner`/`admin`): los permisos web por rol (claves de `internal/platform/permission`) no se aplican: el pseudo-rol no tiene ninguno; la autorización de la API es el **alcance** de la key.
- Una petición hecha con una key nunca puede gestionar API keys.

## Alcances

| Alcance | Permite |
|---------|---------|
| `read` | Solo `GET`. |
| `read_write` | `GET` y los endpoints de escritura (`POST`, `PATCH`, `PUT`). |

Una key `read` que llama a un endpoint de escritura recibe `403 insufficient_scope`.

## Endpoints

| Método y ruta | Alcance | Descripción |
|---------------|---------|-------------|
| `GET /api/v1/me` | `read` | Organización y datos de la key en uso. |
| `GET /api/v1/clients` | `read` | Lista clientes activos (`q`, `type`, `page`, `per_page`). |
| `GET /api/v1/clients/{id}` | `read` | Un cliente (también archivado; ver `status`). |
| `POST /api/v1/clients` | `read_write` | Crea un cliente (`201` + `Location`). |
| `PATCH /api/v1/clients/{id}` | `read_write` | Actualización parcial. |
| `POST /api/v1/clients/{id}/archive` | `read_write` | Archiva (idempotente). |
| `POST /api/v1/clients/{id}/restore` | `read_write` | Restaura (idempotente). |
| `GET /api/v1/openapi.yaml` | `read` | Este contrato. |
| `GET /api/v1/catalog` | `read` | Productos activos, ordenados por `id`. `include_archived=true` incluye los archivados. |
| `PUT /api/v1/catalog` | `read_write` | Reemplaza el catálogo activo. Lista de 1 a 5000 productos, cuerpo de hasta 5 MiB. |

Las reglas de negocio son las del producto (se reutiliza el mismo servicio): nombre obligatorio, tipo `persona_natural` o `empresa`, identificador fiscal obligatorio para empresas, al menos un teléfono o correo de contacto, un solo contacto de facturación, país en ISO 3166-1 alfa-2, etc.

### Datos que la API no expone

Las **notas internas** (del cliente y de cada sede), `custom_data`, el origen (`source_id`), la tasa de impuesto de las sedes y `created_by` no forman parte de los DTO de la API. Tampoco se pueden enviar: los campos desconocidos se rechazan con `400` (así un error de tipeo no se ignora en silencio). Un `PATCH` conserva las notas internas existentes.

### PATCH

Los campos omitidos conservan su valor. `locations` y `contacts`, si se envían, **reemplazan la lista completa**: los elementos con un `id` existente se actualizan, los sin `id` se crean y los ausentes se eliminan. Un cliente archivado no se puede editar (`409 client_archived`); restáuralo primero.

## Respuestas

Éxito: `{"data": ...}`; las listas añaden `"meta"`.

```json
{"data": {"id": "…", "type": "empresa", "name": "Acme SpA", "status": "active", "…": "…"}}
```

### Paginación

`GET /clients?page=2&per_page=50` (`per_page` de 1 a 100, por defecto 25; `page` desde 1). Respuesta:

```json
{"data": [ … ], "meta": {"page": 2, "per_page": 50, "total": 137, "total_pages": 3}}
```

`q` busca por nombre, identificador fiscal y datos de contacto; `type` filtra por `persona_natural` o `empresa`. El orden es el de última modificación, más reciente primero. La lista incluye solo clientes activos.

### Catálogo

`PUT /api/v1/catalog` reemplaza el catálogo activo de la organización. La respuesta es `{"data": {"created", "updated", "unchanged", "archived", "total"}}`. Cada producto exige `id`, `name` y `price` (entero en pesos, de 1 a 999999999999). `url` e `image_url`, si vienen, son URL absolutas `http` o `https`. `id` admite letras, dígitos y `. _ : -`, hasta 100 caracteres.

La validación es todo o nada: si algún producto es inválido, hay identificadores repetidos, la lista está vacía o supera 5000, la respuesta es `422 validation_failed` y el catálogo no cambia. Un campo que la API no define (por ejemplo `precio`) también es `422`. Un cuerpo de más de 5 MiB es `413 payload_too_large`. Un JSON mal formado es `400`.

`GET /api/v1/catalog` devuelve `{"data": [ ... ], "total": N}`. Sin parámetros solo vienen los activos. `include_archived=true` agrega los archivados, con `archived_at`. El precio y el nombre que usa el checkout salen de aquí, nunca del navegador del comprador.

## Errores

**Todos** los errores son JSON con el mismo formato, también 401, 404, 405 y 429:

```json
{"error": {"code": "validation_failed", "message": "Los datos enviados no son válidos.",
           "fields": {"tax_id": "El identificador fiscal es obligatorio para empresas"}, "request_id": "…"}}
```

`code` es estable y apto para programar; `message` es legible (español); `fields` solo aparece en 422; `request_id` coincide con la cabecera `X-Request-ID` (indícalo al pedir soporte).

| HTTP | `code` | Cuándo |
|------|--------|--------|
| 400 | `bad_request` | JSON inválido, cuerpo vacío, campo desconocido, más de un objeto. |
| 401 | `missing_api_key` · `invalid_api_key` · `api_key_revoked` · `api_key_expired` | Falta, no existe, fue revocada (o su creador ya no es administrador) o expiró. Incluye `WWW-Authenticate: Bearer`. |
| 403 | `insufficient_scope` | Key de solo lectura en un endpoint de escritura. |
| 404 | `not_found` | El recurso no existe **en tu organización** (no se distingue de uno de otra organización). |
| 405 | `method_not_allowed` | Método no soportado en esa ruta. |
| 409 | `client_archived` | Editar un cliente archivado. |
| 413 | `payload_too_large` | Cuerpo de más de 1 MiB. |
| 415 | `unsupported_media_type` | `Content-Type` distinto de `application/json`. |
| 422 | `validation_failed` | Datos inválidos; ver `fields`. |
| 429 | `rate_limited` | Superaste el límite; ver `Retry-After`. |
| 500 | `internal_error` | Error del servidor. |

## Rate limit

Por **API key** (no por IP): `API_RATE_LIMIT_PER_MIN` peticiones por minuto (120 por defecto), con ventana deslizante. Al excederlo: `429` con `Retry-After` (segundos) y las cabeceras `X-RateLimit-*`. Antes de validar la key se aplica además un tope por IP, 10 veces mayor, solo para frenar inundaciones de claves inválidas. Con `RATE_LIMIT_STORE=postgres` los contadores se comparten entre réplicas (ver README).

## Ejemplos con curl

```bash
export API=https://tu-dominio.cl/api/v1
export KEY=ak_XXXXXXXX...

# Organización y key en uso
curl -s -H "Authorization: Bearer $KEY" $API/me

# Listar y buscar
curl -s -H "Authorization: Bearer $KEY" "$API/clients?q=acme&per_page=10"

# Crear (key read_write)
curl -s -X POST $API/clients \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{
    "type": "empresa",
    "name": "Acme",
    "legal_name": "Acme SpA",
    "tax_id": "76.086.428-5",
    "address": {"street_1": "Av. Providencia 123", "city": "Santiago", "country": "CL"},
    "primary_contact": {"name": "Ana Pérez", "email": "ana@acme.cl", "phone": "+56911112222"},
    "locations": [{"name": "Casa matriz", "address": {"street_1": "Av. Providencia 123", "country": "CL"}}]
  }'

# Actualizar solo el nombre
curl -s -X PATCH $API/clients/<id> \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"name": "Acme Chile"}'

# Archivar / restaurar
curl -s -X POST -H "Authorization: Bearer $KEY" $API/clients/<id>/archive
curl -s -X POST -H "Authorization: Bearer $KEY" $API/clients/<id>/restore

# Descargar el contrato OpenAPI
curl -s -H "Authorization: Bearer $KEY" $API/openapi.yaml -o openapi.yaml
```

## Para quien mantiene el producto

- Código: `internal/feature/apikey/` (claves, pantalla `/settings/api-keys`, middleware de autenticación) e `internal/feature/apiv1/` (rutas, DTO y handlers de `/api/v1`). Migración `190_api_keys`.
- Añadir un endpoint: registra la ruta en `apiv1.RegisterRoutes` (las de escritura dentro del grupo con `apikey.RequireWrite`), reutiliza el service del feature (nunca dupliques reglas), usa `httpx.WriteAPIError`/`WriteAPIValidationError` y **documéntalo en `docs/openapi.yaml`**: `TestRoutesMatchOpenAPI` falla si una ruta de `/api/v1` no está en el spec o viceversa.
- Toda consulta que use `scope.RequireOrg` queda filtrada por la organización de la key; añade un test de aislamiento entre dos organizaciones (ver `internal/feature/apiv1/api_test.go`).
- La key no aplica límites por plan: hoy ningún plan define un tope de API keys.
