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

Una API key no es un usuario. Para que los servicios existentes funcionen sin cambios (claves foráneas, registro de auditoría), el middleware presenta al servicio como usuario al **creador de la key** y marca la petición con la key concreta (`authctx.APIKey` y `scope.Scope.APIKeyID`). Consecuencias:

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
| `GET /api/v1/openapi.yaml` | `read` | Este contrato. |
| `GET /api/v1/catalog` | `read` | Productos activos, ordenados por `id`. `include_archived=true` incluye los archivados. |
| `PUT /api/v1/catalog` | `read_write` | Reemplaza el catálogo activo. Lista de 1 a 5000 productos, cuerpo de hasta 5 MiB. |

### Catálogo

`PUT /api/v1/catalog` reemplaza el catálogo activo de la organización. La respuesta es `{"data": {"created", "updated", "unchanged", "archived", "total"}}`. Cada producto exige `id`, `name` y `price` (entero en pesos, de 1 a 999999999999). `url` e `image_url`, si vienen, son URL absolutas `http` o `https`. `id` admite letras, dígitos y `. _ : -`, hasta 100 caracteres.

Un producto puede traer `options` (opcional, hasta 5): por ejemplo `[{"name":"Talla","values":[{"name":"S"},{"name":"XL","price_delta":2000}]}]`. Cada opción tiene de 1 a 50 valores; los nombres (de 1 a 50 caracteres, únicos dentro del producto o de la opción) se comparan exactos. `price_delta` es un entero con signo (0 si falta) que se suma al precio del producto; la combinación más barata debe costar al menos 1 y la más cara no puede superar 999999999999. `GET /api/v1/catalog` devuelve `options` como `[]` cuando no hay. Cambiar opciones, valores, modificadores o su orden cuenta como `updated`.

La validación es todo o nada: si algún producto es inválido, hay identificadores repetidos, la lista está vacía o supera 5000, la respuesta es `422 validation_failed` y el catálogo no cambia. Un campo que la API no define (por ejemplo `precio`) también es `422`. Un cuerpo de más de 5 MiB es `413 payload_too_large`. Un JSON mal formado es `400`.

`GET /api/v1/catalog` devuelve `{"data": [ ... ], "total": N}`. Sin parámetros solo vienen los activos. `include_archived=true` agrega los archivados, con `archived_at`. El precio y el nombre que usa el checkout salen de aquí, nunca del navegador del comprador.

## Respuestas

Éxito: `{"data": ...}`; las listas añaden `"meta"` o `"total"` según el endpoint.

```json
{"data": {"organization": {"id": "…", "name": "…", "slug": "…"}, "api_key": {"…": "…"}}}
```

## Errores

**Todos** los errores son JSON con el mismo formato, también 401, 404, 405 y 429:

```json
{"error": {"code": "validation_failed", "message": "Los datos enviados no son válidos.",
           "fields": {"products.0.price": "Debe ser un entero positivo"}, "request_id": "…"}}
```

`code` es estable y apto para programar; `message` es legible (español); `fields` solo aparece en 422; `request_id` coincide con la cabecera `X-Request-ID` (indícalo al pedir soporte).

| HTTP | `code` | Cuándo |
|------|--------|--------|
| 400 | `bad_request` | JSON inválido, cuerpo vacío, campo desconocido, más de un objeto. |
| 401 | `missing_api_key` · `invalid_api_key` · `api_key_revoked` · `api_key_expired` | Falta, no existe, fue revocada (o su creador ya no es administrador) o expiró. Incluye `WWW-Authenticate: Bearer`. |
| 403 | `insufficient_scope` | Key de solo lectura en un endpoint de escritura. |
| 404 | `not_found` | El recurso no existe **en tu organización** (no se distingue de uno de otra organización). |
| 405 | `method_not_allowed` | Método no soportado en esa ruta. |
| 413 | `payload_too_large` | Cuerpo demasiado grande. |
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

# Leer el catálogo
curl -s -H "Authorization: Bearer $KEY" $API/catalog

# Reemplazar el catálogo (key read_write)
curl -s -X PUT $API/catalog \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"products":[{"id":"polera","name":"Polera","price":13990}]}'

# Descargar el contrato OpenAPI
curl -s -H "Authorization: Bearer $KEY" $API/openapi.yaml -o openapi.yaml
```

## Para quien mantiene el producto

- Código: `internal/feature/apikey/` (claves, pantalla `/settings/api-keys`, middleware de autenticación) e `internal/feature/apiv1/` (rutas, DTO y handlers de `/api/v1`). Migración `190_api_keys`.
- Añadir un endpoint: registra la ruta en `apiv1.RegisterRoutes` (las de escritura dentro del grupo con `apikey.RequireWrite`), reutiliza el service del feature (nunca dupliques reglas), usa `httpx.WriteAPIError`/`WriteAPIValidationError` y **documéntalo en `docs/openapi.yaml`**: `TestRoutesMatchOpenAPI` falla si una ruta de `/api/v1` no está en el spec o viceversa.
- Toda consulta que use `scope.RequireOrg` queda filtrada por la organización de la key; añade un test de aislamiento entre dos organizaciones.
- La key no aplica límites por plan: hoy ningún plan define un tope de API keys.
