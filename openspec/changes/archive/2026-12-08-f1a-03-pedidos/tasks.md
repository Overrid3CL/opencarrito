# Tasks

Los nombres de campos JSON se copian de
`docs/contracts/public-api.openapi.yaml`. Si el contrato y este change se
contradicen, detente y pregunta en el issue.

## 1. Cálculo

- [x] 1.1 `internal/feature/order/pricing/pricing.go`: tipos, `CheckCart` y `Total`.
- [x] 1.2 `pricing_test.go`, tests de tabla: los escenarios de «Validación del
      carrito contra el catálogo» (incluido el orden de los problemas), los totales
      de «Pedido válido» y «Retiro habilitado», y un desbordamiento
      (999 unidades de un producto a 999999999999).

## 2. Datos

- [x] 2.1 `migrations/320_orders.sql` con el esquema de `design.md`; `order.go` con
      `Migrations()` y `New`; registrar en `migrateall/catalog.go` y regenerar el golden.
- [x] 2.2 `token.go` y su test: largo 43, alfabeto base64url, hash hexadecimal de
      64 caracteres, `HashToken` rechaza formas inválidas, 1000 tokens distintos.
- [x] 2.3 `model.go`, `errors.go`, `repository.go`, `repository_postgres.go`:
      insertar pedido con líneas y número, leer por hash de token, por id, con
      bloqueo, marcar pagado, vencer. Tests contra Postgres.
- [x] 2.4 `service.go`: `Create` con los seis pasos de `design.md`, `GetByToken`,
      `GetByTokenAnyStore`, `GetByID`, `GetForUpdate`, `MarkPaid`, `FlagForReview`,
      `ExpireDue`. Tests de los requisitos
      «Los precios salen del catálogo», «Método de entrega disponible»,
      «Confirmación del total», «Orden de las validaciones», «Vencimiento»,
      «Marcar como pagado en un solo lugar» y «Marca de revisión».
- [x] 2.5 Test del escenario «Creación concurrente» (20 goroutines, `-race`) y de
      «Secuencias separadas».
- [x] 2.6 `isolation_test.go`: «Catálogo de otra tienda» y los cuatro casos de
      «Token de otra tienda, de otro modo, desconocido o mal formado».

## 3. HTTP

- [x] 3.1 `request.go`: lectura y validación de formato. Test de tabla con un caso
      por regla y los escenarios de «Validación de los datos del comprador».
- [x] 3.2 `dto.go` y `handler_public.go`. Tests de handler que comparan el JSON
      completo de: 201, 409 `total_changed`, 422 `cart_invalid`,
      422 `shipping_method_unavailable`, 422 `validation_failed` y 404.
- [x] 3.3 Test que valida las respuestas 201 y 200 contra el contrato: todos los
      campos `required` de `Order` y `CreatedOrder` están presentes, y la respuesta
      de `GET` no tiene `token`.
- [x] 3.4 Test del escenario «Demasiados pedidos» con el router completo (el
      límite ya lo aplica `publicapi.Mount` desde `f1a-01`).
- [x] 3.5 `cmd/api/main.go`: crear la feature, llenar `Routes.CreateOrder` y
      `Routes.GetOrder`, registrar `orderFeature.Jobs()`.

## 4. Logs

- [x] 4.1 `internal/platform/redact/` con test de tabla: rutas de pedido, de pago
      bajo un pedido (`/api/public/v1/orders/<token>/payments`), de enlace público
      (`/p/<token>`) y rutas sin credenciales.
- [x] 4.2 `middleware/logger.go` y `middleware/metrics.go` usan `redact.Path`. Test
      del escenario «El token no llega a los logs» capturando la salida de `slog`.

## 5. Listo

- [x] 5.1 `make lint && make test`.
- [x] 5.2 `grep -rn "status = 'paid'" internal/ --include=*.go` solo encuentra la
      consulta de `MarkPaid` (y tests). Pegar la salida en el PR.
- [x] 5.3 Comprobación manual con `curl`, salida pegada en el PR: crear un pedido,
      consultarlo, y un `total_changed`.
- [x] 5.4 `openspec validate f1a-03-pedidos --strict`.
- [x] 5.5 CI en verde. Los jobs `test`, `lint`, `docker` y `govulncheck` pasaron en el PR; `e2e` no corrió ahí porque el PR estaba apilado sobre otra rama, y pasó sobre `main` después de mezclar.
