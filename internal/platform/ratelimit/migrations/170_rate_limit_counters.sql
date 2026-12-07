-- Contadores de rate limit compartidos entre réplicas (RATE_LIMIT_STORE=postgres).
-- Una fila por (clave, ventana). expires_at = fin de la ventana siguiente: la
-- ventana previa aún pesa en el cálculo deslizante, después ya no se lee.
CREATE TABLE IF NOT EXISTS rate_limit_counters (
    key          TEXT        NOT NULL,
    window_start TIMESTAMPTZ NOT NULL,
    count        BIGINT      NOT NULL DEFAULT 0,
    expires_at   TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (key, window_start)
);

CREATE INDEX IF NOT EXISTS idx_rate_limit_counters_expires_at
    ON rate_limit_counters(expires_at);
