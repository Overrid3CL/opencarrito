# Tasks

Cada paquete se entrega con sus tests de tabla en el mismo commit. Los valores
de los tests son **exactamente** los de los escenarios de `specs/`.

## 1. Montos

- [x] 1.1 `internal/platform/amount/amount.go`: tipo, constantes, errores, `New`,
      `Parse`, `Mul`, `Sum`, `VATIncluded`, `Format` y JSON, con las firmas de `design.md`.
- [x] 1.2 `internal/platform/amount/amount_test.go`: un test de tabla por
      requisito de `specs/montos/spec.md`.
- [x] 1.3 Test de propiedad sin dependencias nuevas: para 100 000 totales
      generados con `math/rand` y semilla fija más los bordes `0`, `1`, `118`, `119`,
      `120` y `Max`, comprobar `net + vat == total`, `net >= 0` y `vat >= 0`
      (escenario «Neto más IVA es el total»).
- [x] 1.4 Tests de JSON: `12990` se lee; `12990.5`, `-1`, `"12990"` y
      `1000000000000` se rechazan.

## 2. RUT

- [x] 2.1 `internal/platform/rut/rut.go`: `Normalize` y `Valid`.
- [x] 2.2 `internal/platform/rut/rut_test.go`: tablas con todos los valores de
      `specs/rut/spec.md`.

## 3. Regiones

- [x] 3.1 `internal/platform/regioncl/regioncl.go` con los datos de la tabla de
      `design.md` y el comentario de fuente.
- [x] 3.2 `internal/platform/regioncl/regioncl_test.go`: orden, cantidad, nombres,
      validación, y que modificar el resultado de `All()` no altera una segunda llamada.

## 4. Cifrado

- [x] 4.1 `internal/platform/secretbox/secretbox.go` según `design.md`.
- [x] 4.2 `internal/platform/secretbox/secretbox_test.go`: un test por escenario de
      los requisitos «Cifrado autenticado con datos asociados» y «Formato con
      versión», más `KeyFromBase64` con 32 bytes, 16 bytes y base64 inválido, y `Box`
      sin clave.

## 5. Configuración

- [x] 5.1 `internal/platform/config/config.go` y `validate.go`: `SecretsKey`. Tests
      de los tres escenarios de «Clave maestra de configuración».
- [x] 5.2 `.env.example`: documentar `OPENCARRITO_SECRETS_KEY`.

## 6. Listo

- [x] 6.1 `go test ./internal/platform/amount/... ./internal/platform/rut/... ./internal/platform/regioncl/... ./internal/platform/secretbox/... ./internal/platform/config/... -race -count=1`.
- [x] 6.2 `grep -rn "float" internal/platform/amount/` no devuelve nada.
- [x] 6.3 `make lint && make test`.
- [x] 6.4 `openspec validate f0-04-primitivas-comercio --strict`.
- [x] 6.5 CI en verde. Los cinco jobs pasaron sobre `eaccd54` (rama actualizada con `main`).
