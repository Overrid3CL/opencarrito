CREATE TABLE IF NOT EXISTS doc_pdf_settings (
    org_id TEXT PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    branding TEXT NOT NULL DEFAULT '{}'
        CHECK (branding::jsonb IS NOT NULL),
    quotation TEXT NOT NULL DEFAULT '{}'
        CHECK (quotation::jsonb IS NOT NULL),
    work_order TEXT NOT NULL DEFAULT '{}'
        CHECK (work_order::jsonb IS NOT NULL),
    updated_at TIMESTAMPTZ NOT NULL
);
