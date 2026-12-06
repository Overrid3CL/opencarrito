# ADR-0005: Precios validados contra un catálogo sincronizado

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

Los productos se definen con atributos HTML en el sitio del comerciante.
Cualquiera puede cambiar `data-item-price` en su navegador. El servidor
necesita una fuente de precios que el comprador no controle.

Hay dos formas conocidas: que el servidor descargue la página del producto al
momento de pagar y compare, o que el comerciante entregue su catálogo al
servidor por adelantado.

## Decisión

1. En F1 la única fuente de precios es un **catálogo que el comerciante
   sincroniza** con `PUT /api/v1/catalog`, autenticado con una API key secreta.
2. La sincronización **reemplaza el catálogo completo**: los productos que no
   vienen quedan archivados. Es idempotente.
3. Para sitios Astro, la integración `@opencarrito/astro` arma el catálogo
   leyendo los atributos `data-item-*` del HTML ya compilado y lo sincroniza al
   terminar el build. El comerciante no escribe el catálogo a mano.
4. **El widget nunca envía precios.** Envía identificadores y cantidades. El
   servidor pone los precios desde el catálogo.
5. El widget envía además el total que le mostró al comprador
   (`expected_total`). Si no coincide con el calculado, el servidor responde
   `409 total_changed` con el total correcto y no crea el pedido. El widget lo
   muestra y pide confirmar.
6. La validación por descarga de la página queda para F2, como alternativa para
   quien no puede publicar un catálogo.

## Consecuencias

- Manipular el precio en el navegador no tiene efecto sobre lo que se cobra.
- El servidor no hace peticiones a URLs que llegan desde el navegador, así que
  en F1 no existe la superficie de ataque SSRF.
- Si el comerciante cambia un precio y no vuelve a compilar el sitio, el
  catálogo y el HTML difieren. La regla 5 lo resuelve a favor del catálogo y de
  forma visible para el comprador.
- Un sitio que no es Astro debe llamar a `PUT /api/v1/catalog` por su cuenta
  hasta que exista una herramienta de línea de comandos (F1b).

## Alternativas descartadas

- **Descargar la página al pagar, en F1:** es la pieza con más riesgo de
  seguridad del proyecto y agrega una dependencia en tiempo real con el sitio
  del comerciante. El primer usuario es un sitio Astro, donde el catálogo es
  más simple y más robusto.
- **Firmar los atributos en el HTML:** exige que el sitio tenga un secreto al
  compilar igual que el catálogo, y además agrega criptografía al widget.
