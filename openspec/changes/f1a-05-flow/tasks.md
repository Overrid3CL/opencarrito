# Tasks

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
