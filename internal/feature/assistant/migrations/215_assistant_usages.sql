-- Registro de usos del asistente de IA: una fila por completion exitosa. Sirve
-- para el tope mensual por organización y para observar el coste del proveedor.
-- Nunca se guarda el prompt ni el texto generado.
-- use_case no lleva CHECK a propósito: un caso de uso nuevo no debe exigir una
-- migración.
CREATE TABLE IF NOT EXISTS assistant_usages (
    id            TEXT        PRIMARY KEY,
    org_id        TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id       TEXT        REFERENCES users(id) ON DELETE SET NULL,
    use_case      TEXT        NOT NULL,
    input_tokens  INTEGER     NOT NULL DEFAULT 0,
    output_tokens INTEGER     NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_assistant_usages_org_created ON assistant_usages (org_id, created_at);
