# Asistente de IA

Puerto de IA del opencarrito: un asistente LLM con **drivers intercambiables** que genera borradores de texto (resúmenes, redacciones) a partir de datos que el usuario ya puede ver. Vive en `internal/feature/assistant/` y viene con un caso de uso real, **`client_summary`** (resumen de la ficha de un cliente), que sirve de plantilla para los tuyos.

Principios: la IA nunca decide ni escribe sola (el resultado es texto editable que la persona revisa), no se guarda ni el prompt ni el texto generado, y todo está acotado por organización, permiso, tope mensual y rate limit.

## Activarlo

El módulo está **apagado por defecto**: sin driver ni API key no se registran rutas y la ficha de cliente no muestra el botón.

```env
ASSISTANT_DRIVER=anthropic
ASSISTANT_API_KEY=sk-ant-...
# opcional
ASSISTANT_MODEL=claude-opus-5-5
```

| Variable | Por defecto | Qué hace |
|---|---|---|
| `ASSISTANT_DRIVER` | vacío | `anthropic`, `fake`, `log` u `off`. Vacío = `anthropic` si hay `ASSISTANT_API_KEY`, si no apagado. |
| `ASSISTANT_API_KEY` | vacío | Clave de la API de Anthropic. Nunca se registra en logs ni en errores. |
| `ASSISTANT_MODEL` | `claude-opus-5-5` | Modelo. Ver «Coste». |
| `ASSISTANT_BASE_URL` | `https://api.anthropic.com` | Solo para proxys o pruebas. |
| `ASSISTANT_TIMEOUT` | `30s` | Timeout de cada llamada al proveedor. |
| `ASSISTANT_RATE_LIMIT_PER_MIN` | `20` | Peticiones por minuto y usuario. |
| `ASSISTANT_MONTHLY_CAP` | `0` | Usos por mes y organización (`0` = sin tope). |

`Config.Validate` rechaza: un driver desconocido, `anthropic` sin `ASSISTANT_API_KEY`, `fake`/`log` con `APP_ENV=production` (devolverían texto de relleno a usuarios reales), timeout o rate limit no positivos con el módulo encendido y un tope negativo.

Quién puede usarlo: el permiso **`assistant.use`** (owner y admin; los miembros no, porque cada uso cuesta dinero). Se reparte en `internal/platform/permission/legacy.go` y funciona con roles personalizados cuando existan. La ruta responde 403 JSON sin el permiso; la ficha oculta el botón.

## Drivers

| Driver | Uso | Notas |
|---|---|---|
| `anthropic` | producción | `POST /v1/messages` por HTTP directo (`net/http`, sin SDK). Cabeceras `x-api-key` y `anthropic-version: 2023-06-01`. |
| `fake` | tests y desarrollo | Determinista, sin red, con conteo de tokens fijo (120 entrada / 60 salida). |
| `log` | desarrollo | No llama a nadie; registra solo metadatos (`use_case`, bytes del prompt), nunca el contenido. |

Detalles del driver Anthropic: envía `output_config.effort = "low"` (borradores cortos), no manda `temperature`/`top_p`/`top_k` (los modelos actuales los rechazan con 400) ni `thinking` (piensa de forma adaptativa por defecto). `max_tokens` por defecto 4096, porque incluye el razonamiento. Clasificación de errores: red, timeout, 408, 409, 429 y 5xx/529 son **reintentables** (el handler responde 503); el resto de 4xx y un `stop_reason: "refusal"` son **permanentes** (502). Una respuesta sin texto (por ejemplo, `max_tokens` agotado pensando) se trata como reintentable y no cuenta como uso.

### Añadir un driver nuevo

1. Crea `driver_<nombre>.go` con un tipo que implemente `LLM` (`Complete(ctx, Request) (Response, error)`). Devuelve `Response.InputTokens/OutputTokens` y clasifica los fallos con `NewRetryableError` / `NewPermanentError`.
2. Agrega su constante en `internal/platform/config/assistant.go`, acéptala en `validateAssistant` y ajusta `newLLM` en `assistant.go`.
3. Escribe su `_test.go` con `httptest` (éxito, 429/5xx, 4xx, timeout, tokens). No hagas llamadas reales en los tests.

## Coste, tope y registro de uso

Cada completion exitosa inserta una fila en `assistant_usages` (migración 215): organización, usuario, caso de uso, tokens de entrada y salida y fecha. **No** se guarda el prompt ni el texto generado. Las llamadas fallidas no se registran ni cuentan para el tope.

El **tope mensual** (mes calendario UTC) lo resuelve el puerto `CapProvider`:

```go
type CapProvider interface {
    MonthlyCap(ctx context.Context, orgID string) (int, error) // 0 = sin tope
}
```

La implementación por defecto, `FixedCap`, lee `ASSISTANT_MONTHLY_CAP` y aplica el mismo valor a toda organización. Para un tope **por plan**, implementa el puerto leyendo el plan de la organización y pásalo en `assistant.New(db, cfg, assistant.Options{Caps: miProveedor})` en `cmd/api/main.go`. Un error del proveedor bloquea el uso (falla cerrado). La comprobación no es atómica con el registro: dos peticiones simultáneas pueden pasar el tope por una unidad.

Modelo y coste (precios por millón de tokens de entrada/salida, vigentes al escribir esto; verifícalos en la documentación de Anthropic):

| `ASSISTANT_MODEL` | Entrada / salida | Cuándo |
|---|---|---|
| `claude-opus-5-5` (defecto) | $4 / $20 | Máxima calidad. |
| `claude-sonnet-5-5` | $2 / $10 | Buen equilibrio para borradores. |
| `claude-haiku-5-5` | $0.10 / $0.50 | Volumen alto o tareas simples. |

## Seguridad y privacidad

- **Datos mínimos:** la fuente de contexto arma el prompt campo a campo; nunca reenvía el DTO de la UI. En `client_summary` viajan nombre, razón social, tipo, direcciones, sedes y nombre/cargo de contactos; **no** viajan el identificador fiscal, los teléfonos ni los correos.
- **Redacción por permiso:** las notas internas solo se incluyen si quien genera tiene `client.view_internal_notes`, la misma regla que redacta la ficha en el servidor.
- **Inyección de prompt:** el contenido del usuario va dentro de un bloque `<datos>…</datos>`; se neutralizan los `<` y `>` de los valores para que no puedan cerrar el bloque, se colapsan los saltos de línea, se acota el largo por línea y total, y el system prompt ordena tratarlos como información y no como instrucciones.
- **Aislamiento:** toda consulta usa `scope.RequireOrg(ctx)`; el repositorio ignora cualquier `OrgID` que venga en el registro.
- **Logs:** a nivel info nunca aparece la API key ni el contenido del prompt.

## Endpoint

`POST /assistant/generate` (sesión, organización activa, CSRF, permiso `assistant.use`, rate limit por usuario). Cuerpo JSON:

```json
{ "useCase": "client_summary", "referenceId": "<id del cliente>" }
```

Respuesta 200: `{ "text": "...", "disclaimer": "..." }`. Errores: `{ "error": "<código>", "message": "<texto en español>" }`:

| Estado | `error` | Cuándo |
|---|---|---|
| 400 | `invalid_use_case`, `reference_required`, `invalid_body` | petición inválida |
| 401 / 403 | `unauthorized`, `organization_required`, `forbidden` | sin sesión, sin organización o sin permiso |
| 404 | `assistant_disabled`, `not_found` | módulo apagado (la ruta ni se registra) o recurso inexistente / de otra organización |
| 429 | `monthly_cap_reached`, `too_many_requests` | tope mensual o rate limit |
| 502 / 503 | `provider_rejected`, `provider_unavailable` | fallo permanente o transitorio del proveedor |

## Añadir un caso de uso nuevo

Ejemplo: `invoice_note` sobre otra feature.

1. **Constante** en `llm.go`: `const UseCaseInvoiceNote UseCase = "invoice_note"`.
2. **Prompt versionado** en `prompts.go`: una entrada en `promptSpecs` con `Version`, `System` (termina con `injectionGuard`), `Disclaimer` e `Intro`, y una constante `invoiceNotePromptVersion`. Súbela cuando el texto cambie de forma relevante.
3. **Fuente de contexto** en la feature dueña del recurso (`internal/feature/<feature>/assistant_context.go`), implementando `assistant.ContextSource` (`UseCase()` y `Context(ctx, referenceID) (assistant.Context, error)`). Referencia: `internal/feature/client/assistant_context.go`. Reglas: reutiliza el servicio de la feature (ya filtra por organización), devuelve `assistant.ErrNotFound` si no existe, arma los campos a mano, respeta lo que ese usuario puede ver y deja fuera los datos innecesarios.
4. **Registro** en `cmd/api/main.go`: `assistantFeature.Service.RegisterSource(<feature>.NewAssistantSource(<feature>Feature.Service))`.
5. **Frontend:** amplía `AssistantUseCase` en `web/lib/assistant-api.ts`, expón una prop `assistant: { enabled }` en la página (módulo encendido **y** `assistant.use`, como `assistantProps` en client) y monta `<AssistantDraftPanel useCase="..." referenceId={...} />`.
6. **Tests:** la fuente (con aislamiento entre dos organizaciones y, si hay datos redactables, la redacción por permiso) y el prompt (versión y delimitación).

La migración de `assistant_usages` no necesita cambios: `use_case` es texto libre a propósito.

## Qué no incluye

Chat multi-turno, streaming, herramientas (tool use), caché de prompts ni reintentos automáticos: cada caso de uso es una sola llamada y quien la dispara decide si reintentar (el panel ofrece «Regenerar»). Tampoco usa los `fallbacks` server-side de Anthropic para rechazos de seguridad: un rechazo se reporta como error permanente.
