ALTER TABLE organizations DROP COLUMN IF EXISTS rut;
ALTER TABLE organizations DROP COLUMN IF EXISTS giro;
ALTER TABLE organizations ALTER COLUMN currency SET DEFAULT 'USD';
UPDATE organizations SET currency = 'USD' WHERE currency = 'CLP';

DELETE FROM tax_rates WHERE name = 'IVA' AND percent = 19 AND is_default = true;

UPDATE clients
SET primary_address = (primary_address::jsonb - 'region_id' - 'comuna_id')::text
WHERE primary_address::jsonb ?| ARRAY['region_id', 'comuna_id'];

UPDATE client_locations
SET service_address = (service_address::jsonb - 'region_id' - 'comuna_id')::text
WHERE service_address::jsonb ?| ARRAY['region_id', 'comuna_id'];

UPDATE client_locations
SET billing_address = (billing_address::jsonb - 'region_id' - 'comuna_id')::text
WHERE billing_address::jsonb ?| ARRAY['region_id', 'comuna_id'];
