-- El rubro por defecto pasa de 'default' a 'general' (registro de perfiles en
-- internal/platform/industry). Las organizaciones existentes (y las filas sin
-- rubro) quedan en 'general', que habla el vocabulario genérico: no cambia
-- ningún texto que vean hoy. Sin CHECK a propósito: el registro vive en código
-- (industry.Valid valida las escrituras) y un código ya guardado de un rubro
-- retirado degrada al perfil por defecto en lugar de romper la fila.
UPDATE organizations SET industry_code = 'general' WHERE industry_code IN ('default', '');

ALTER TABLE organizations ALTER COLUMN industry_code SET DEFAULT 'general';
