# Registro de auditoría

Cada organización tiene un historial de sus acciones administrativas, visible para sus
`owner` y `admin` en **Configuración -> Auditoría** (`/settings/audit`). Responde a
"quién hizo qué, cuándo y desde dónde" sin tocar la base de datos.

## Tres registros distintos

| Registro | Tabla | Alcance | Qué guarda | Dónde se ve |
|----------|-------|---------|-----------|-------------|
| Auditoría de la organización | `audit_log` | por organización (`org_id`) | acciones administrativas (este documento) | `/settings/audit` |
| Eventos de autenticación | `auth_events` | por usuario | logins, cambios de contraseña/correo, 2FA, sesiones, impersonación | `/account?tab=security` (sus propios eventos) |
| Transiciones de estado | `entity_state_events` | por organización | estado anterior/nuevo de una entidad con *snapshot* | no tiene pantalla |

**Decisión sobre `entity_state_events`:** se mantiene tal cual y la vista **no** la
unifica. Tiene otro propósito (reconstruir el estado de una entidad) y otro formato
(`from_state`/`to_state` + snapshot). En cambio, los cambios de `client` (crear, editar,
archivar, restaurar) se registran **en los dos**: `entity_state_events` como antes y
`audit_log` con la acción nueva, de modo que la pantalla de auditoría muestre una sola
línea de tiempo sin leer dos tablas. Un feature nuevo solo necesita `audit_log`.

## Esquema (`audit_log`, migración `175`)

| Columna | Descripción |
|---------|-------------|
| `id` | UUID en texto |
| `org_id` | FK a `organizations(id) ON DELETE CASCADE` |
| `actor_type` | `user`, `api_key` o `system` |
| `actor_id` | id del usuario o de la API key (sin FK: el registro sobrevive a su borrado) |
| `actor_label` | email (usuario) o nombre (API key) **congelado** al momento del evento |
| `impersonator_id` | admin de plataforma, si la acción ocurrió en una sesión de soporte |
| `action` | código `entidad.verbo`, p. ej. `member.invited` |
| `entity_type`, `entity_id` | entidad afectada |
| `metadata` | `JSONB` con datos pequeños (campos cambiados, nombres, roles) |
| `ip_address` | IP real del cliente (`internal/platform/clientip`) |
| `occurred_at` | `TIMESTAMPTZ` en UTC |

Índices: `(org_id, occurred_at DESC, id DESC)` para listar, `(org_id, action, ...)` y
`(org_id, actor_id, ...)` para los filtros y `(occurred_at)` para la retención.

## Qué se registra

| Feature | Acciones |
|---------|----------|
| `organization` (miembros) | `member.invited`, `invitation.revoked`, `invitation.accepted`, `member.removed`, `member.role_changed` |
| `organization` (configuración) | `organization.updated` (solo los **nombres** de los campos), `organization.module_changed`, `organization.flag_changed`, `organization.logo_updated`, `organization.logo_removed` |
| `organization` (impuestos) | `tax_rate.created`, `tax_rate.updated`, `tax_rate.deleted`, `tax_rate.default_set` |
| `client` | `client.created`, `client.updated` (campos cambiados), `client.archived`, `client.restored` |
| `apikey` | `api_key.created`, `api_key.revoked` |

Limitaciones conocidas:

- **Borrado de la organización:** `audit_log` se borra en cascada con ella, así que
  `organization.deleted` no puede quedar en la tabla. `DeleteOrg` lo deja en el log de la
  aplicación (`slog`, nivel `WARN`, `audit: organization deleted`) con la organización,
  el actor, la impersonación y la IP.
- Los metadatos nunca llevan tokens, contraseñas ni claves: `audit.SanitizeMetadata`
  descarta cualquier clave que contenga `password`, `token`, `secret`, `api_key`, `hash`,
  etc. Para ediciones se guardan los **nombres** de los campos cambiados, no los valores.

## Registrar un evento desde un feature nuevo

1. Declara la acción en `internal/platform/audit/actions.go` (constante y `AllActions`).
2. Agrega su etiqueta en español en `web/lib/audit.ts` (`AUDIT_ACTION_LABELS`); un test de
   Go (`TestEveryActionHasFrontendLabel`) falla si falta.
3. Inyecta el `*audit.Recorder` en tu service (`audit.NewRecorder(db)`) y llama, tras el
   cambio de negocio:

```go
s.audit.Record(ctx, audit.Entry{
    Action:     audit.ActionWidgetCreated,
    EntityType: "widget",
    EntityID:   w.ID,
    Metadata:   map[string]any{"name": w.Name},
})
```

La organización, el actor (usuario autenticado), el impersonador de soporte y la IP salen
del `context.Context`. Un `*audit.Recorder` nil es válido y no hace nada (tests, CLIs).
`Entry` permite sobrescribir `OrgID`, `Actor` e `IP` cuando el contexto no los tiene (p. ej.
aceptar una invitación, cuando el usuario aún no tiene organización activa).

**Un fallo de `Record` no rompe la operación**: se loguea (`audit: record failed`) y la
operación continúa. Si el evento debe ser atómico con el cambio, usa
`RecordTx(ctx, tx, entry)`, que devuelve el error para que hagas *rollback*.

### Actores que no son usuarios

`actor_type` admite `user`, `api_key` y `system`. El actor se resuelve en este orden:
`Entry.Actor` explícito, `audit.WithActor(ctx, ...)`, la API key del contexto
(`authctx.APIKeyFromContext`, que deja el middleware de `internal/feature/apikey`) y, por
último, el usuario autenticado. Así las escrituras por `/api/v1` (que llevan al creador de
la key como usuario por las FK) quedan atribuidas a la credencial, no a su creador. Sin
usuario ni actor, el evento se registra como `system`. La impersonación solo se anota
cuando actúa un usuario.

La IP la deja en el contexto el middleware `audit.RequestContext` (registrado en
`internal/platform/server/router.go`). `auth_events` usa la misma IP cuando quien llama
no la conoce.

## Pantalla y exportación

- Tabla cronológica (más reciente primero): fecha (zona `America/Santiago`), actor (con la
  marca "vía soporte" si hubo impersonación), acción, entidad con enlace cuando existe una
  pantalla y IP.
- Filtros: acción, actor y rango de fechas (días calendario del tenant; "hasta" incluye el
  día completo). Paginación con `page` y `page_size`.
- **Exportar CSV** (`/settings/audit/export.csv`) con los mismos filtros: hasta
  `ExportMaxRows` (10 000) filas, las más recientes primero; si se corta, la respuesta lleva
  `X-Export-Truncated: true`. Incluye BOM UTF-8 para Excel y neutraliza la inyección de
  fórmulas (celdas que empiezan con `=`, `+`, `-`, `@`, tab o retorno de carro llevan un
  apóstrofo delante).
- Acceso: solo `owner` y `admin` de la organización activa (`member` recibe 403). Toda
  consulta filtra por `org_id` en el SQL, con la organización tomada del contexto y nunca de
  parámetros de la URL.

## Retención

`AUDIT_RETENTION_DAYS` (por defecto `0` = conservar siempre). Con un valor mayor que 0 se
registra el job `audit.log-retention` en el scheduler de `internal/platform/jobs` (corre
cada 24 h, borra por lotes los eventos anteriores al corte, de todas las organizaciones y
con un *advisory lock* para que corra en una sola réplica). Requiere `JOBS_ENABLED=true`.
`auth_events` y `entity_state_events` no se ven afectados.

## Actividad de seguridad de la cuenta

`/account?tab=security` muestra los últimos eventos de `auth_events` del propio usuario
(inicios de sesión, intentos fallidos, cambios de contraseña o correo, 2FA, sesiones
cerradas y accesos de soporte, con la leyenda "Un administrador de soporte accedió a tu
cuenta"), con fecha e IP. Las etiquetas están en `eventTypeLabels`
(`internal/feature/auth/dto.go`); un test exige una etiqueta por cada tipo de evento.
