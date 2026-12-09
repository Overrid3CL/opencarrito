# Opencarrito SaaS

Opencarrito Go para aplicaciones web SaaS multi-tenant con **chi**, **Inertia.js**, **React**, **shadcn/ui**, **Tailwind** y **PostgreSQL**, organizado en vertical slices por feature.

Incluye lo esencial para arrancar: autenticación con **WorkOS AuthKit** (SSO, MFA), organizaciones (multi-tenant), gestión de clientes y configuración. A partir de aquí construyes tu dominio.

## Requisitos

- Go 1.26.11+ (la directiva `go` de go.mod; si tu Go es más viejo, el toolchain se descarga solo)
- [Bun](https://bun.sh/) 1.3+ (frontend en `web/`)
- PostgreSQL (local o Docker)

```bash
cd web && bun install
```

## Usar como base para tu proyecto

Este repositorio es un template de GitHub: usa **Use this template** para crear tu repo sin heredar el historial. Luego renombra el proyecto (module path de Go + nombre de la app) con:

```bash
scripts/rename.sh github.com/tu-usuario/tu-app "Tu App"
```

El script reemplaza el module path de Go, nombres de bases de datos, seeds y branding en UI y docs en todos los archivos trackeados, y al final te indica cómo verificar el resultado.

## Configuración WorkOS AuthKit

Este opencarrito usa [WorkOS AuthKit](https://workos.com/docs/user-management) para autenticación:

1. **Crea una cuenta WorkOS**: https://workos.com (gratis para desarrollo)
2. **Crea un Environment** (Development) en el dashboard
3. **Configura la Redirect URI**: `http://localhost:8080/auth/callback` (dev) o tu dominio en producción
4. **Obtén las credenciales** del dashboard:
   - `WORKOS_API_KEY` (API Key)
   - `WORKOS_CLIENT_ID` (Client ID)
   - `WORKOS_COOKIE_PASSWORD` (genera 32+ bytes: `openssl rand -hex 32`)

5. **Actualiza `.env`**:
```bash
WORKOS_API_KEY=sk_test_...
WORKOS_CLIENT_ID=client_...
WORKOS_REDIRECT_URI=http://localhost:8080/auth/callback
WORKOS_COOKIE_PASSWORD=tu-secret-de-32-bytes-minimo
```

WorkOS maneja login, registro, MFA y reset de contraseña en su UI hosted. Los usuarios se sincronizan automáticamente a tu base de datos local.

## Inicio rápido

```bash
cp .env.example .env   # opcional
make migrate
make seed-tenant-demo    # usuario demo + org + clientes de ejemplo
make build             # Vite + binario Go
make run
```

Abre [http://localhost:8080](http://localhost:8080). Inicia sesión en `/login` para usar la app.

### Desarrollo (API + Vite)

En dos terminales:

```bash
go run ./cmd/api
make dev-web           # Vite en :5173 con HMR
```

O compila el frontend una vez y solo arranca la API:

```bash
cd web && bun run build
go run ./cmd/api
```

### Flujo demo

| Paso | Comando / acción |
|------|------------------|
| 1 | `make migrate` — aplica migraciones PostgreSQL |
| 2 | `make seed-tenant-demo` — crea `demo@opencarrito.local`, org «Demo Org» y clientes de ejemplo (idempotente) |
| 3 | `make build` o `make run` — compila frontend y arranca `:8080` |
| 4 | Login en `/login` con las credenciales de abajo |
| 5 | Activa **Demo Org** en el switcher del sidebar |
| 6 | Navega **Inicio**, **Clientes** (`/clients`), **Configuración** (`/settings`) y **Mi cuenta** (`/account`) |

Si la base está vacía y `APP_ENV=development`, el arranque de la API también puede crear el usuario demo (misma lógica que `SEED_USER_*`).

| Campo | Valor por defecto |
|-------|-------------------|
| Email | `demo@opencarrito.local` |

**Nota**: WorkOS AuthKit maneja la autenticación. En desarrollo puedes registrar `demo@opencarrito.local` directamente en la UI de WorkOS o usar el seed para crear el usuario local (que se enlazará al iniciar sesión con WorkOS).

Variables: `SEED_USER_EMAIL`, `SEED_USER_ROLE` (rol de **plataforma** del usuario demo; por defecto `user`, pon `admin` solo en desarrollo para abrir `/admin`).

`go run ./cmd/seed-tenant-demo --reset` borra los datos demo de la org y los vuelve a insertar; **no** elimina usuarios ni sesiones.

### Alta de tenant (CLI)

Crear organización + usuario admin desde terminal:

```bash
go run ./cmd/onboard-tenant --slug=mi-org --admin-email=admin@mi-org.com --migrate "Mi Organización"
```

Consulta `go run ./cmd/onboard-tenant --help` para todas las opciones. Make: `make onboard-tenant ARGS='...'`. `--industry=general|salud|educacion` elige el rubro de la organización (define el vocabulario: "Clientes", "Pacientes", "Estudiantes"; ver [docs/industrias-y-terminologia.md](../industrias-y-terminologia.md)); `go run ./cmd/seed-tenant-demo --industry=salud` hace lo mismo con la organización demo.

## Comandos

| Comando | Descripción |
|---------|-------------|
| `make build` | `bun run build` en `web/` + `go build` → `bin/api` |
| `make run` | Build + arranca el servidor |
| `make dev-web` | Vite dev server (`web/`) |
| `make test` | `go test ./...` (requiere build frontend previo en CI) |
| `make lint` / `make lint-web` / `make lint-all` | golangci-lint / Biome (`web/`) / ambos |
| `make migrate` | Aplica migraciones PostgreSQL |
| `make seed-tenant-demo` | Usuario demo + org + clientes de ejemplo (`make seed` alias) |
| `go run ./cmd/onboard-tenant` | Alta de tenant (org + admin) |
| `go run ./cmd/platform-admin` | Otorga/quita/lista el rol de plataforma (`make platform-admin ARGS="grant --email=..."`) |
| `make feature NAME=foo` | Scaffold feature (handler Inertia + página React) |

## Variables de entorno

Ver [`.env.example`](../../.env.example) (alineado con [`internal/platform/config/config.go`](../../internal/platform/config/config.go)).

| Grupo | Ejemplos |
|-------|----------|
| Servidor | `PORT`, `APP_ENV`, `LOG_LEVEL`, timeouts HTTP |
| Base de datos | `DB_*`, `DATABASE_URL`, `DB_SSLMODE`; pool: `DB_MAX_OPEN_CONNS` (25), `DB_MAX_IDLE_CONNS` (10), `DB_CONN_MAX_LIFETIME` (`5m`), `DB_CONN_MAX_IDLE_TIME` (`2m`) — el techo real es `max_connections` de Postgres dividido por las réplicas |
| Sesión / CSRF | `SESSION_SECRET`, `SESSION_TTL`, `CSRF_SECRET` |
| Cifrado de pasarelas | `OPENCARRITO_SECRETS_KEY` (32 bytes en base64; obligatoria en producción, opcional en desarrollo; `openssl rand -base64 32`) |
| Demo / auth | `SEED_USER_*`, `ALLOW_REGISTRATION` (sin valor: abierto en desarrollo, **cerrado en producción**; un valor explícito siempre manda), `REQUIRE_EMAIL_VERIFICATION`, `MAX_LOGIN_ATTEMPTS`, `LOGIN_RATE_LIMIT_PER_MIN` |
| Email | `MAIL_DRIVER` (`log`, `noop` o `resend`), `MAIL_FROM`, `RESEND_API_KEY`, `APP_BASE_URL` |
| Plataforma | `METRICS_ENABLED`, `METRICS_TOKEN`, `RATE_LIMIT_PER_MIN`, `API_RATE_LIMIT_PER_MIN` (límite por API key de `/api/v1`, 120 por defecto), `RATE_LIMIT_STORE` (`memory` por defecto; `postgres` comparte los contadores entre réplicas, recomendado con más de una) |
| OAuth | `OAUTH_ENABLED`, `OAUTH_GOOGLE_*`, `OAUTH_GITHUB_*` |
| Jobs en background | `JOBS_ENABLED` (`true` por defecto; limpieza periódica de sesiones e invitaciones vencidas; ver `internal/platform/jobs`) |
| Auditoría | `AUDIT_RETENTION_DAYS` (`0` por defecto = conservar siempre; con un valor > 0 un job diario borra los eventos de `audit_log` más antiguos; ver [docs/auditoria.md](../auditoria.md)) |
| Asistente de IA | `ASSISTANT_DRIVER`, `ASSISTANT_API_KEY`, `ASSISTANT_MODEL`, `ASSISTANT_BASE_URL`, `ASSISTANT_TIMEOUT`, `ASSISTANT_RATE_LIMIT_PER_MIN`, `ASSISTANT_MONTHLY_CAP` (apagado sin driver ni API key; ver [docs/asistente-ia.md](../asistente-ia.md)) |
| Outbox de mensajes | `OUTBOX_BATCH_SIZE`, `OUTBOX_MAX_ATTEMPTS`, `OUTBOX_BASE_BACKOFF`, `OUTBOX_POLL_INTERVAL`, `OUTBOX_STALE_AFTER`, `OUTBOX_RETENTION_DAYS` (el worker es un job: requiere `JOBS_ENABLED=true`; ver [docs/outbox.md](../outbox.md)) |
| Enlaces públicos | `PUBLIC_LINK_MAX_DAYS` (`30` por defecto; duración máxima de un enlace público firmado, ver [docs/enlaces-publicos.md](../enlaces-publicos.md)) |
| Páginas legales | `LEGAL_ENTITY_NAME`, `LEGAL_ENTITY_ADDRESS`, `LEGAL_CONTACT_EMAIL` (opcionales; identifican al responsable al pie de `/terms` y `/privacy`; el texto es una plantilla, ver [docs/paginas-legales.md](../paginas-legales.md)) |
| Organizaciones | `MULTITENANT` (`true` por defecto; `false` para modo single-tenant con org compartida automática) |

Los drivers de correo disponibles son `log` (por defecto; imprime los enlaces en los logs del servidor), `noop` (descarta los mensajes) y `resend`. En **producción** `MAIL_DRIVER` es obligatorio y explícito: `resend` (con `RESEND_API_KEY` y `MAIL_FROM`) para correo real (verificación, reset, magic link) o `noop` si el despliegue no debe mandar correo; con `log` o sin valor la app no arranca.

Las cookies (sesión, flash, organización activa) llevan el flag `Secure` en producción o cuando `APP_BASE_URL` empieza con `https://` (p. ej. un staging con `APP_ENV=staging` servido por HTTPS).

Con `STORAGE_DRIVER=local` (solo `APP_ENV=development`) los avatares y logos se guardan en `data/uploads/` (fuera de `static/`, ignorado por git); cualquier otro `APP_ENV` exige `STORAGE_DRIVER=r2`. En **Mi cuenta** (`/account`) puedes subir PNG/JPEG/WebP hasta 5 MB.

## Endpoints de salud y métricas

- `GET /health` — liveness (siempre 200)
- `GET /ready` — readiness (200 si PostgreSQL responde, 503 si no)
- `GET /metrics` — Prometheus; solo existe con `METRICS_ENABLED=true` y exige `Authorization: Bearer <METRICS_TOKEN>` (comparación en tiempo constante). En producción `METRICS_TOKEN` es obligatorio: la API no arranca sin él.

## Estructura

```
cmd/api/                 # wiring + inertia.Init
cmd/migrate/             # migraciones CLI
cmd/seed-tenant-demo/    # datos demo tenant
cmd/onboard-tenant/      # alta de organización + admin
cmd/platform-admin/      # rol de plataforma (acceso a /admin)
cmd/scaffold/            # generador de features
internal/platform/       # config, DB, inertia, HTTP, seguridad, industry (rubros) y terminology (vocabulario por rubro)
internal/feature/<name>/ # vertical slices (handler + dto.go)
  auth/                  # autenticación (WorkOS AuthKit + sesión local)
  organization/          # organizaciones + settings
  client/                # clientes (CRUD + contactos + ubicaciones)
  auditlog/              # Configuración -> Auditoría (/settings/audit) — ver docs/auditoria.md
  apikey/                # API keys por organización (Configuración -> API keys) y su autenticación — ver docs/api.md
  apiv1/                 # API pública JSON /api/v1 (clientes); contrato en docs/openapi.yaml
  assistant/             # asistente de IA con drivers intercambiables (anthropic/fake/log) — ver docs/asistente-ia.md
  outbox/                # outbox de mensajes salientes (worker, canales email/log, /admin/outbox) — ver docs/outbox.md
  publiclink/            # enlaces públicos firmados (GET /p/{token}) y registro de resolvers — ver docs/enlaces-publicos.md
web/                     # React + Inertia + Vite + shadcn
  pages/                 # páginas Inertia (Clients/Index, Settings/…)
  layouts/               # AppLayout, AuthLayout
static/build/            # assets compilados (manifest Vite)
data/uploads/            # avatares (gitignored vía data/)
```

## Añadir un feature

```bash
make feature NAME=myfeature
```

El scaffold genera el vertical slice base (modelo, repositorio PostgreSQL, service, handler Inertia, rutas, migración y una página React mínima en `web/pages/<Name>s/Index.tsx`) y al terminar imprime los pasos de wiring pendientes (catálogo de migraciones, `cmd/api/main.go` y `router.go`). Usa un feature existente como referencia de estructura (`internal/feature/client` es el más completo: DTOs, repositorio, service, tests).

Patrón handler:

```go
_ = inertia.Render(w, r, "MyFeature/Index", gonertia.Props{"items": toDTOList(items)})
```

Página React en `web/pages/MyFeature/Index.tsx`. Las migraciones del feature se registran en `internal/platform/migrateall/catalog.go`.

## Desarrollo

- `make dev-web` — Vite con HMR (la API detecta `web/public/hot` mientras corre)
- `make dev-air` — recarga con [Air](https://github.com/air-verse/air) al cambiar `.go`

## Docker

```bash
docker compose up --build
```

La app queda en [http://localhost:8080](http://localhost:8080) con PostgreSQL en el servicio `db`. El compose es una **demo local** (`APP_ENV=development`, secretos de ejemplo y uploads en un volumen); no lo uses en producción, ver [docs/deploy-coolify.md](../deploy-coolify.md).

Build manual:

```bash
docker build -t opencarrito .
docker run --rm -p 8080:8080 \
  -e APP_ENV=production \
  -e SESSION_SECRET="$(openssl rand -hex 32)" \
  -e CSRF_SECRET="$(openssl rand -hex 32)" \
  -e DB_HOST=host.docker.internal -e DB_PASSWORD=toor -e DB_SSLMODE=disable \
  -e STORAGE_DRIVER=r2 -e STORAGE_R2_ACCOUNT_ID=... -e STORAGE_R2_BUCKET=... \
  -e STORAGE_R2_ACCESS_KEY_ID=... -e STORAGE_R2_SECRET_ACCESS_KEY=... \
  opencarrito
```

El contenedor expone `GET /health` para liveness (Docker `HEALTHCHECK` y compose).

## Despliegue

Despliegue en producción con **Coolify** usando el `Dockerfile` de la raíz. El Dockerfile compila el frontend Inertia/React (`web/` → `static/build/`) dentro de la imagen; no necesitas un servicio Node separado. Guía paso a paso en [docs/deploy-coolify.md](../deploy-coolify.md).

## Licencia

MIT — ver [LICENSE](../../LICENSE).

## Documentación

- Multi-tenant: [docs/multitenant-organizations.md](../multitenant-organizations.md)
- Industrias y terminología (cada organización tiene un rubro y la app habla su vocabulario; perfiles de ejemplo `general`/`salud`/`educacion`, cómo añadir un perfil o un término, y usarlo en Go y React): [docs/industrias-y-terminologia.md](../industrias-y-terminologia.md)
- Panel de administración de la plataforma, rol de plataforma e impersonación: [docs/admin-plataforma.md](../admin-plataforma.md)
- Asistente de IA (activar, drivers, coste y tope mensual, cómo añadir un caso de uso o un driver): [docs/asistente-ia.md](../asistente-ia.md)
- Outbox de mensajes salientes (encolar desde una feature, garantías at-least-once, añadir un canal, pantalla `/admin/outbox`): [docs/outbox.md](../outbox.md)
- Enlaces públicos firmados (acceso sin cuenta a un recurso, expiración, revocación, modelo de amenaza, cómo registrar un resolver): [docs/enlaces-publicos.md](../enlaces-publicos.md)
- Registro de auditoría por organización (qué se registra, cómo auditar desde un feature, retención, CSV): [docs/auditoria.md](../auditoria.md)
- API pública `/api/v1` con API keys por organización (autenticación, alcances, errores, rate limit, ejemplos curl): [docs/api.md](../api.md) · contrato OpenAPI 3.1: [docs/openapi.yaml](../openapi.yaml)
- API pública `/api/v1` con API keys por organización (autenticación, alcances, errores, rate limit, ejemplos curl) y su contrato OpenAPI: [docs/api.md](../api.md) · [docs/openapi.yaml](../openapi.yaml)
- Despliegue: [docs/deploy-coolify.md](../deploy-coolify.md) · [docs/deploy-gcp.md](../deploy-gcp.md)

## CI

El workflow (`.github/workflows/ci.yml`) tiene estos jobs:

| Job | Qué hace |
|-----|----------|
| `test` | En `web/`: `bun run lint` (Biome), `bunx tsc -b`, `bun run test` y `bun run build`; luego `go test -p 1 ./...` |
| `e2e` | Playwright contra el binario compilado (solo en `main` y PRs hacia `main`) |
| `lint` | golangci-lint (instalado desde fuente, ver [AGENTS.md](AGENTS.md)) |
| `govulncheck` | `govulncheck ./...` busca vulnerabilidades conocidas en dependencias Go |
| `docker` | Construye la imagen del `Dockerfile` sin publicarla |

Las corridas antiguas del mismo ref se cancelan (salvo en `main`). Dependabot (`.github/dependabot.yml`) abre PRs semanales para `gomod`, `bun` (`web/`), GitHub Actions y Docker, agrupando minor/patch. Ver [CONTRIBUTING.md](../../CONTRIBUTING.md).
