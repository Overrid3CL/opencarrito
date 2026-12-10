# Despliegue en Coolify

Este opencarrito se despliega en [Coolify](https://coolify.io) usando el **Dockerfile** de la raíz del repositorio. El Dockerfile compila el frontend Inertia/React (`web/` → `static/build/`) dentro de la imagen, así que no necesitas un servicio Node separado.

## Requisitos

- Una instancia de Coolify (self-hosted) con un servidor conectado.
- El repositorio accesible desde Coolify (GitHub App, deploy key o repo público).

## 1. Crear los recursos

1. **New Resource → Database → PostgreSQL** en el proyecto/entorno donde quieras desplegar. Anota el nombre del recurso; lo referenciarás por su red interna.
2. **New Resource → Application → Public/Private Repository**, elige este repo y la rama a desplegar.
3. En **Build Pack** selecciona **Dockerfile** (Coolify detecta el `Dockerfile` de la raíz).
4. **Port**: expón el `8080` (el que escucha la API).

## 2. Variables de entorno (aplicación)

| Variable | Obligatoria en prod | Notas |
|----------|---------------------|--------|
| `APP_ENV` | Sí | `production` |
| `SESSION_SECRET` | Sí | ≥ 32 caracteres aleatorios |
| `OPENCARRITO_SECRETS_KEY` | Sí | 32 bytes en base64 (`openssl rand -base64 32`). Cifra las credenciales de las pasarelas. Sin ella la API no arranca en producción |
| `CSRF_SECRET` | Sí | ≥ 32 caracteres (distinto de `SESSION_SECRET`) |
| `DATABASE_URL` | Sí | URL de conexión del PostgreSQL de Coolify (ver abajo) |
| `APP_BASE_URL` | Recomendada | URL pública; si la omites, la app usa `COOLIFY_URL` / `COOLIFY_FQDN` que Coolify inyecta |
| `ALLOW_REGISTRATION` | Opcional | En producción el registro público está **cerrado por defecto**; pon `true` para abrirlo (un valor explícito siempre manda) |
| `MAIL_DRIVER=resend` + `RESEND_API_KEY` + `MAIL_FROM` | Sí | `MAIL_DRIVER` debe ser explícito en producción: `resend` (correo real para verificación/reset/magic link) o `noop`; con `log` o sin valor la app no arranca |
| `STORAGE_DRIVER=r2` + `STORAGE_R2_*` | Sí | Con `APP_ENV` distinto de `development` el storage local se rechaza; ver `.env.example` |
| `METRICS_ENABLED` + `METRICS_TOKEN` | Opcional | Si activas `/metrics`, el token es obligatorio (Bearer) o la API no arranca |
| `RATE_LIMIT_STORE` | Recomendada con más de una réplica | `memory` (por defecto) guarda los contadores en el proceso: con N réplicas el límite efectivo se multiplica por N y se pierde al reiniciar. Con `postgres` los contadores se comparten vía la misma base de datos (tabla `rate_limit_counters`; si la BD falla, la réplica degrada a memoria y registra el error) |

Conexión a la base de datos: en el recurso PostgreSQL de Coolify copia la **Postgres Connection URL** interna y pásala como `DATABASE_URL` (tiene prioridad sobre las variables sueltas `DB_*`). Alternativamente, define `DB_HOST`, `DB_PORT`, `DB_USERNAME`, `DB_PASSWORD`, `DB_DATABASE` apuntando al servicio interno.

Coolify inyecta automáticamente `COOLIFY_URL` y `COOLIFY_FQDN`; la app los usa como `APP_BASE_URL` si no lo defines explícitamente.

## 3. Dominio y HTTPS

1. En la aplicación, sección **Domains**, define tu dominio (o usa el `sslip.io` que asigna Coolify).
2. Coolify gestiona el certificado TLS (Let's Encrypt) por ti.
3. Si fijas un dominio propio y prefieres controlarlo, pon `APP_BASE_URL=https://tu-dominio.com`.

## 4. Health check

La app expone:

- `GET /health` — liveness (siempre 200).
- `GET /ready` — readiness (200 si PostgreSQL responde, 503 si no).

Configura el **Health Check Path** de Coolify en `/health` (o `/ready` si quieres bloquear el tráfico hasta que la base responda).

## 5. Migraciones

Las migraciones se aplican **automáticamente al arrancar** la API (`database.RunMigrations(db, migrateall.Catalog(db))` en `cmd/api/main.go`), así que no necesitas un paso de release aparte. Si prefieres ejecutarlas manualmente, puedes correr `go run ./cmd/migrate` como comando one-off con las mismas variables de entorno.

## 6. Alta del primer tenant

Tras el primer deploy, crea la organización y el usuario admin con el CLI (comando one-off en Coolify o vía shell del contenedor):

```bash
go run ./cmd/onboard-tenant --slug=mi-org --admin-email=admin@mi-org.com --admin-password='...' --migrate "Mi Organización"
```

Consulta `go run ./cmd/onboard-tenant --help` para todas las opciones.

Para acceder al panel `/admin` hay que otorgar el rol de plataforma a un usuario. La imagen incluye `/platform-admin`; desde la pestaña **Terminal** de la aplicación en Coolify (o `docker exec <contenedor> ...`):

```bash
/platform-admin grant --email=ops@tu-dominio.cl --yes
```

Detalles en [admin-plataforma.md](admin-plataforma.md).

## Releases en Sentry (opcional)

Si usas Sentry (`SENTRY_DSN`), la versión del release se toma de `APP_VERSION` o del `SOURCE_COMMIT` que Coolify expone en el build, sin configuración adicional.
