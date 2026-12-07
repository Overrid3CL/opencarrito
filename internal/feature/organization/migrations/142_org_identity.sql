ALTER TABLE organizations
  ADD COLUMN IF NOT EXISTS rut          TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS trade_name   TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS giro         TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS address_line1 TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS city         TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS province     TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS email        TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS phone        TEXT NOT NULL DEFAULT '';

-- Backfill from doc_pdf_settings.branding JSON (only where populated)
UPDATE organizations o
SET
  rut           = COALESCE(NULLIF(dps.branding::jsonb->>'taxId', ''), ''),
  address_line1 = COALESCE(NULLIF(dps.branding::jsonb->>'address', ''), ''),
  email         = COALESCE(NULLIF(dps.branding::jsonb->>'email', ''), ''),
  phone         = COALESCE(NULLIF(dps.branding::jsonb->>'phone', ''), '')
FROM doc_pdf_settings dps
WHERE dps.org_id = o.id;
