# Tasks

## 1. Configuración

- [x] 1.1 `internal/platform/config/config.go`: constantes `AuthDriverWorkOS` y
      `AuthDriverDev`, campo `Config.AuthDriver` leído de `AUTH_DRIVER` con valor
      por defecto `workos`.
- [x] 1.2 `internal/platform/config/validate.go`: rechazar valores desconocidos y
      rechazar `dev` en producción. Tests en `validate_test.go` para los escenarios
      «Sin variable se usa WorkOS» (valor por defecto), «Valor desconocido»,
      «Producción con driver dev» y «Desarrollo con driver dev».
- [x] 1.3 `.env.example`: documentar `AUTH_DRIVER` junto al bloque `WORKOS_*`, con
      la advertencia de que `dev` no arranca en producción.

## 2. Servidor

- [x] 2.1 `internal/feature/auth/repository.go` y `repository_postgres.go`:
      método `FindOrCreateDevUser`. Test en `repository_postgres_test.go`: crea la
      primera vez, no duplica la segunda.
- [x] 2.2 `internal/feature/auth/handler.go`: bifurcación por driver en
      `ShowLogin`, `Login`, `ShowRegister`, `Register` y `Logout`, según la tabla de
      `design.md`. No modificar `workos.go`.
- [x] 2.3 `internal/feature/auth/dev_login_test.go`: un test por escenario de
      «Inicio de sesión local con correo», «Registro y cierre de sesión con el
      driver dev» y «El driver workos no ofrece inicio de sesión local». Montar
      `httpx.FormMiddleware` en el router del test.

## 3. Panel

- [x] 3.1 `web/pages/Auth/DevLogin.tsx` según `design.md`.

## 4. Pruebas de punta a punta

- [x] 4.1 `web/e2e/helpers/auth.ts`: `loginUser` y `registerUser` sin contraseña.
      Actualizar los specs de `web/e2e/` que llamen a estas funciones con contraseña
      o que dependan de pantallas de registro que ya no existen.
- [x] 4.2 `web/playwright.config.ts` y `.github/workflows/ci.yml`: `AUTH_DRIVER=dev`
      en el entorno del servidor del job `e2e`. En ese mismo job, cambiar
      `runs-on: ubuntu-latest` por `runs-on: ubuntu-24.04` (ver «El job `e2e` no
      llega a correr las pruebas» en `design.md`). No tocar el `runs-on` de los
      demás jobs.
- [x] 4.3 Correr `cd web && bunx playwright test` en local y dejar las cinco
      suites en verde. Si un spec prueba una función que la base eliminó (registro
      con contraseña, 2FA), borrar **ese caso** y decirlo en el PR.
      CI e2e: https://github.com/Overrid3CL/opencarrito/actions/runs/47850489657/job/146740322721

## 5. Documentación

- [x] 5.1 `docs/base/AGENTS.md`: párrafo «Inicio de sesión en desarrollo» que
      explique `AUTH_DRIVER=dev`.
- [x] 5.2 `README.md`, sección «Desarrollo»: agregar `AUTH_DRIVER=dev` al
      procedimiento de arranque local. En la línea de estado, reemplazar
      «Todavía no hay código ejecutable. Este repositorio contiene la
      especificación con la que se va a construir.» por «Ya corre el panel de
      administración; el carrito todavía no.».

## 6. Listo

- [x] 6.1 `make lint && make test`.
- [x] 6.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [x] 6.3 `cd web && bunx playwright test` en verde.
- [x] 6.4 Comprobación manual: con `APP_ENV=production AUTH_DRIVER=dev` el proceso
      termina con error antes de escuchar. Pegar la salida en el PR.
- [x] 6.5 `openspec validate f0-02-login-dev --strict`.
- [x] 6.6 CI en verde, incluido el job `e2e`.
      Run: https://github.com/Overrid3CL/opencarrito/actions/runs/47850489657
      Job e2e: https://github.com/Overrid3CL/opencarrito/actions/runs/47850489657/job/146740322721
