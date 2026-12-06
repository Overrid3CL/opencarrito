# ADR-0009: API pública bajo `/api/public/v1` con clave publicable

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

El widget corre en el dominio del comerciante y llama al servidor desde otro
origen, sin sesión. La base tiene dos middlewares globales que afectan a esas
llamadas: uno exige CSRF y otro consume el cuerpo JSON de toda petición que no
sea `GET`. Ambos exceptúan las rutas que empiezan con `/api/`.

## Decisión

1. Hay tres superficies HTTP además del panel:

   | Prefijo | Quién llama | Autenticación |
   |---|---|---|
   | `/api/public/v1/*` | El widget, desde el navegador del comprador | Clave publicable + origen permitido |
   | `/api/hooks/*` | Las pasarelas | Ninguna; solo disparan `Reconcile` (ADR-0007) |
   | `/api/v1/*` | El sitio del comerciante al compilar, o sus sistemas | API key secreta de la base |

2. **Todo lo que no es el panel vive bajo `/api/`.** Sin excepciones.
3. **Clave publicable:** `pk_test_` o `pk_live_` más 24 caracteres. Viaja en la
   cabecera `X-Opencarrito-Key`. No es un secreto: identifica la tienda y el
   modo. No autoriza a leer nada que no sea la configuración pública.
4. **Origen:** si la petición trae `Origin`, su nombre de host debe estar en los
   dominios permitidos de la tienda. Se ignoran el puerto y el prefijo `www.`.
   Con claves de prueba se aceptan además `localhost` y `127.0.0.1`.
5. **CORS** no es una barrera de seguridad, solo evita que otro sitio use la
   clave desde un navegador. La seguridad real está en que el servidor pone los
   precios (ADR-0005) y en los tokens de pedido (ADR-0006).
6. La respuesta a `OPTIONS` (preflight) no puede identificar la tienda porque el
   navegador no envía la clave: se responde permitiendo el origen que pregunta,
   y la petición real es la que se valida.
7. Las rutas de retorno desde la pasarela son navegaciones del navegador: no
   llevan clave y se autorizan con el token del pedido en la ruta.
8. **Errores:** el sobre único de la base,
   `{"error":{"code","message","fields"?,"request_id"}}`. Los códigos son
   estables y en inglés; los mensajes, en español.
9. **Límite de peticiones** por IP en toda la superficie pública, con el
   limitador de la base.
10. El contrato es `docs/contracts/public-api.openapi.yaml`. Un test compara
    las rutas montadas con ese archivo.

## Consecuencias

- El widget funciona sin cookies de terceros.
- Cualquiera puede leer la clave publicable del HTML. Está previsto.
- Cambiar el contrato exige cambiar el archivo OpenAPI en el mismo PR, y el
  test lo obliga.

## Alternativas descartadas

- **Rutas `/public/*` y `/hooks/*` fuera de `/api/`:** el middleware de
  formularios vaciaría el cuerpo JSON antes de llegar al handler, y ese fallo no
  se ve en tests unitarios.
- **Clave en la URL:** queda en logs e historiales.
