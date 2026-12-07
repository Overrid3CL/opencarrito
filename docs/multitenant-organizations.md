# Multi-tenant Organizations

Implementación de soporte multi-tenant inspirado en [better-auth organization plugin](https://better-auth.com/docs/introduction). Permite que los usuarios creen organizaciones, inviten miembros y cambien de organización activa. Todo dato de negocio pertenece a una organización: no existe un scope "personal" sin organización (ver [Aislamiento entre tenants](#aislamiento-entre-tenants)).

El modo multitenant es **opcional**: se puede desactivar con `MULTITENANT=false` para operar como una aplicación de usuario único o equipo fijo sin gestión de organizaciones.

---

## Modo de operación

### `MULTITENANT=true` (por defecto)

Comportamiento completo: los usuarios crean organizaciones, invitan miembros y cambian de org activa desde la UI. Las rutas `/orgs`, `/orgs/new`, `/invitations/accept` y el switcher en el sidebar están disponibles.

### `MULTITENANT=false`

Modo single-tenant: existe una única organización compartida llamada **"Default"** (slug `default`).

- Al hacer login (o registro, OAuth, magic link, 2FA), el usuario se une automáticamente a la org "default" y se le setea el cookie `opencarrito_active_org`.
- Si la org "default" no existe aún, se crea con el primer usuario que inicie sesión (ese usuario pasa a ser `owner`; los siguientes se añaden como `member`).
- Las rutas de gestión de orgs **no se registran** (no hay `/orgs`, ni invitaciones, ni org switcher).
- El middleware `RequireOrgMember` sigue funcionando igual, ya que el usuario siempre es miembro.
- El esquema de BD no cambia: las tablas de organización y las columnas `org_id` existen en ambos modos.

#### Cuándo usar cada modo

| | `MULTITENANT=true` | `MULTITENANT=false` |
|---|---|---|
| Caso de uso | SaaS con múltiples clientes | Herramienta interna / equipo único |
| Gestión de orgs | Manual por el usuario | Automática (org "default") |
| Invitaciones | Sí | No |
| Migración posterior | — | Cambiar a `true` activa todo |

---

## Arquitectura general

### Decisiones de diseño

| Decisión | Elección | Razón |
|---|---|---|
| Org activa en sesión | Cookie separada `opencarrito_active_org` | No contamina `session.Record`; el cambio de org es local al cliente, no requiere mutación de sesión |
| Firma de cookie | HMAC-SHA256 (mismo patrón que `opencarrito_session`) | Consistencia con el código existente, sin dependencias nuevas |
| Tipos en UI | DTOs en `dto.go` por feature (props Inertia) | Desacopla React del dominio; sin carpeta `view/` con templ |
| Dependencias nuevas | Ninguna | Todo con stdlib + paquetes ya declarados en `go.mod` |
| Hook post-login | `Options.PostLoginHook` en auth | Desacopla org del feature auth; se cablea en `main.go` solo cuando `!cfg.Multitenant` |

### Flujo de contexto por request

```
Request
├─ Cookie opencarrito_session  →  RequireAuth  →  authctx.User{ID, Email, Role, DisplayName, AvatarPath}
└─ Cookie opencarrito_active_org  →  RequireTenant / OptionalActiveOrg  →  orgctx.OrgMember{OrgID, OrgName, OrgSlug, UserID, Role}
                                                              ↓
                              RequireActiveOrg (sin org activa: onboarding o 403)
                                                              ↓
                              scope.RequireOrg(ctx) → Scope{UserID, OrgID}  →  repositorio: WHERE org_id = $1
```

---

## Archivos nuevos

### Feature `internal/feature/organization/`

| Archivo | Propósito |
|---|---|
| `organization.go` | Entrypoint: `New()` y `Migrations()` (versiones 032–036) |
| `model.go` | Structs `Organization`, `Member`, `Invitation` |
| `repository.go` | Interface `Repository` |
| `repository_postgres.go` | Implementación SQL raw; incluye `ResolveMember` para el middleware |
| `service.go` | Lógica de negocio: crear org (owner automático), slugify, invitaciones con token HMAC, envío de emails, `EnsureDefaultOrg` para modo single-tenant |
| `handler.go` | HTTP handlers + mapeo model → view DTO |
| `routes.go` | Registro de rutas con role gating |
| `migrations/032_organizations.sql` | Tabla `organizations` |
| `migrations/033_organization_members.sql` | Tabla `organization_members` |
| `migrations/034_organization_invitations.sql` | Tabla `organization_invitations` |

### Platform layer

| Archivo | Propósito |
|---|---|
| `internal/platform/orgctx/orgctx.go` | Struct `OrgMember`, helpers de contexto (`WithOrgMember`, `OrgMemberFromContext`), interface `OrgResolver` |
| `internal/platform/orgcookie/orgcookie.go` | Cookie `opencarrito_active_org` HMAC-firmada (30 días); `Get`, `Set`, `Clear` |
| `internal/platform/middleware/org.go` | `RequireOrgMember(resolver, secret, secure, roles...)` — valida membresía e inyecta `OrgMember`; redirects Inertia cuando aplica |

### UI (Inertia + React)

| Archivo | Propósito |
|---|---|
| `internal/feature/organization/dto.go` | DTOs con tags `json` para props Inertia |
| `web/pages/Orgs/Index.tsx` | Lista de organizaciones |
| `web/pages/Orgs/Create.tsx` | Formulario de creación (incl. selector de industria) |
| `web/pages/Orgs/Show.tsx` | Detalle, miembros e invitaciones |
| `web/pages/Orgs/AcceptInvite.tsx` | Aceptar invitación |
| `web/layouts/AppLayout.tsx` | Org switcher (`useForm` → `POST /orgs/switch`) |

---

## Archivos modificados

| Archivo | Cambio |
|---|---|
| `internal/platform/authctx/authctx.go` | `User` gana campos `DisplayName` y `AvatarPath` |
| `internal/feature/auth/resolver.go` | Resolver propaga `DisplayName` y `AvatarPath` desde `auth.User` |
| `internal/platform/inertia/nav.go` | Prop compartida `nav`: `DisplayName`, `AvatarPath`, `ActiveOrgID`, `Orgs` |
| `web/layouts/AppLayout.tsx` | Sidebar con selector de org (Inertia) cuando el usuario tiene varias orgs |
| `internal/platform/server/router.go` | `Features` gana campo `Org *organization.Feature`; monta rutas según `cfg.Multitenant` |
| `cmd/api/main.go` | Inicializa org antes de auth; cablea `PostLoginHook` cuando `!cfg.Multitenant` |
| `internal/platform/config/config.go` | Agrega `Multitenant bool` (default `true` vía `MULTITENANT` env var) |
| `internal/feature/auth/auth.go` | `Options` gana `PostLoginHook func(w, r, userID)` |
| `internal/feature/auth/handler.go` | `Handler` llama al hook en `establishSession` |
| `internal/feature/organization/organization.go` | `Feature` expone `Service *Service` |

---

## Base de datos

Las migraciones se aplican automáticamente al iniciar el servidor (mismo mecanismo que las migraciones de auth).

### Tabla `organizations`
```sql
CREATE TABLE organizations (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    slug       TEXT NOT NULL UNIQUE,     -- generado desde el nombre, max 50 chars
    logo_path  TEXT,
    created_by TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
```

### Tabla `organization_members`
```sql
CREATE TABLE organization_members (
    id              TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id         TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            TEXT NOT NULL DEFAULT 'member',  -- rol base: 'owner' | 'admin' | 'member'
    role_id         TEXT,                            -- org_roles (ver Roles y permisos)
    created_at      TEXT NOT NULL,
    UNIQUE(organization_id, user_id)
);
```

### Tabla `organization_invitations`
```sql
CREATE TABLE organization_invitations (
    id              TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    email           TEXT NOT NULL,
    role            TEXT NOT NULL DEFAULT 'member',
    invited_by      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash      TEXT NOT NULL UNIQUE,  -- SHA-256 del token raw enviado por email
    expires_at      TEXT NOT NULL,         -- TTL 72 horas
    accepted_at     TEXT,
    created_at      TEXT NOT NULL
);
```

### Columnas `org_id`
Toda tabla con datos de una organización (`clients`, `client_*`, `tax_rates`, `org_subscriptions`, `entity_state_events`, `audit_log`, ...) tiene `org_id` (o `organization_id`) `NOT NULL` con FK a `organizations(id) ON DELETE CASCADE`. No hay filas "personales" con `org_id` nulo. `TestSchemaTenantGuard` lo verifica (ver [Aislamiento entre tenants](#aislamiento-entre-tenants)).

---

## Rutas HTTP

> Las rutas de org solo se registran cuando `MULTITENANT=true`.

### Públicas (sin auth)
```
GET  /invitations/accept?token=<raw>   Página de aceptar invitación
```

### Autenticadas (`RequireAuth`)
```
GET  /orgs                             Lista de organizaciones del usuario
GET  /orgs/new                         Formulario de nueva org
POST /orgs                             Crear org (el creador pasa a ser owner)
POST /orgs/switch                      Cambiar org activa (setea cookie)
POST /invitations/accept               Aceptar invitación (join org)
```

### Org-scoped (`RequireAuth` + `RequireOrgMember`)
```
GET    /orgs/{orgID}                           Detalle de la org (cualquier miembro)
POST   /orgs/{orgID}                           Actualizar nombre (admin, owner)
POST   /orgs/{orgID}/delete                    Eliminar org (owner)

POST   /orgs/{orgID}/members/{uid}/remove      Quitar miembro (admin, owner)
POST   /orgs/{orgID}/members/{uid}/role        Cambiar rol (owner)

POST   /orgs/{orgID}/invitations               Crear invitación (admin, owner)
POST   /orgs/{orgID}/invitations/{id}/revoke   Revocar invitación (admin, owner)
```

---

## Roles y permisos (RBAC por organización)

La autorización se decide por **claves de permiso** (`client.edit`, `team.manage`...), no por el texto del rol. Cada miembro tiene un **rol de la organización** (`organization_members.role_id` → `org_roles`):

| Tipo | Roles | De dónde salen sus permisos |
|---|---|---|
| Sistema | `owner` (Propietario), `admin` (Administrador), `member` (Miembro) | En código: `internal/platform/permission/legacy.go` (el owner siempre tiene todo). No se editan ni se borran. |
| Personalizado | Los que crea la organización (máx. 20 por org) | Tabla `org_role_permissions`, una fila por clave. |

`organization_members.role` (texto `owner|admin|member`) sigue existiendo como **rol base**: cada rol, de sistema o personalizado, declara en `org_roles.base_role` sobre cuál se apoya y al asignarlo se escribe también `role = base_role`. Ese texto alimenta la jerarquía (solo un owner cambia o quita a owners y admins), la guardia del último owner (`ErrLastOwner`) y `admin_emails`. Ese rol base no sustituye a los permisos del rol personalizado: si la BD falla al leerlos, el miembro conserva el último conjunto resuelto o, si no lo hay, queda sin permisos; nunca hereda los del rol base. Un rol personalizado solo puede tener base `admin` o `member` (nunca `owner`); los de base `admin` solo los crea y asigna un owner o admin.

### Tablas

```sql
org_roles(id, organization_id, slug, name, description, base_role, is_system, created_at, updated_at,
          UNIQUE(organization_id, slug), UNIQUE(id, organization_id))
org_role_permissions(organization_id, role_id, permission_key, PRIMARY KEY(role_id, permission_key),
          FOREIGN KEY(role_id, organization_id) REFERENCES org_roles(id, organization_id) ON DELETE CASCADE)
organization_members.role_id / organization_invitations.role_id  -- nullable, FK compuesta (role_id, organization_id)
```

Las FK compuestas impiden que un miembro, una invitación o un permiso apunten a un rol de otra organización aunque el código fallara. Migraciones 220–223 (`internal/feature/organization/migrations`): tablas, columnas `role_id`, backfill idempotente de las organizaciones existentes y **triggers** que siembran los 3 roles de sistema en cada `INSERT` de `organizations` y enlazan `role_id` cuando se inserta o cambia el texto `role`. Por eso todo camino de creación (registro, onboarding, `cmd/onboard-tenant`, seed demo, organización por defecto de single-tenant, SQL directo) queda con sus roles sin código extra. `role_id` es nullable a perpetuidad: sin rol enlazado se usa el conjunto del rol base.

### Resolución

`ResolveMember` rellena `OrgMember.RoleID` **solo para roles personalizados**; `permission.CachedGrants.SetFor` lee sus claves con `GrantsReader` (repositorio de `organization`, cableado en `cmd/api` con `appmw.ConfigureGrants`), descarta las claves `OwnerOnly` y cachea 60 s por rol. Editar o borrar un rol invalida la caché del proceso y la navegación de sus miembros (con varias réplicas, las demás esperan el TTL).

### Garantías anti-escalada (`internal/feature/organization/roles_service.go`)

Se comprueban en el servicio, no solo en la ruta (todo exige `team.manage`):

1. Quien no es owner solo concede (a un rol, a un miembro o en una invitación) permisos que **él mismo tiene**; tampoco edita un rol que contiene permisos que no tiene.
2. Nadie edita ni borra **el rol que tiene** ni cambia su propia membresía.
3. El rol **owner es intocable** y nunca se asigna desde la UI; los roles de sistema no se editan ni borran.
4. Las claves `OwnerOnly` (`settings.delete_org`) nunca se guardan en un rol personalizado; las claves se validan contra el registro (`permission.Known`).
5. Solo un owner modifica a owners o admins; crear o asignar un rol de base `admin` exige ser owner o admin.
6. Borrar un rol con miembros exige reasignarlos a otro rol de la misma organización (nunca el owner); las invitaciones pendientes se mueven con ellos.
7. Crear, editar, cambiar permisos, borrar y reasignar quedan en `audit_log` (`role.created`, `role.updated`, `role.permissions_changed`, `role.deleted`, `member.role_changed`).

### Rutas (`/settings`; equipo y roles solo piden `team.view` / `team.manage`, no `settings.manage`)

```
GET  /settings/roles                    Lista de roles (team.view)
GET  /settings/roles/{id}               Matriz de permisos del rol (team.view)
POST /settings/roles                    Crear rol (team.manage)
POST /settings/roles/{id}               Renombrar (team.manage)
POST /settings/roles/{id}/permissions   Reemplazar permisos (team.manage)
POST /settings/roles/{id}/delete        Borrar con reasignación (team.manage)
POST /settings/members/role             Cambiar el rol de un miembro (role_id, o role legacy admin|member)
POST /settings/members/invite           Invitar con un rol (role_id, o role legacy)
```

### Notas

- Al crear una org, el creador pasa a `owner`; no se puede eliminar ni degradar al último `owner`.
- En modo single-tenant, el primer usuario es `owner` de la org "default"; los siguientes son `member`.
- Para añadir una clave de permiso nueva, ver [CONTRIBUTING.md](../CONTRIBUTING.md#permisos): aparece sola en la matriz de roles.

---

## Cookie `opencarrito_active_org`

- **Nombre:** `opencarrito_active_org`
- **Valor:** `<orgID>.<HMAC-SHA256(orgID, SESSION_SECRET)>` en Base64 URL-safe
- **Duración:** 30 días
- **Flags:** `HttpOnly`, `SameSite=Lax`, `Secure` en producción
- **Cambio de org activa:** `POST /orgs/switch` (multitenant) o automático en login (single-tenant)

---

## Org switcher en el sidebar

Cuando el usuario pertenece a al menos una organización, el sidebar muestra un `<select>` con sus orgs. Al cambiar la selección, Inertia envía `POST /orgs/switch` (`useForm` en `AppLayout`) y el servidor responde con redirect; la visita recarga la página activa. La org activa se resalta en la lista de orgs.

En modo single-tenant el switcher no aparece (el usuario siempre está en la única org).

---

## Aislamiento entre tenants

El aislamiento entre organizaciones es una garantía de aplicación (cada consulta filtra por organización), no de base de datos. Para que no dependa de la memoria de quien escribe el código, se refuerza en cuatro capas y cada una tiene un test.

### 1. Dónde se resuelve la organización activa

La organización activa **nunca** viene del request (ni de un parámetro, ni de un campo de formulario): sale de la cookie firmada `opencarrito_active_org` y se **valida contra la membresía** del usuario autenticado antes de entrar al contexto.

| Middleware | Rol |
|---|---|
| `RequireTenant` (solo `MULTITENANT=true`) | Sin organizaciones: redirige a `/onboarding/organization`. Con organizaciones y sin cookie válida: selecciona la primera. Valida membresía con `ResolveMember`. |
| `OptionalActiveOrg` | Lee la cookie, valida membresía e inyecta `orgctx.OrgMember`. Cookie inválida: la borra y sigue sin organización. |
| `RequireOrgMember(roles...)` | Para rutas de ajustes: exige membresía (y rol) de la organización de la cookie. |
| `RequireActiveOrg` | **Barrera de las rutas con datos de tenant** (`router.go`: `client`, `home` y todo feature nuevo). Sin organización activa: multitenant redirige al onboarding (303); single-tenant intenta restaurar la organización "default" (igual que el `PostLoginHook`) y, si no puede, responde 403. El handler nunca se ejecuta sin organización. |

En `MULTITENANT=false` la organización "default" se asigna en el login (`PostLoginHook`); si la cookie caduca o se borra, `RequireActiveOrg` la restaura en el siguiente request con `EnsureDefaultOrg`.

### 2. Scope estricto: no existe el scope "personal"

`scope.RequireOrg(ctx)` es la **única** forma de obtener un `scope.Scope{UserID, OrgID}` desde el contexto y garantiza que `OrgID` no esté vacío: devuelve `scope.ErrUnauthorized` sin usuario y `scope.ErrNoActiveOrg` sin organización activa. Se eliminaron `scope.FromContext` y `Scope.IsPersonal()` (devolvían un `OrgID` vacío que, mal usado, consultaba sin filtro de tenant); ningún feature real usaba datos "personales".

```go
func (s *Service) Get(ctx context.Context, id string) (Item, error) {
    sc, err := scope.RequireOrg(ctx) // falla si no hay usuario u organización activa
    if err != nil {
        return Item{}, err
    }
    return s.repo.Get(ctx, sc, id)
}
```

Reglas para repositorios (ver `internal/feature/client/repository_postgres.go`):

- Cada método recibe el `Scope` (u `orgID`) y filtra por `org_id` **dentro del SQL**, no en el handler.
- Las operaciones por `id` filtran por organización **y** por id (`WHERE org_id = $1 AND id = $2`). Un `UPDATE`/`DELETE` que no afecta filas devuelve `ErrNotFound` (nunca éxito silencioso).
- Un registro de otra organización responde exactamente igual que uno inexistente (404), sin filtrar su existencia.
- `org_id` en un `INSERT` sale del scope, nunca del payload.
- Las referencias que llegan en el payload (`tax_rate_id`, `source_id`, `client_location_id`, ids de sedes y contactos) se **verifican contra la organización**: las FK de la BD solo comprueban existencia global. El servicio de `client` descarta los ids de hijos que no pertenecen al cliente y el repositorio rechaza con `ErrInvalidReference` las referencias a filas de otra organización.

### 3. Guardia de esquema

`TestSchemaTenantGuard` (`internal/platform/migrateall/schema_guard_test.go`) aplica el catálogo **completo** de migraciones en una base temporal y falla si alguna tabla no tiene columna `org_id`/`organization_id` y tampoco figura en `globalTables` (usuarios, sesiones y tokens, geografía de Chile, catálogo de planes, `schema_migrations`, rate limit...). El mensaje de error explica qué hacer: agregar `org_id` con FK y filtrar en el SQL, o declarar la tabla global con una razón. También falla si `globalTables` tiene entradas obsoletas, para mantener la lista honesta.

### 4. Tests de aislamiento cruzado (patrón a copiar)

Con dos organizaciones A y B, un usuario de A no puede leer, listar, editar, archivar/restaurar ni borrar datos de B: todo responde "no encontrado" y los datos de B quedan intactos. Cada feature con datos de tenant debe tener el suyo:

| Test | Cubre |
|---|---|
| `internal/feature/client/isolation_test.go` | Repositorio, servicio (ids de hijos, referencias cruzadas, scope requerido) y handlers HTTP de clientes, contactos y sedes |
| `internal/feature/organization/isolation_test.go` | Impuestos, miembros, invitaciones, logo, cambio de organización y rutas de ajustes |
| `internal/platform/migrateall/tenant_isolation_test.go` | `home` |

`make feature NAME=foo` genera el feature con repositorio filtrado por org, servicio con `scope.RequireOrg` y un `isolation_test.go` base para copiar y ampliar.

### Por qué no se usa Row Level Security (RLS)

PostgreSQL RLS daría defensa en profundidad en la base, pero no se adoptó: con `database/sql` y un pool de conexiones, las políticas necesitan `SET LOCAL app.org_id = ...` dentro de una transacción **por request** (o una conexión dedicada por request), porque un `SET` de sesión se filtra entre requests que reutilizan la conexión del pool. Eso obligaría a (1) abrir una transacción en un middleware y propagar el `*sql.Tx` a todos los repositorios, que hoy usan `*sql.DB` directamente, (2) reescribir cada repositorio para aceptar un ejecutor transaccional, (3) separar el rol de migraciones (dueño de las tablas, que se salta RLS) del rol de la aplicación, y (4) tratar aparte los jobs, webhooks y CLIs que operan sin request. Si el producto lo exige (compliance, datos muy sensibles), el camino es: rol de aplicación sin `BYPASSRLS`, `ALTER TABLE ... ENABLE ROW LEVEL SECURITY` + política `USING (org_id = current_setting('app.org_id'))` por tabla, y `TestSchemaTenantGuard` como inventario de las tablas que deben llevarla.

---

## Variables de entorno relevantes

| Variable | Descripción | Por defecto |
|---|---|---|
| `MULTITENANT` | `true` = modo multitenant completo; `false` = org única automática | `true` |
| `SESSION_SECRET` | Firma del cookie `opencarrito_active_org` (mismo secreto que la sesión) | — |

---

## Ejemplo de uso desde código

```go
// En un handler protegido por RequireOrgMember:
func (h *Handler) MiHandler(w http.ResponseWriter, r *http.Request) {
    member, _ := orgctx.OrgMemberFromContext(r.Context())
    // member.OrgID  → ID de la org activa
    // member.Role   → "owner" | "admin" | "member"
    // member.UserID → ID del usuario actual

    // Filtrar datos por org:
    items, err := h.repo.ListByOrg(r.Context(), member.OrgID)
}
```

```go
// Montar una ruta org-scoped:
r.With(appmw.RequireOrgMember(resolver, secret, secure, "admin", "owner")).
    Post("/orgs/{orgID}/alguna-accion", h.AlgunaAccion)
```
