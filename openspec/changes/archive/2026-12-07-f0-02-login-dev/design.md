# Design

## Context

En la base, `internal/feature/auth/handler.go` delega `ShowLogin`, `Login`,
`ShowRegister`, `Register` y `Logout` en `WorkOSAuthenticator`
(`internal/feature/auth/workos.go`). Después de autenticar con WorkOS, el
autenticador llama a `handler.establishSession(w, r, userID)`, que abre la
**sesión local**. El middleware `RequireAuth` solo mira esa sesión local. Por
eso un driver alternativo solo necesita encontrar o crear el usuario y llamar a
`establishSession`.

## Goals / Non-Goals

**Goals:**
- Entrar al panel sin servicios externos en desarrollo, tests y CI.
- Que sea imposible dejarlo activo en producción por accidente.
- Pruebas de punta a punta en verde.

**Non-Goals:**
- Contraseñas, MFA, verificación de correo.
- Modificar el camino de WorkOS.

## Decisions

### Configuración

En `internal/platform/config/config.go`:

```go
// AuthDriver selects how panel users sign in.
const (
	AuthDriverWorkOS = "workos"
	AuthDriverDev    = "dev"
)

type Config struct {
	// …
	AuthDriver string // AUTH_DRIVER; default AuthDriverWorkOS
}
```

En `internal/platform/config/validate.go`:

- `AuthDriver` debe ser `workos` o `dev`; si no, error.
- `IsProduction() && AuthDriver == dev` → error.
- Las comprobaciones existentes de `WORKOS_*` en producción se mantienen. No
  aplican cuando el driver es `dev` (que en producción ya es inválido).

### Handler

En `internal/feature/auth/handler.go`, cada uno de estos métodos empieza con
una bifurcación por driver. El camino `workos` queda exactamente como está.

| Método | Con driver `dev` |
|---|---|
| `ShowLogin` | Renderiza la página Inertia `Auth/DevLogin` |
| `Login` | Lee `email` con `httpx.EnsureForm(r)` + `r.PostFormValue("email")`; normaliza (`strings.TrimSpace` + minúsculas); valida; busca o crea el usuario; llama a `h.establishSession(w, r, user.ID)`; redirige a `/` |
| `ShowRegister`, `Register` | Redirige a `/login` |
| `Logout` | `h.sess.Clear(w, r)` y redirige a `/login` |

Validación del correo: `net/mail.ParseAddress` y además que la dirección
resultante sea igual a la entrada normalizada (rechaza `Ana <ana@x.cl>`).
Error con `inertia.ValidationError` sobre el campo `email`.

El cuerpo se lee con `PostFormValue`, no con `r.Body`: fuera de `/api/` el
middleware `httpx.FormMiddleware` ya consumió el cuerpo (ver `docs/base/AGENTS.md`).

### Crear el usuario

Un método nuevo en el repositorio de `auth`:

```go
// FindOrCreateDevUser returns the user with this email, creating it (verified,
// without workos_user_id) when it does not exist. Only the dev driver calls it.
FindOrCreateDevUser(ctx context.Context, email string, now time.Time) (User, error)
```

Implementación en `repository_postgres.go` con `INSERT … ON CONFLICT (email) DO
NOTHING` seguido de `SELECT`, reutilizando las columnas que ya escribe
`upsertUser` en `workos.go`. El rol global es el valor por defecto (`user`).

### Página

`web/pages/Auth/DevLogin.tsx`: usa `AuthLayout`, un campo `email`, un botón
«Entrar» y un aviso fijo: «Inicio de sesión de desarrollo. No disponible en
producción.» Formulario con React Hook Form + Zod + `useInertiaRHF`, igual que
los demás formularios (ver `CONTRIBUTING.md`).

### Pruebas de punta a punta

`web/e2e/helpers/auth.ts`:

- `loginUser(page, email)`: va a `/login`, llena el campo con
  `page.getByLabel('Correo electrónico').fill(email)` y envía con
  `page.click('button[type="submit"]')`. No se usa `#email`: `FormControl`
  (`web/components/ui/form.tsx`) genera el `id` del campo, así que ese selector
  no existe. No se agrega un `id` fijo al `Input`: rompería la asociación con
  su etiqueta.
- `registerUser(page, email)`: pasa a ser un alias de `loginUser`.
- Se eliminan `TEST_PASSWORD` y todo uso de `#password`.

El job `e2e` de `.github/workflows/ci.yml` y `web/playwright.config.ts`
agregan `AUTH_DRIVER: dev` al entorno del servidor. Se quitan del job las
variables que ya no existen (`REQUIRE_EMAIL_VERIFICATION`, `ALLOW_REGISTRATION`,
`LOGIN_RATE_LIMIT_PER_MIN`) **solo si** `grep` confirma que el código no las lee.

### El job `e2e` no llega a correr las pruebas

Al importar la base se vio que el job `e2e` falla **antes** de ejecutar una sola
prueba. El paso `bunx playwright install chromium --with-deps` termina con
`Playwright does not support chromium on ubuntu26.04-x64`: `ubuntu-latest` ya
es Ubuntu 26.04 y Playwright 1.56.0 no lo soporta.

Se fija el runner **solo de ese job**: `runs-on: ubuntu-24.04`. Los demás jobs
siguen en `ubuntu-latest`.

No se sube la versión de Playwright: es un cambio de dependencia que este
change no necesita y que obligaría a revisar las cinco suites. Si
`ubuntu-24.04` deja de existir como runner, **detente y pregunta en el issue**.

### Archivos

- **Crea:** `web/pages/Auth/DevLogin.tsx`, `internal/feature/auth/dev_login_test.go`.
- **Modifica:** `internal/platform/config/config.go`, `validate.go` y sus tests;
  `internal/feature/auth/handler.go`, `repository.go`, `repository_postgres.go`;
  `web/e2e/helpers/auth.ts` y los specs de `web/e2e/` que usen contraseña;
  `web/playwright.config.ts`; `.github/workflows/ci.yml`; `.env.example`;
  `docs/base/AGENTS.md` (un párrafo sobre `AUTH_DRIVER`).
- **Dependencias nuevas:** ninguna.

## Risks / Trade-offs

- **Un driver que abre sesión solo con el correo es peligroso si llega a
  producción.** Mitigación: la validación de configuración lo impide y hay un
  test que lo fija. El valor por defecto es `workos`.
- **Dos caminos de autenticación que mantener.** El camino `dev` no comparte
  código con WorkOS salvo `establishSession`, así que no puede romperlo.
