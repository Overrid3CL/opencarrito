-- Outbox de mensajes salientes (patrón transactional outbox). Una fila por
-- mensaje; el worker del scheduler las reclama con FOR UPDATE SKIP LOCKED.
-- Ver docs/outbox.md para la máquina de estados y las garantías.
--
-- org_id es NOT NULL a propósito: todo mensaje pertenece a una organización
-- (aislamiento de tenant, auditoría por organización y ON DELETE CASCADE al
-- borrarla). Un mensaje de plataforma sin organización exigiría relajarlo y un
-- consumidor que filtre por org_id dejaría de ver ese tipo de filas; si hace
-- falta, se añade en una migración propia y se decide ahí.
--
-- channel no lleva CHECK: añadir un canal (whatsapp, sms, webhook) no debe exigir
-- una migración; el registro de Senders en código es la lista blanca.
--
-- Estados: pending -> sending -> sent | pending (reintento) | failed (error
-- permanente) | dead (intentos agotados). failed/dead vuelven a pending con el
-- reintento manual de /admin.
CREATE TABLE IF NOT EXISTS outbound_messages (
    id                  TEXT        PRIMARY KEY,
    org_id              TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    channel             TEXT        NOT NULL,
    recipient           TEXT        NOT NULL,
    subject             TEXT        NOT NULL DEFAULT '',
    body                TEXT        NOT NULL DEFAULT '',
    template            TEXT        NOT NULL DEFAULT '',
    data                JSONB       NOT NULL DEFAULT '{}'::jsonb,
    status              TEXT        NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'sending', 'sent', 'failed', 'dead')),
    attempts            INTEGER     NOT NULL DEFAULT 0,
    next_attempt_at     TIMESTAMPTZ NOT NULL,
    locked_at           TIMESTAMPTZ,
    last_error          TEXT        NOT NULL DEFAULT '',
    idempotency_key     TEXT        NOT NULL,
    reference_type      TEXT        NOT NULL DEFAULT '',
    reference_id        TEXT        NOT NULL DEFAULT '',
    provider_message_id TEXT        NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL,
    updated_at          TIMESTAMPTZ NOT NULL,
    sent_at             TIMESTAMPTZ,
    CONSTRAINT uq_outbound_messages_idempotency UNIQUE (org_id, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_outbound_messages_due
    ON outbound_messages (next_attempt_at) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_outbound_messages_sending
    ON outbound_messages (locked_at) WHERE status = 'sending';
CREATE INDEX IF NOT EXISTS idx_outbound_messages_sent_at
    ON outbound_messages (sent_at) WHERE status = 'sent';
CREATE INDEX IF NOT EXISTS idx_outbound_messages_org_created
    ON outbound_messages (org_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_outbound_messages_status_created
    ON outbound_messages (status, created_at DESC);
