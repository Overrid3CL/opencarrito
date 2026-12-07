# Proposal

## Why

Los changes de F1a necesitan cuatro piezas pequeñas y sin estado: montos en
enteros con el cálculo de IVA, validación de RUT, la lista de regiones y el
cifrado de credenciales. Escritas una vez, con tests de tabla, evitan que cada
feature las reinvente de forma distinta. La base no trae ninguna utilizable: su
paquete `money` usa `float64` (ADR-0004).

## What Changes

- `internal/platform/amount`: tipo `Minor`, aritmética con control de
  desbordamiento, IVA incluido, lectura y formato de pesos.
- `internal/platform/rut`: validación y normalización de RUT.
- `internal/platform/regioncl`: las 16 regiones de Chile con código y nombre.
- `internal/platform/secretbox`: cifrado AES-256-GCM para secretos en reposo.
- Configuración `OPENCARRITO_SECRETS_KEY`.

Todo se escribe desde cero (ADR-0011). Ninguna pieza toca la base de datos ni
agrega rutas.

**Fuera de alcance:** comunas; productos exentos de IVA; otras monedas.

**Depende de:** `f0-01-importar-base`.

## Capabilities

### New Capabilities

- `montos`: representación del dinero y cálculo del IVA incluido.
- `rut`: validación y forma normalizada del RUT chileno.
- `regiones`: catálogo de regiones de Chile.
- `cifrado-secretos`: cifrado de secretos guardados en la base de datos.

### Modified Capabilities

Ninguna.

## Impact

- Cuatro paquetes nuevos bajo `internal/platform/`, `internal/platform/config`
  y `.env.example`.
- Dependencias nuevas: ninguna (solo la biblioteca estándar de Go).
- Decisiones: ADR-0004, ADR-0007, ADR-0011.
