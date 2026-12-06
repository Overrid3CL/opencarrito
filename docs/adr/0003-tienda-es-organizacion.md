# ADR-0003: Una tienda es una organización; modo de prueba por clave

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

La base es multi-tenant por organización: tablas con `org_id`, miembros,
roles, permisos y pruebas de aislamiento. Un carrito necesita además separar
ventas de prueba de ventas reales.

## Decisión

1. **Una tienda es exactamente una organización.** No existe `store_id`. La
   tabla `stores` tiene `org_id` como clave primaria y guarda la configuración
   de comercio. Un comerciante con dos sitios crea dos organizaciones.
2. Todas las tablas de comercio llevan `org_id TEXT NOT NULL REFERENCES
   organizations(id) ON DELETE CASCADE`, y sus identificadores son `TEXT` con un
   UUID, igual que en la base.
3. **El modo lo decide la clave publicable** con la que el widget llama:
   `pk_test_…` o `pk_live_…`. Pedidos y pagos guardan `livemode BOOLEAN`.
4. Son **por modo**: pedidos, pagos, numeración de pedidos y credenciales de
   pasarela.
5. Son **compartidos entre modos**: catálogo, dominios permitidos y
   configuración de la tienda.
6. Los usuarios del panel, sus roles y permisos son los de la base. Las
   features de comercio registran sus propias claves de permiso.

## Consecuencias

- Se reutilizan sin cambios el aislamiento, los permisos y la auditoría.
- Un pedido de prueba nunca se mezcla con uno real: toda consulta de pedidos y
  pagos filtra por `org_id` **y** `livemode`.
- No se puede tener un catálogo distinto en prueba y en producción. Si hace
  falta, se usa una segunda organización.

## Alternativas descartadas

- **Varias tiendas por organización:** duplica el modelo de tenencia y sus
  pruebas para un caso que hoy nadie pide.
- **Bases de datos o esquemas separados por modo:** complica las migraciones.
