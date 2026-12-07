# Enlaces públicos firmados

Acceso **sin cuenta** a **un** recurso de una organización mediante un token opaco, con expiración y revocación. El ejemplo vivo es «Compartir» en la ficha de un cliente: un resumen de solo lectura (contacto y ubicaciones) que se manda por WhatsApp o correo.

Hay un solo mecanismo y un registro de *resolvers* por tipo de recurso.

## Piezas

| Pieza | Dónde |
|-------|-------|
| Primitivas (acuñar, hashear, URL, cabeceras, `RedactPath`) | `internal/platform/publiclink` |
| Feature: tabla `public_links` (migración 225), servicio, registro de resolvers, rutas, job de limpieza | `internal/feature/publiclink` |
| Ejemplo: resolver de cliente | `internal/feature/client/public_link.go` |
| UI: botón/diálogo «Compartir», layout y páginas públicas | `web/components/public-links/ShareDialog.tsx`, `web/layouts/PublicLayout.tsx`, `web/pages/PublicLink/*` |

Rutas:

- `GET /p/{token}` — pública, sin sesión, con rate limit por IP (`publiclink.RateLimitPerMin`, 30/min).
- `GET /public-links/?type=&id=`, `POST /public-links/`, `POST /public-links/{id}/revoke` — JSON, dentro del grupo autenticado (`RequireActiveOrg`), exigen el permiso `publiclink.manage` (owner y admin; member no). Las mutaciones pasan por CSRF.

Esquema `public_links`: `id`, `org_id` (FK con `ON DELETE CASCADE`), `resource_type`, `resource_id`, `token_hash` (único), `created_by` (FK `ON DELETE SET NULL`), `created_at`, `expires_at`, `revoked_at`, `last_used_at`, `use_count`.

Configuración: `PUBLIC_LINK_MAX_DAYS` (por defecto 30) acota la duración máxima. El creador elige entre 1, 7, 30 y 90 días, recortadas a ese tope; nunca una fecha libre. El enlace usa `APP_BASE_URL`. Hay un máximo de 20 enlaces activos por recurso.

## Modelo de amenaza (breve)

| Amenaza | Mitigación |
|---------|------------|
| Fuga de la base de datos | Solo se guarda el SHA-256 del token; el token en claro vive únicamente en la URL entregada al creador (se muestra una vez, no se lista ni se audita). |
| Adivinar tokens | 32 bytes aleatorios (256 bits), forma validada antes de consultar, rate limit por IP, comparación del hash en tiempo constante. |
| Enumerar enlaces | Token desconocido, mal formado, vencido o revocado, organización bloqueada o recurso eliminado responden **idéntico**: 404 con la misma página genérica. |
| Ver datos de otra organización | La organización sale del enlace, nunca de la entrada del visitante; cada resolver filtra por ella en el SQL. Al crear, el resolver comprueba que el recurso sea de la organización del usuario (otra organización responde «no encontrado»). |
| Fuga por `Referer`, buscadores o cachés | `Referrer-Policy: no-referrer`, `X-Robots-Tag: noindex, nofollow, noarchive`, `Cache-Control: no-store` (también en el 404) y `<meta name="robots">` en el layout. |
| El token en los logs | El logger y las métricas sustituyen `/p/{token}` por `/p/:token` (`publiclink.RedactPath`). Si activas Sentry, configura tu scrubbing para esa ruta: Sentry captura la URL de una petición que entra en pánico. |
| Más datos de los previstos | El resolver construye un DTO con **lista blanca** de campos; nunca serializa el modelo de dominio. |
| Abuso por un usuario con acceso | Solo `publiclink.manage`; las API keys nunca gestionan enlaces; crear y revocar quedan en `audit_log` (`public_link.created`, `public_link.revoked`, sin token ni hash). |

Fuera de alcance: un enlace es un secreto portador, quien lo recibe puede reenviarlo. La mitigación es la expiración corta y la revocación.

### Decisiones

- **Sin sesión de visitante por cookie.** Cada enlace es una sola página de solo lectura, así que el token viaja en la URL en cada petición y no se escribe nada en el navegador del visitante. Si un recurso necesita interacción de varios pasos, añade una sesión propia encima de `internal/platform/publiclink`.
- **Suscripción.** Una organización **bloqueada** (`AccessMode` `blocked`, p. ej. suspendida) deja de servir sus enlaces (404 genérico). En modo solo lectura se siguen sirviendo: el enlace ya es de solo lectura. Se decidió así porque un tenant sin servicio no debería seguir publicando datos. Si falla la consulta de acceso se responde 500 (no se disfraza de enlace muerto).
- **Respuesta 404**, no 200, para los enlaces muertos: todos los casos comparten estado, así que no filtra nada.
- **Limpieza.** El job `publiclink.cleanup` (cada 6 h) borra los enlaces vencidos o revocados hace más de 30 días.

## Registrar un resolver para otro recurso

1. En la feature del recurso, un archivo `public_link.go` con un tipo que implemente `publiclink.Resolver`:

   ```go
   func (r *InvoiceResolver) Type() string { return "invoice" } // estable: se guarda en la base

   // Al crear (usuario autenticado): el recurso existe y es de sc.OrgID.
   func (r *InvoiceResolver) Lookup(ctx context.Context, sc scope.Scope, id string) (string, error) {
       inv, err := r.repo.Get(ctx, sc, id) // WHERE org_id = $1 AND id = $2
       if errors.Is(err, ErrNotFound) {
           return "", publiclink.ErrNotFound
       }
       return inv.Number, err // etiqueta para la auditoría
   }

   // En la ruta pública (sin usuario): la organización viene de link.OrgID.
   func (r *InvoiceResolver) Render(ctx context.Context, link publiclink.Link) (publiclink.Page, error) {
       inv, err := r.repo.Get(ctx, scope.Scope{OrgID: link.OrgID}, link.ResourceID)
       if errors.Is(err, ErrNotFound) {
           return publiclink.Page{}, publiclink.ErrResourceUnavailable
       }
       return publiclink.Page{Component: "PublicLink/Invoice", Props: map[string]any{"invoice": toPublicDTO(inv)}}, err
   }
   ```

   Reglas: DTO público de lista blanca (sin ids internos, notas ni datos de otras entidades), filtro por organización en el SQL y `ErrResourceUnavailable` cuando el recurso ya no deba servirse (eliminado, archivado).
2. En `cmd/api/main.go`: `publicLinkFeature.Service.MustRegisterResolver(invoice.NewPublicLinkResolver(invoiceFeature.Repo))`.
3. Una página `web/pages/PublicLink/Invoice.tsx` con `PublicLayout` (copia `Client.tsx`), y el botón en la pantalla del recurso: `<ShareDialog resourceType="invoice" resourceId={id} />` visible con `can(PERM.publicLinkManage)`.
4. Tests: que el resumen no contenga datos internos, aislamiento entre dos organizaciones y el caso de recurso archivado/eliminado (referencia: `internal/feature/client/public_link_test.go`).

No hace falta tocar permisos, auditoría, migraciones ni rutas: son genéricas.
