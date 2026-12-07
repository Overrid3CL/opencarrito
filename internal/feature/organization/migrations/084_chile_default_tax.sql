INSERT INTO tax_rates (id, org_id, name, percent, is_default, created_at, updated_at)
SELECT gen_random_uuid()::text, o.id, 'IVA', 19, true, NOW(), NOW()
FROM organizations o
WHERE NOT EXISTS (
  SELECT 1 FROM tax_rates tr WHERE tr.org_id = o.id AND tr.is_default = true
);
