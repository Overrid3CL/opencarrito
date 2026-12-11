# Outbox de mensajes salientes

Cola persistente para mensajes que la aplicación debe entregar a terceros (correo y webhooks salientes; mañana WhatsApp o SMS) sin perderlos aunque el proveedor falle o el proceso se caiga. Implementa el patrón *transactional outbox*: la feature escribe el mensaje en la **misma transacción** que su cambio de negocio y un worker lo entrega después.

Código: `internal/feature/outbox/`. Tabla: `outbound_messages` (migración 230). Pantalla del operador: `/admin/outbox`. Canal `webhook`: [docs/webhooks.md](webhooks.md).

## Cuándo usar el outbox y cuándo enviar directo

| Usa el outbox | Envía directo (`mail.Mailer`) |
|---|---|
| Avisos que pueden esperar segundos o minutos: recordatorios de fin de prueba, resúmenes, notificaciones de negocio. | Correos que el usuario espera **al instante** para continuar: verificación de email, reseteo de contraseña, magic link, cambio de email. |
| Avisos que no deben perderse ni duplicarse si el proveedor está caído. | Mensajes que llevan **secretos** (tokens, enlaces firmados): el cuerpo del outbox se guarda en claro en la base. |
| Quieres reintentos con backoff y visibilidad para el operador. | Si el envío falla el usuario debe verlo en la misma petición. |

Los correos transaccionales de `auth` siguen siendo síncronos a propósito. El ejemplo vivo del outbox son los recordatorios de fin de prueba de `internal/feature/subscription` (`Service.SetReminderQueue`).

## Máquina de estados

```
            Enqueue
               |
               v
   +--------- pending <-------------------------+
   |            | Claim (attempts += 1)         |
   |            v                               |
   |         sending --- fallo transitorio ------+  (backoff exponencial: base, 2x, 4x... tope 6 h)
   |            |   \
   |            |    \-- fallo permanente ----> failed
   |            |    \-- intentos agotados ---> dead
   |            \------- éxito --------------> sent  (se borra tras OUTBOX_RETENTION_DAYS)
   |
   +-- worker caído: "sending" más de OUTBOX_STALE_AFTER vuelve a pending (o a dead si ya agotó intentos)

   failed / dead --(botón "Reintentar" en /admin/outbox: intentos a 0)--> pending
```

- `failed`: error **permanente** (destinatario inválido, canal sin Sender registrado, contenido vacío). No se reintenta solo.
- `dead`: error transitorio que persistió durante `OUTBOX_MAX_ATTEMPTS` intentos.
- Un error sin clasificar se trata como transitorio (un bug de un driver no debe descartar mensajes).

## Esquema de `outbound_messages`

| Columna | Notas |
|---|---|
| `id` | UUID en texto. |
| `org_id` | `NOT NULL`, FK a `organizations` con `ON DELETE CASCADE`. Todo mensaje pertenece a una organización (aislamiento, auditoría por organización y limpieza al borrarla); por eso pasa el guard de `migrateall/schema_guard_test.go`. Los mensajes de plataforma sin organización no están soportados: si los necesitas, relaja la columna en una migración propia y decide ahí cómo se auditan. |
| `channel` | `email`, `log`, o el que registres. Sin `CHECK`: un canal nuevo no exige migración; el `Registry` en código es la lista blanca. |
| `recipient`, `subject`, `body` | Se guardan en claro. |
| `template`, `data` (JSONB) | Para canales con plantillas aprobadas (WhatsApp): el `Sender` decide cómo usarlas. |
| `status` | `pending`, `sending`, `sent`, `failed`, `dead` (con `CHECK`). |
| `attempts`, `next_attempt_at`, `locked_at`, `last_error` | Reintentos y recuperación. `attempts` se incrementa al **reclamar**, no al terminar. |
| `idempotency_key` | `UNIQUE (org_id, idempotency_key)`. |
| `reference_type`, `reference_id` | Trazabilidad opcional hacia la entidad de negocio. |
| `provider_message_id`, `created_at`, `updated_at`, `sent_at` | `TIMESTAMPTZ` (UTC). |

## Garantías: at-least-once

El outbox garantiza que un mensaje encolado se **intenta entregar al menos una vez**; no garantiza *exactly-once*. Puede haber un duplicado cuando:

1. El proveedor aceptó el mensaje pero el proceso murió antes de marcar `sent`: tras `OUTBOX_STALE_AFTER` el mensaje se recupera y se reenvía.
2. El proveedor devolvió un error pero igualmente entregó (timeouts).
3. Un envío dura más que `OUTBOX_STALE_AFTER` y otra réplica lo recupera. El worker lento no pisa el estado (la actualización se condiciona al número de intento, un *fencing token*), pero el proveedor ya recibió dos envíos.

Por eso la **idempotencia es responsabilidad del consumidor**:

- Del lado del proveedor: pasa `SendMessage.IdempotencyKey` (y `Attempt`) al proveedor cuando soporte claves de idempotencia (p. ej. cabecera `Idempotency-Key`). Un reintento tras un corte entonces no duplica.
- Del lado de quien recibe: un aviso duplicado debe ser inofensivo (un recordatorio repetido, no un cobro repetido). Si la acción no es idempotente, no la modeles como mensaje del outbox.

Lo que **sí** garantiza el outbox:

- **Sin envío fantasma**: si la transacción de negocio hace rollback, el mensaje no existe.
- **Sin doble encolado**: la misma `IdempotencyKey` en la misma organización no duplica (`ON CONFLICT DO NOTHING`).
- **Sin doble envío concurrente**: `FOR UPDATE SKIP LOCKED` hace que dos workers (o réplicas) nunca reclamen la misma fila. El scheduler además toma un `pg_try_advisory_lock` por job, así que normalmente solo una réplica corre el worker.
- **Sin pérdidas por apagado**: ante un apagado limpio, lo reclamado y no intentado vuelve a `pending` sin gastar intento; ante una caída, la recuperación de atascados lo devuelve.

## Encolar desde una feature

Dentro de tu transacción de negocio (el caso correcto):

```go
tx, err := db.BeginTx(ctx, nil)
// ... cambios de negocio con tx ...
_, _, err = outbox.Enqueue(ctx, tx, outbox.Message{
    OrgID:          orgID,
    Channel:        outbox.ChannelEmail,
    Recipient:      user.Email,
    Subject:        "Tu aviso está listo",
    Body:           "...",
    IdempotencyKey: "notice_ready:" + notice.ID + ":" + user.ID, // determinista, nunca aleatoria
    ReferenceType:  "notice",
    ReferenceID:    notice.ID,
})
// ...
err = tx.Commit() // el mensaje existe solo si el commit llega
```

`Enqueue` devuelve `(id, created, err)`; `created=false` significa que la clave ya existía (el `id` es el del mensaje original). La clave debe construirse con lo que hace único el aviso: **tipo + entidad + destinatario**. Una clave aleatoria anula la idempotencia.

Fuera de una transacción: `outbox.Service.Enqueue(ctx, msg)` y el atajo `EnqueueEmail(ctx, orgID, key, to, subject, body)`. Una feature que no deba importar `outbox` declara una interfaz mínima y recibe el `Service` desde `cmd/api/main.go`, como hace `subscription.ReminderQueue`.

Validación: se rechazan (`ErrInvalidMessage`) organización vacía, canal que no cumpla `^[a-z][a-z0-9_]{0,31}$`, destinatario vacío, clave vacía y límites de tamaño.

### Ejemplo: recordatorios de fin de prueba

`subscription.Service.SendTrialReminders` encola un correo por destinatario con la clave `trial_reminder:<org>:<dN>:<email en minúsculas>` y marca el recordatorio como enviado cuando **todos** los destinatarios quedaron encolados. Si el encolado falla no se marca y el siguiente pase del job reintenta (idempotente). La entrega, los reintentos y el "no se pierde el aviso" pasan a ser del outbox; un mensaje `dead` queda visible y reintentable en `/admin/outbox`. Sin `SetReminderQueue` el servicio conserva el envío directo anterior.

## Añadir un canal (WhatsApp, SMS, webhook)

1. Implementa el puerto:

   ```go
   type Sender interface {
       Send(ctx context.Context, msg outbox.SendMessage) (outbox.SendResult, error)
   }
   ```

   Clasifica los errores: `outbox.RetryableError(err)` para red, 5xx y rate limit; `outbox.PermanentError(err)` para destinatario inválido, plantilla rechazada y otros 4xx. Devuelve `ProviderMessageID` si el proveedor lo da. Usa `msg.IdempotencyKey` como clave de idempotencia del proveedor cuando exista. Nunca registres `Body` ni `Subject` en logs (usa `outbox.MaskRecipient` para el destinatario).
2. Regístralo en `cmd/api/main.go`:

   ```go
   outbox.New(db, cfg, outbox.Options{
       Mailer:  mailer,
       Audit:   auditLogFeature.Recorder,
       Senders: map[string]outbox.Sender{"whatsapp": whatsapp.NewSender(cfg)},
   })
   ```

3. Encola con `Channel: "whatsapp"`. Si el canal usa plantillas aprobadas, rellena `Template` y `Data`. Un mensaje cuyo canal no tiene `Sender` registrado pasa a `failed` (`no sender registered for channel`) y se puede reintentar desde `/admin/outbox` una vez desplegado el driver.

El canal `email` es un adaptador sobre `internal/platform/mail` (el driver real lo decide `MAIL_DRIVER`); `mail.Mailer` no distingue 4xx de 5xx, así que sus errores se reintentan con backoff y, si persisten, acaban en `dead`. El canal `log` solo registra metadata (nunca asunto ni cuerpo) y siempre tiene éxito. El canal `webhook` lo registra `internal/feature/webhook` (firma Standard Webhooks, protección de destino; ver [webhooks.md](webhooks.md)).

## Worker y configuración

El worker son dos jobs del scheduler (`internal/platform/jobs`), registrados en `cmd/api/main.go` junto a los demás. **Requiere `JOBS_ENABLED=true`**; sin él los mensajes se encolan pero nadie los envía.

- `outbox.dispatch` (cada `OUTBOX_POLL_INTERVAL`): recupera atascados, reclama lotes de `OUTBOX_BATCH_SIZE` (hasta 20 lotes por pasada) y entrega con el `Sender` de cada canal (timeout de 30 s por envío; un pánico del driver cuenta como fallo transitorio). Registra una línea estructurada `outbox dispatch` con `claimed`, `sent`, `retried`, `failed`, `dead` y `recovered` cuando hubo actividad.
- `outbox.cleanup` (diario; solo con `OUTBOX_RETENTION_DAYS > 0`): borra los `sent` más antiguos que la retención. `failed` y `dead` nunca se borran solos.

| Variable | Default | Significado |
|---|---|---|
| `OUTBOX_BATCH_SIZE` | `25` | Mensajes por lote. |
| `OUTBOX_MAX_ATTEMPTS` | `5` | Intentos antes de `dead`. |
| `OUTBOX_BASE_BACKOFF` | `30s` | Espera tras el primer fallo; se duplica por intento (tope 6 h). |
| `OUTBOX_POLL_INTERVAL` | `30s` | Frecuencia del job de envío. |
| `OUTBOX_STALE_AFTER` | `10m` | Tiempo en `sending` tras el cual se considera atascado (mínimo `30s`). |
| `OUTBOX_RETENTION_DAYS` | `30` | Retención de `sent` (`0` = siempre). |

Los valores no positivos o inválidos caen al default.

### Métricas

El contador Prometheus `outbox_messages_processed_total{channel,result}` (`result`: `sent`, `retry`, `failed`, `dead`) se expone en `/metrics`.

## Pantalla del operador: `/admin/outbox`

Dentro del panel de plataforma (rol global `admin`, sin impersonación; ver [admin-plataforma.md](admin-plataforma.md)). Lista paginada y ordenable con filtro por estado y contadores por estado. Muestra canal, asunto, organización, intentos, estado y el último error (en el detalle desplegable); el destinatario va **enmascarado** (`m***@empresa.cl`, `***678`) y el **cuerpo nunca se envía** al navegador.

"Reintentar" (solo `failed`/`dead`, `POST /admin/outbox/{id}/retry`, protegido por el CSRF global) deja el mensaje en `pending` con los intentos en cero y registra `platform.outbound_message_retried` en el `audit_log` de la organización dueña (canal, estado previo e intentos; sin cuerpo). Un mensaje inexistente responde 404; uno que no está `failed`/`dead` muestra un aviso y no cambia. Las rutas se montan en el grupo `/admin` con `outbox.Feature.MountAdmin` (parámetro variádico de `admin.RegisterRoutes`).

## Tests

`internal/feature/outbox/*_test.go` usan PostgreSQL (`internal/platform/testutil/db`): idempotencia, rollback, dos workers concurrentes, backoff y `dead`, errores permanentes, recuperación de atascados, fencing, retención, y el panel (`/admin/outbox` con 403/404). La integración con suscripción está en `reminders_integration_test.go` y `internal/feature/subscription/reminders_outbox_test.go`.
