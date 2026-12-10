# Origen del código base

- Repositorio: https://github.com/Overrid3CL/boilerplate-saas-workos
- Commit importado: 1f7ad407c1ef81730fcb1ff182d19a46ce8b66b8
- Fecha del import: 2026-12-07
- Licencia: MIT
- Renombrado con: `scripts/rename.sh github.com/Overrid3CL/opencarrito Opencarrito`

## Retirado en f1a-11

Se retiró del producto (no del historial de migraciones) el código de ejemplo
que venía con la base:

- Feature y panel de **clientes** (`internal/feature/client/` salvo migraciones,
  `web/pages/Clients/`, componentes y bibliotecas asociadas, `/api/v1/clients`).
- Feature y panel del **asistente de IA** (`internal/feature/assistant/` salvo
  migraciones, `web/components/assistant/`, variables `ASSISTANT_*`,
  `docs/asistente-ia.md`).
- Permisos `client.*` y `assistant.use`.
- Siembra de clientes de demostración en `internal/platform/seed`.

Las tablas quedan en el esquema, vacías y sin uso, porque las migraciones ya
aplicadas no se editan y otras migraciones posteriores dependen de ellas:

- `clients`, `client_locations`, `client_contacts`, `client_lead_sources`
- `assistant_usages`

