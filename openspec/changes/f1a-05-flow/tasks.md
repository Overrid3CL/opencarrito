# Tasks

## 0. Correcciones de la revisión (después de la sección 5)

La revisión recorrió Configuración → Pagos en un navegador. Encontró esto:

- [x] 0.1 **Guardar credenciales no funciona desde la página.**
      `web/pages/Settings/Payments.tsx` envía un `FormData`, Inertia lo manda
      como `multipart/form-data`, y `httpx.EnsureForm` solo lee formularios
      `urlencoded` y JSON: el servidor recibe los campos vacíos y responde
      «Este campo es obligatorio.». Enviar un objeto plano
      (`router.post(url, { api_key: …, secret_key: … })`), como hacen las demás
      páginas con `useForm`. No tocar `httpx.EnsureForm`.
- [x] 0.2 Vaciar los campos del formulario cuando el guardado termina bien
      (`onSuccess`). Hoy la clave secreta queda escrita en el campo.
- [x] 0.3 Los errores de un campo se muestran solo en el formulario que se
      envió. Hoy un error del modo de prueba aparece también bajo los campos
      del modo real, porque las claves de error son las mismas.
- [x] 0.4 El aviso de «Credenciales guardadas» dice «modo de prueba» o «modo
      real», no «modo test» ni «modo live».
- [ ] 0.5 `internal/feature/payment/service_start.go`: cuando
      `Gateway.Create` devuelve error, registrarlo con
      `slog.Error("payment create", "payment_id", …, "gateway", …, "err", …)`.
      Hoy el pago queda `failed` con `gateway_error` y el motivo de la pasarela
      (por ejemplo `flow: create: http 401: code=…`) no queda en ningún lado:
      unas credenciales mal copiadas no se pueden diagnosticar. Test que
      captura la salida de `slog` y comprueba que no contiene las credenciales.
- [ ] 0.6 Test de handler que envía las credenciales como JSON
      (`Content-Type: application/json`), que es lo que manda el navegador
      después de 0.1.
- [ ] 0.7 `web/e2e/payments.spec.ts`: con el login de desarrollo, abrir
      `/settings/payments`, escribir credenciales inventadas en el modo de
      prueba, guardar, ver «Configurado» y los campos vacíos, habilitar y ver
      «Habilitada». Comprobar que el modo real no ofrece «Habilitar». En
      `.github/workflows/ci.yml`, job `e2e`, un paso antes de las pruebas:
      `echo "OPENCARRITO_SECRETS_KEY=$(openssl rand -base64 32)" >> "$GITHUB_ENV"`.
- [ ] 0.8 Volver a correr 7.1, 7.2 y `cd web && bunx playwright test`, y pegar
      la salida en el PR.

## 1. Verificar la documentación de Flow (bloquea todo lo demás)

- [x] 1.1 Leer la documentación oficial de la API de Flow y escribir
      `docs/pasarelas/flow.md` con la estructura de `design.md`. Cada dato con su enlace.
- [x] 1.2 Comparar con la tabla «Lo que creemos de Flow» de `design.md` y anotar
      en el PR cada diferencia.
- [x] 1.3 Revisar la lista «Detente y pregunta» de `design.md`. Si alguna condición
      se cumple, o si no pudiste abrir la documentación, **detente aquí** y
      escribe en el issue. No sigas con la sección 3.

## 2. Credenciales

- [x] 2.1 `migrations/335_gateway_configs.sql`; registrar en `payment.Migrations()`
      y regenerar el golden de `migrateall`.
- [x] 2.2 `credentials.go`, `credentials_postgres.go`: `CredentialStore` completo.
      Tests de «Credenciales cifradas por tienda, pasarela y modo», «Habilitar
      exige credenciales completas» y «Desarrollo sin clave maestra».
      `LiveGate`, `LiveAvailable` y `ErrLiveNotVerified` con test de
      `LiveAvailable` (pasarela sin la interfaz, con `true` y con `false`).
- [x] 2.3 Test de aislamiento: «Credenciales de otra tienda».
- [x] 2.4 `internal/platform/config/validate.go`: clave maestra obligatoria en
      producción. Tests de «Producción sin clave maestra». `.env.example` y documentación.

## 3. Adaptador

- [x] 3.1 `gateway/flow/sign.go` y `sign_test.go`.
- [x] 3.2 `gateway/flow/status.go` y su test: «Estados conocidos» y «Estado desconocido».
- [x] 3.3 `gateway/flow/client.go` y `flow.go`, con `LiveReady()` devolviendo `false`.
- [x] 3.4 `flow_test.go` con el servidor de prueba: escenarios de «Ambiente según
      el modo», «Crear el cobro», «Consultar el estado» y «Fallos de red y
      respuestas inválidas».
- [x] 3.5 Test que busca en los mensajes de error y en `Detail` las credenciales
      del test y la firma, y falla si aparecen.
- [x] 3.6 Registrar la pasarela en `cmd/api/main.go`.

## 4. Panel

- [x] 4.1 `permissions.go`; clave en `permission/legacy.go`, `web/lib/permissions.ts`
      (`paymentManage`) y sección en `web/lib/settings-nav.ts`.
- [x] 4.2 `handler_settings.go`, `routes_settings.go`; montar en `router.go`.
      Tests: «Página de pagos» (inspeccionar las props serializadas buscando el
      secreto), «Auditoría», «Miembro sin permiso», «Habilitar sin credenciales»,
      los tres escenarios de «Modo real solo para pasarelas verificadas» (con
      una pasarela de prueba) y los dos de «Flow sin modo real hasta la compra
      de prueba» (con el adaptador real).
- [x] 4.3 `web/pages/Settings/Payments.tsx`, con el aviso del modo real cuando
      `liveAvailable` es falso.

## 5. Integración

- [x] 5.1 Test de integración en Go con el router completo y el servidor de prueba
      de Flow: habilitar `flow` en modo de prueba → `GET /config` lo lista → crear
      pedido → iniciar pago → el servidor de prueba pasa el cobro a pagado →
      `POST` a la ruta de retorno → el pedido queda `paid`.
- [x] 5.2 Test «Deshabilitar con un pago en curso».

## 6. Dejar lista la compra de prueba

La compra contra el ambiente de pruebas de Flow **no** es parte de este change:
es `f1a-12-verificar-flow`. Este PR se mezcla sin ella. El agente **no**
inventa su resultado.

- [x] 6.1 Escribir en `docs/pasarelas/flow.md`, sección «Datos de prueba», el
      procedimiento paso a paso para la compra de prueba.
- [x] 6.2 Escribir en `docs/pasarelas/flow.md` la sección «Estado de
      verificación» con el contenido de `design.md`.

## 7. Listo

- [x] 7.1 `make lint && make test`.
- [x] 7.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [x] 7.3 `git grep -n -i "secretkey\|secret_key\|apikey" -- ':!*_test.go' ':!docs/'`:
      revisar que ningún resultado sea un valor real ni un log. Pegar la salida en el PR.
- [x] 7.4 `openspec validate f1a-05-flow --strict`.
- [x] 7.5 CI en verde.
