# Proposal

## Why

Una tienda de ropa no puede vender sin que el comprador elija la talla. Hoy
cada combinación tendría que ser un producto distinto, con su propio botón.
El PRD pide para F1b «campos personalizados con modificadores de precio
(talla, color)».

## What Changes

- **Opciones en el catálogo**: un producto puede declarar hasta 5 opciones
  (por ejemplo «Talla»), cada una con sus valores y un modificador de precio
  por valor (por ejemplo «XL», +$2.000).
- **Opciones en el botón**: atributo `data-item-options` (las opciones del
  producto) y `data-item-selected` (lo ya elegido en la página, opcional).
- **Elegir en el carrito**: cada línea muestra un selector por opción. No se
  puede continuar al checkout con una opción sin elegir.
- **Líneas por combinación**: el mismo producto con opciones distintas ocupa
  líneas distintas. La cantidad máxima se cuenta por producto.
- **Precio en el servidor**: precio unitario = precio del catálogo + los
  modificadores de lo elegido. El pedido guarda lo elegido.
- **Se ve en todas partes**: Resumen, pedido público, panel (catálogo y
  detalle del pedido), correos y cuerpo del webhook.
- **Astro**: la integración extrae `data-item-options` y lo sincroniza.

**Fuera de alcance:** campos de texto libre (grabado, dedicatoria); opciones
que cambian el peso, la imagen o el stock; opciones opcionales (toda opción
declarada se debe elegir); precios por combinación (solo suma de
modificadores).

**Depende de:** `f1b-04-cotizacion`.

## Capabilities

### New Capabilities

- `variantes`: opciones de un producto con modificador de precio, desde el
  catálogo hasta el pedido.

### Modified Capabilities

- `catalogo`: la sincronización acepta y valida `options`.
- `pedidos`: la validación del carrito reconoce líneas con opciones.
- `widget-carrito`: las operaciones del carrito trabajan por línea, no por
  producto.
- `integracion-astro`: extrae las opciones del HTML compilado.

## Impact

- **Contrato público**: `options` en los ítems de `POST /quotes` y
  `POST /orders`; `options` en `OrderItem`; código nuevo `options_invalid` e
  `index` en los problemas de `cart_invalid`. **No aditivo**: `duplicated`
  pasa a significar «mismo producto y mismas opciones».
- **API privada** (`docs/openapi.yaml`): `options` en `CatalogProductInput` y
  `CatalogProduct`.
- **Base de datos**: migración `355` (`catalog_products.options`) y `356`
  (`order_items.options`).
- **Widget**: atributos nuevos, selectores en el carrito, clave de línea.
- **`@opencarrito/astro`**: lee un atributo más. Sube la versión menor.
- **Cuerpo del webhook**: `options` en cada ítem.
- **Sin dependencias nuevas.**
