# ADR-0006: Carrito en el navegador, pedido en el servidor

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

Un carrito puede vivir en el servidor desde el primer producto agregado o solo
en el navegador hasta que el comprador decide pagar. Lo primero permite
recuperar carritos abandonados; lo segundo no necesita ninguna llamada al
servidor para navegar la tienda.

## Decisión

1. **El carrito vive solo en el navegador** (`localStorage`) hasta el checkout.
   El servidor no tiene el recurso «carrito» en F1.
2. Al confirmar sus datos, el widget envía el carrito completo en una sola
   llamada, `POST /api/public/v1/orders`. El servidor valida contra el catálogo,
   calcula los totales y crea el **pedido** con los totales congelados.
3. El pedido se identifica frente al comprador con un **token** aleatorio de
   32 bytes. Quien tiene el token puede ver ese pedido y pagarlo; nada más.
4. El servidor guarda solo el SHA-256 del token, y el token no aparece en los
   logs.
5. Un pedido sin pagar vence a las 2 horas y pasa a `expired`.
6. Estados del pedido en F1a: `pending_payment`, `paid`, `expired`,
   `cancelled`. Los nombres son propios de Opencarrito.

## Consecuencias

- Navegar y llenar el carrito no genera tráfico ni datos personales en el servidor.
- No hay carritos abandonados que recuperar. Cuando esa función entre (F3) se
  agregará un carrito en servidor, opcional y con consentimiento.
- Quedan pedidos `expired` de compradores que no pagaron. Son pocos datos y
  sirven para medir abandono.
- Calcular el envío antes de crear el pedido no necesita servidor en F1a porque
  la tarifa es fija y viene en la configuración pública. Con despacho por
  comuna (F1b) se agregará un endpoint de cotización sin estado.

## Alternativas descartadas

- **Carrito en servidor desde el inicio:** seis endpoints más, sincronización
  entre pestañas y servidor, y datos de visitantes que nunca compran.
