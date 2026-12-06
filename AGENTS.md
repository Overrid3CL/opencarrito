# AGENTS.md

Reglas para cualquier agente (o persona) que escriba código en Opencarrito.
Léelo completo antes de tocar el repositorio. Es corto a propósito.

## Qué es esto

Opencarrito es un carrito de compras para Chile que se agrega a cualquier sitio
con un `<script>` y atributos HTML. Servidor en Go + PostgreSQL, panel en
Inertia + React, widget en TypeScript. Licencia MIT.

- Qué construimos y qué no: [docs/PRD.md](docs/PRD.md)
- Decisiones de arquitectura: [docs/adr/](docs/adr/README.md)
- Orden de trabajo y dependencias: [docs/ejecucion.md](docs/ejecucion.md)
- Contrato de la API pública: [docs/contracts/public-api.openapi.yaml](docs/contracts/public-api.openapi.yaml)
- Convenciones del código base (rutas, migraciones, permisos, tests): `docs/base/AGENTS.md` y `CONTRIBUTING.md`. Existen después del change `f0-01-importar-base`.

## Cómo se trabaja

Todo el trabajo se hace por **changes de OpenSpec** en `openspec/changes/<id>/`.
Un change = una rama = un pull request.

1. Lee, en este orden: `proposal.md`, `design.md`, `specs/**/spec.md`, `tasks.md` del change que te asignaron.
2. Implementa las tareas **en el orden escrito**. Marca cada casilla `- [x]` en el mismo commit que la completa.
3. Cada escenario de `specs/` se convierte en al menos un test automático. El nombre del test cita el escenario.
4. Antes de abrir el PR corre las verificaciones de la sección «Listo» del `tasks.md`. Pega la salida en el PR.
5. No archives el change. Lo archiva quien revisa, después del merge.

Si el change no alcanza para decidir algo, **detente y pregunta en el issue**.
No inventes: una decisión nueva es un ADR nuevo o un cambio al `design.md`, y eso lo aprueba el arquitecto.

## Reglas que no se rompen

1. **Código limpio de origen.** Este repositorio es público y MIT.
   - No copies código, SQL, textos ni datos de repositorios privados, aunque tengas acceso a ellos.
   - No copies código, CSS, plantillas ni textos de Snipcart ni de otro producto propietario.
   - La única base permitida es `boilerplate-saas-workos` (MIT), importada en `f0-01`.
   - Dependencias nuevas: solo licencias MIT, BSD, Apache-2.0, ISC o MPL-2.0, y solo si el `design.md` del change las nombra.
2. **El servidor nunca confía en el cliente.** Precios y totales salen del catálogo guardado en el servidor. El cliente envía identificadores y cantidades, nunca precios.
3. **Dinero en enteros.** Usa `amount.Minor` (`int64`, pesos chilenos sin decimales). Prohibido `float64` para dinero. No uses `internal/platform/money` en código de comercio.
4. **El estado de un pago solo cambia después de consultar a la pasarela.** Nunca por lo que diga el navegador o el cuerpo de un webhook. Ver ADR-0007.
5. **Nunca se llama a un servicio externo dentro de una transacción de base de datos.**
6. **No inventes datos de APIs externas.** Si la documentación de una pasarela no confirma un campo, un código o una URL, no lo asumas: anótalo en el PR y detente.
7. **Secretos:** nunca en logs, en respuestas, en el repositorio ni en tests. Las credenciales de pasarelas se guardan cifradas (ADR-0007).
8. **Aislamiento entre tiendas.** Toda tabla de comercio lleva `org_id` y toda consulta filtra por `org_id` en el SQL. Cada feature nueva trae su test de aislamiento entre dos organizaciones.
9. **Rutas.** Todo lo que consume el widget o una pasarela vive bajo `/api/`. Fuera de `/api/` un middleware consume el cuerpo JSON y otro exige CSRF.
10. **Migraciones.** Usa solo los números asignados a tu change en `docs/ejecucion.md`. Nunca renumeres ni edites una migración ya mezclada.
11. **Contratos congelados.** No cambies `docs/contracts/`, las interfaces Go ni los esquemas SQL definidos en un `design.md` sin aprobación. Si están mal, dilo en el issue.
12. **Tests.** No se desactiva, salta ni borra un test para que CI pase.

## Estilo

- Documentación, mensajes de commit, textos de interfaz y mensajes de error para personas: **español**.
- Identificadores de código, nombres de tablas y columnas, códigos de error de la API (`cart_invalid`): **inglés**.
- En los specs, las palabras normativas se escriben `MUST` y `SHALL`, en inglés, porque el validador las exige.
- Frontend con **bun** (nunca `npm`, `pnpm` ni `yarn`). Go con las herramientas del `Makefile`.
- Commits pequeños, en imperativo: `Agrega validación de RUT`.

## Cuando termines

El PR lleva: el id del change, la lista de tareas completadas, la salida de las
verificaciones y cualquier duda o supuesto. Un PR implementa un solo change.
