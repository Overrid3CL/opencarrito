# ADR-0001: Base importada y estructura del repositorio

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

Opencarrito necesita usuarios del panel, organizaciones, permisos, migraciones,
correo, tareas en segundo plano y despliegue. El autor mantiene
`boilerplate-saas-workos` (MIT), que ya trae todo eso en Go + chi + Inertia +
React + PostgreSQL.

## Decisión

1. El código de `boilerplate-saas-workos` se **copia** a la raíz de este
   repositorio en el change `f0-01-importar-base`. No es una dependencia ni un
   fork con historia compartida: desde el import, el código es de Opencarrito.
2. El módulo Go pasa a llamarse `github.com/Overrid3CL/opencarrito`.
3. Se conserva la estructura de la base. No se crea un directorio `apps/`.

```
cmd/                      binarios (api, migrate, …)
internal/platform/        infraestructura sin reglas de negocio
internal/feature/<name>/  un dominio por carpeta (vertical slice)
web/                      panel (Inertia + React)
packages/core/            TypeScript puro compartido (sin DOM)
packages/widget/          widget del comprador
packages/astro/           integración para Astro
examples/astro-basic/     tienda de ejemplo y pruebas de punta a punta
docs/                     PRD, ADR, contratos, guías
openspec/                 specs y changes
```

4. Los dominios de comercio son features: `store`, `catalog`, `order`,
   `payment`, `publicapi`. Se crean con `make feature NAME=<name>` y siguen el
   patrón de una feature existente.
5. Acceso a datos con repositorios escritos a mano sobre `pgx`, y migraciones
   SQL numeradas por feature, como hace la base. No se agregan generadores de
   código SQL ni otro sistema de migraciones.

## Consecuencias

- El repositorio está en verde desde el primer commit de código.
- Las mejoras futuras de la base no llegan solas: se portan a mano si valen la pena.
- La base trae ejemplos que Opencarrito no necesita (`client`, `assistant`). Se
  retiran al final de F1a (`f1a-11-retirar-ejemplos`), cuando los pedidos ya
  ocupan su lugar en la API, el seed y las pruebas. Retirarlos antes dejaría
  esas piezas sin contenido.
- Los archivos de la base que chocan con los de este repositorio (`AGENTS.md`,
  `README.md`) se guardan en `docs/base/`.

## Alternativas descartadas

- **Monorepo con `apps/server`:** obliga a mover todo el código de la base y a
  reescribir sus rutas en scripts, Dockerfile y CI, sin beneficio.
- **Depender de la base como módulo Go:** la base no está pensada como
  biblioteca; sus paquetes son `internal/`.
