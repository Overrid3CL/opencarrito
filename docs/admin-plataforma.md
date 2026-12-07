# Administración de la plataforma (`/admin`)

Panel para quien **opera** el SaaS (el dueño de la plataforma), no para los clientes. Permite ver todos los tenants y usuarios, hacer tareas de soporte y entrar como un usuario para reproducir un problema.

Código: `internal/feature/admin/` (backend), `web/pages/Admin/` (UI), middleware en `internal/platform/middleware/impersonation.go` y `internal/platform/session/`.

## Dos roles distintos (no confundir)

| Rol | Dónde vive | Qué significa |
|-----|-----------|---------------|
| **Rol de plataforma** | `users.role` (`user` por defecto, `admin`) | Operador del SaaS. Es el único que abre `/admin`. |
| **Rol de organización** | `organization_members.role` (`owner`, `admin`, `member`) | Permisos dentro de UN tenant (configuración, equipo, suscripción). **No** da acceso a `/admin`. |

El `owner`/`admin` de una organización jamás pasa a ser operador de la plataforma: `RequirePlatformRole` solo mira `users.role`, y el alta de tenant, el registro y el OAuth crean usuarios con `role = 'user'`.

### Cómo se otorga el rol de plataforma

El rol **solo se otorga de forma explícita**, nunca desde la UI ni desde el registro:

```bash
# Otorgar / quitar / listar (producción exige --yes)
make platform-admin ARGS="grant --email=ops@tu-dominio.cl"
make platform-admin ARGS="revoke --email=ops@tu-dominio.cl"
make platform-admin ARGS="list"
# equivalente: go run ./cmd/platform-admin grant --email=...

# Al dar de alta un tenant (opcional, el administrador del tenant NO lo recibe por defecto)
go run ./cmd/onboard-tenant "Acme SpA" --slug=acme --admin-email=... --platform-role=admin
```

#### En un contenedor desplegado (Coolify, Docker, Cloud Run)

La imagen de producción no trae toolchain de Go, pero incluye el binario compilado `/platform-admin`. Lee la misma configuración de entorno que la API (`DATABASE_URL`/`DATABASE_PRIVATE_URL` o `DB_*`, `APP_ENV`), así que basta con ejecutarlo dentro del contenedor ya desplegado. Con `APP_ENV=production`, `grant` y `revoke` exigen `--yes` (`list` no).

```bash
# Docker en el servidor: reemplaza <contenedor> por el nombre/ID de `docker ps`
docker exec <contenedor> /platform-admin grant --email=ops@tu-dominio.cl --yes
docker exec <contenedor> /platform-admin revoke --email=ops@tu-dominio.cl --yes
docker exec <contenedor> /platform-admin list
```

En Coolify: abre la aplicación, pestaña **Terminal** (shell del contenedor en ejecución) y ejecuta directamente `/platform-admin grant --email=ops@tu-dominio.cl --yes`. El usuario debe existir previamente (registrado o creado con `onboard-tenant`). Tras el `grant`, el operador puede tardar hasta 5 minutos en ver la entrada «Administración» en el menú, pero `/admin` ya responde (ver más abajo).

En desarrollo, `SEED_USER_ROLE=admin` (ver `.env.example`) convierte al usuario demo (`demo@opencarrito.local`) en operador. El valor por defecto es **`user`**: sin esa variable no hay operador. El seed nunca otorga el rol en `APP_ENV=production`, aunque se fuerce con `--yes-prod` (la contraseña demo es conocida).

Los valores válidos son `user` y `admin`; cualquier otro se rechaza (un typo no concede ni deja a medias el acceso).

> Decisión de seguridad: antes de este panel, `SEED_USER_ROLE` valía `admin` por defecto, de modo que cualquier entorno no productivo (staging incluido) sembraba un administrador de plataforma con contraseña conocida. Con un panel que permite impersonar usuarios eso habría sido una escalada de privilegios, así que el valor por defecto pasó a `user`. El flujo de alta de tenant (`cmd/onboard-tenant`) ya dejaba `users.role = 'user'` salvo que se pasara `--platform-role`; ahora además valida el valor y propaga los errores.

La revocación es inmediata para `/admin` (cada petición relee `users.role` de la base de datos, sin caché). El resto de la app puede tardar hasta 5 minutos en reflejarlo porque el resolver de usuarios está en caché; solo afecta a cosméticos como mostrar la entrada «Administración» en el menú.

## Rutas

Todas están bajo `RequireAuth` + rol de plataforma y **fuera** de `RequireTenant` y `OptionalActiveOrg`, para que un operador sin organización pueda entrar. Quien no tiene el rol recibe 403 con la página de error estándar, sin datos de la plataforma.

| Ruta | Contenido |
|------|-----------|
| `GET /admin` | Resumen: totales de organizaciones, usuarios y cuentas bloqueadas, y altas recientes (30 días). |
| `GET /admin/organizations` | Listado con búsqueda (`q`: nombre o slug) y paginación (`page`, `page_size`). |
| `GET /admin/organizations/{id}` | Detalle: datos, miembros con su rol en la organización, acciones de soporte recientes y módulos activos. |
| `GET /admin/users` | Listado con búsqueda (`q`: correo o nombre) y paginación: verificado, bloqueado, nº de organizaciones, última actividad. |
| `POST /admin/users/{id}/unlock` | Limpia `users.locked_until`. |
| `POST /admin/users/{id}/revoke-sessions` | Cierra todas las sesiones del usuario. |
| `POST /admin/users/{id}/impersonate` | «Entrar como este usuario» (ver abajo). |
| `POST /impersonation/stop` | Sale de la sesión de soporte. Solo requiere sesión; fuera de `/admin` para poder salir siempre. |

Las consultas del panel son **deliberadamente transversales a los tenants** (no filtran por organización). Están comentadas como tal en `internal/feature/admin/repository.go` y no deben reutilizarse en rutas de tenant. Los listados son una consulta con subconsultas escalares por fila de la página (sin N+1 desde la aplicación) y los comodines `%`/`_` de la búsqueda se escapan.

## Impersonación («Entrar como este usuario»)

Para soporte: el operador ve la app exactamente como el usuario objetivo.

**Cómo funciona**

1. `sessions.impersonator_id` (migración `180`, columna nullable con `ON DELETE CASCADE` hacia `users`) marca una sesión como de soporte y guarda quién la abrió.
2. Al iniciar se crea una **sesión nueva** del usuario objetivo y su cookie reemplaza a la del navegador. La cookie original del operador se guarda firmada en una segunda cookie `opencarrito_admin_return` (HttpOnly); la sesión del operador **sigue viva** en la base de datos.
3. `POST /impersonation/stop` revoca la sesión de soporte y restaura la cookie original. Si la sesión del operador ya no existe (expiró o la cerró), se envía a `/login`.
4. `RequireAuth` expone la sesión de soporte en el contexto (`authctx.Impersonation`) y la prop compartida de Inertia `impersonation`, que alimenta el banner fijo «Estás viendo la app como X · Salir» (`web/components/impersonation-banner.tsx`, incluido en `AppLayout`).

**Reglas y límites**

- Requiere **sesión reciente** (`RequireFreshSession`, `SESSION_FRESH_AGE`); si está vencida pide volver a iniciar sesión.
- No se puede impersonar a **otro operador** de plataforma ni a **uno mismo**; el rol del objetivo se lee de la base de datos. Tampoco se encadenan impersonaciones.
- **Duración**: 1 hora (`admin.ImpersonationTTL`), fija. No hay renovación deslizante (`Store.Touch` ignora estas sesiones); al vencer, la sesión deja de autenticar.
- Mientras se impersona quedan bloqueadas (403, `DenyImpersonation`): cambiar o definir contraseña, cambiar correo, activar/desactivar 2FA y regenerar códigos de respaldo, vincular/desvincular OAuth, exportar o borrar la cuenta, y revocar sesiones desde «Mi cuenta». También queda bloqueado el propio `/admin` y la entrada del menú desaparece.
- Siguen permitidas las acciones normales de negocio dentro de la app (crear clientes, etc.): el soporte las realiza como el usuario y no quedan marcadas más allá del registro de inicio/fin. Si necesitas modo de solo lectura, agrega `DenyImpersonation` a las rutas que corresponda.
- Cerrar sesión durante una impersonación borra ambas cookies.

**Auditoría** (`auth_events`, ver `internal/feature/auth/audit.go`)

| Evento | Cuándo |
|--------|--------|
| `impersonation_started` | Al iniciar. |
| `impersonation_ended` | Al pulsar «Salir» (incluye el caso en que la sesión del operador ya no existe). |
| `admin_account_unlocked` | Al desbloquear una cuenta. |
| `admin_sessions_revoked` | Al revocar todas las sesiones de un usuario. |

`user_id`/`email` son los del usuario **afectado** y `metadata` es JSON con `admin_id`, `admin_email`, `target_id`, `target_email` e `ip` del operador. El vencimiento por tiempo no genera un evento propio (la sesión simplemente deja de ser válida).

## Pruebas

- Backend: `internal/feature/admin/` (repositorio con base de datos real, handlers: 403/200, búsqueda, paginación, desbloqueo, revocación y todo el flujo de impersonación incluidas las rutas reales de `auth`), `internal/platform/session/impersonation_test.go`, `internal/platform/middleware/impersonation_test.go`, `internal/platform/onboard/platform_role_test.go`.
- Frontend: `web/lib/admin.test.ts` (Vitest). E2E: `web/e2e/admin.spec.ts` (un dueño de organización recibe 403).
