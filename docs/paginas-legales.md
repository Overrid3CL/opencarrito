# Páginas legales (`/terms` y `/privacy`)

El opencarrito trae dos páginas públicas (no requieren sesión) enlazadas desde el pie de las pantallas de auth (`AuthLayout`) y desde el registro («Al crear tu cuenta aceptas…»):

| Ruta | Página React | Qué es |
|------|--------------|--------|
| `/terms` | `web/pages/Legal/Terms.tsx` | Términos y condiciones |
| `/privacy` | `web/pages/Legal/Privacy.tsx` | Política de privacidad |

> **El texto es una PLANTILLA genérica** (y así lo muestra un aviso amarillo en pantalla). No es asesoría legal: reemplázalo por el contenido revisado por tu abogado antes de salir a producción. Los pasajes entre `[corchetes]` son huecos a completar.

## Dónde editar

- **Texto:** directamente en `Terms.tsx` y `Privacy.tsx` (JSX; son documentos versionados con el código a propósito, para poder auditar qué versión estaba vigente en una fecha dada).
- **Fecha de revisión:** constante `LastUpdated` en `internal/feature/legal/legal.go` (`YYYY-MM-DD`). Actualízala cada vez que cambies el texto.
- **Aviso de plantilla:** al terminar de reemplazar el texto, elimina el bloque `role="note"` de `web/components/legal/legal-document.tsx`.
- **Marco visual** (cabecera, fecha, bloque del responsable): `web/components/legal/legal-document.tsx`. El nombre del producto sale de la prop compartida `appName`.
- **Responsable del servicio** (bloque al pie): variables de entorno opcionales `LEGAL_ENTITY_NAME`, `LEGAL_ENTITY_ADDRESS` y `LEGAL_CONTACT_EMAIL` (por defecto, la dirección de `MAIL_FROM`). Los datos vacíos no se muestran. Se cargan en `internal/platform/config/legal.go` y se inyectan en `cmd/api/main.go`.

## Aceptación en el registro

El registro muestra la aceptación implícita («Al crear tu cuenta aceptas los Términos y la Política de privacidad», con enlaces en pestaña nueva). No hay casilla obligatoria ni columna que guarde la fecha de aceptación. Si tu producto necesita prueba de aceptación, agrega un checkbox obligatorio validado en el servidor y una columna con la versión/fecha aceptada (usa una versión de migración libre del catálogo) y actualiza los E2E que registran usuarios.

## Tests

`internal/feature/legal/legal_test.go` (rutas públicas y props), `internal/platform/server/router_search_legal_test.go` (montaje en el router) y `web/lib/legal.test.ts`.
