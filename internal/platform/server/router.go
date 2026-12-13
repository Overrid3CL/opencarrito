package server

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/admin"
	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/apiv1"
	"github.com/Overrid3CL/opencarrito/internal/feature/auditlog"
	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/feature/home"
	"github.com/Overrid3CL/opencarrito/internal/feature/legal"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/feature/search"
	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/Overrid3CL/opencarrito/internal/platform/security"
	"github.com/Overrid3CL/opencarrito/internal/platform/terminology"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Features struct {
	Auth   *auth.Feature
	Home   *home.Feature
	Org    *organization.Feature
	// Admin is the platform operator panel (/admin). Optional.
	Admin *admin.Feature
	// Outbox is the outbound-message outbox; with Admin set it mounts the
	// "Mensajes salientes" screen under /admin. Optional.
	Outbox *outbox.Feature
	// AuditLog es Configuración -> Auditoría (/settings/audit). Optional.
	AuditLog *auditlog.Feature
	// APIKeys (Configuración -> API keys) and APIV1 (public API /api/v1). Optional;
	// the API is mounted only when both are set.
	APIKeys *apikey.Feature
	APIV1   *apiv1.Handler
	// Store es Configuración → Tienda. PublicAPI es /api/public/v1, fuera de la sesión.
	Store     *store.Feature
	PublicAPI *publicapi.Feature
	// Payment es el núcleo de pagos. Fake, si no es nil, monta la pasarela simulada.
	Payment *payment.Feature
	// Catalog es /catalog (solo lectura) y el servicio que usa /api/v1/catalog.
	Catalog *catalog.Feature
	// Order es /orders (solo lectura) en el panel.
	Order *order.Feature
	// Coupon es /coupons: cupones de descuento del panel.
	Coupon *coupon.Feature
	// Shipping es Configuración → Despacho: zonas y tarifas por peso.
	Shipping *shipping.Feature
	// Webhook es Configuración → Webhooks.
	Webhook *webhook.Feature
	// Search is the global search endpoint (GET /search, header Ctrl/Cmd+K).
	// Optional; features register their sources on Search.Service.
	Search *search.Feature
	// Legal serves the public /terms and /privacy pages. Optional.
	Legal *legal.Handler
	// PublicLinks serves the signed public links: GET /p/{token} (no session) and
	// the /public-links management endpoints (publiclink.manage). Optional.
	PublicLinks *publiclink.Feature
}

func New(cfg config.Config, db *sql.DB, features Features) chi.Router {
	return NewWithLimiter(cfg, db, features, ratelimit.NewMemory())
}

func NewWithLimiter(cfg config.Config, db *sql.DB, features Features, limiter ratelimit.Limiter) chi.Router {
	if limiter == nil {
		limiter = ratelimit.NewMemory()
	}
	if features.Org != nil {
		inertia.ConfigureNav(features.Org, cfg.Multitenant)
		inertia.ConfigureNavModules(features.Org)
	}
	r := chi.NewRouter()
	if cfg.SentryDSN != "" {
		r.Use(sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle)
	}
	r.Use(appmw.RequestID)
	r.Use(audit.RequestContext) // IP del cliente para audit.Recorder
	r.Use(appmw.Logger)
	r.Use(chimw.Recoverer)
	if cfg.MetricsEnabled {
		r.Use(appmw.Metrics)
	}
	r.Use(security.SecurityHeaders(cfg))
	r.Use(flash.Middleware(cfg))
	r.Use(security.CSRF(cfg))
	r.Use(httpx.FormMiddleware)
	r.Use(inertia.Middleware)

	if cfg.MetricsEnabled {
		r.Handle("/metrics", MetricsHandler(cfg.MetricsToken, promhttp.Handler()))
	}

	r.Get("/health", Liveness)
	r.Get("/ready", Readiness(db))

	r.Get("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, "static/manifest.json")
	})
	r.Get("/sw.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Service-Worker-Allowed", "/")
		http.ServeFile(w, r, "static/sw.js")
	})
	r.Get("/offline.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, "static/offline.html")
	})

	sess := features.Auth.Store
	resolver := features.Auth.Resolver

	r.Handle("/static/*", staticMount("static"))

	// Legal documents: public (readable before creating an account).
	if features.Legal != nil {
		r.Group(func(r chi.Router) {
			r.Use(limiter.Limit(cfg.RateLimitPerMin, time.Minute))
			legal.RegisterRoutes(r, features.Legal)
		})
	}

	// Signed public links (GET /p/{token}): no session, no tenant middleware;
	// the organization comes from the link and the route carries its own,
	// tighter per-IP rate limit.
	if features.PublicLinks != nil {
		publiclink.RegisterPublicRoutes(r, features.PublicLinks.Handler, limiter)
	}

	r.Group(func(r chi.Router) {
		r.Use(limiter.Limit(cfg.RateLimitPerMin, time.Minute))
		var extraAuth []func(http.Handler) http.Handler
		if features.Org != nil && cfg.Multitenant {
			secret := []byte(cfg.Session.Secret)
			secure := cfg.CookiesSecure()
			extraAuth = append(extraAuth, appmw.RequireTenant(features.Org, features.Org.Resolver, secret, secure))
		}
		auth.RegisterRoutes(r, features.Auth.Handler, sess, cfg, resolver, limiter, extraAuth...)
	})

	if features.Org != nil && cfg.Multitenant {
		organization.RegisterPublicRoutes(r, features.Org.Handler)
	}

	// Public API: authenticated ONLY with organization API keys (never with the
	// browser session), outside the session/tenant groups below.
	if features.APIKeys != nil && features.APIV1 != nil {
		authOpts := apikey.AuthOptions{Limiter: limiter, PerKeyPerMin: cfg.APIRateLimitPerMin}
		apiv1.RegisterRoutes(r, features.APIV1, apikey.NewAuthenticator(features.APIKeys.Service, authOpts).Middleware)
	}
	if features.PublicAPI != nil {
		publicapi.Mount(r, features.PublicAPI, limiter)
	}
	if features.Payment != nil {
		payment.MountDev(features.Payment.Fake, r)
	}

	r.Group(func(r chi.Router) {
		r.Use(appmw.RequireAuth(sess, resolver))
		if features.Org != nil {
			secret := []byte(cfg.Session.Secret)
			secure := cfg.CookiesSecure()
			if cfg.Multitenant {
				r.Use(appmw.RequireTenant(features.Org, features.Org.Resolver, secret, secure))
			}
			r.Use(appmw.OptionalActiveOrg(features.Org.Resolver, secret, secure))
			// Vocabulary of the organization's industry (see
			// docs/industrias-y-terminologia.md): from here on terminology.T and
			// the shared nav props speak that vertical's words.
			r.Use(terminology.WithTerminology(terminology.StaticStore{}))
			r.Post("/orgs/switch", features.Org.Handler.SwitchActiveOrg)
			organization.RegisterSettingsRoutes(r, features.Org.Handler, features.Org.Resolver, secret, secure)
			if features.AuditLog != nil {
				features.AuditLog.Handler.SetOrgService(features.Org.Service)
				auditlog.RegisterSettingsRoutes(r, features.AuditLog.Handler, features.Org.Resolver, secret, secure)
			}
			if features.APIKeys != nil {
				apikey.RegisterSettingsRoutes(r, features.APIKeys.Handler, features.Org.Resolver, secret, secure)
			}
			if features.Store != nil {
				store.RegisterSettingsRoutes(r, features.Store.Handler, features.Org.Resolver, secret, secure)
			}
			if features.Shipping != nil && features.Shipping.Panel != nil {
				shipping.RegisterSettingsRoutes(r, features.Shipping.Panel, features.Org.Resolver, secret, secure)
			}
			if features.Payment != nil && features.Payment.Settings != nil {
				payment.RegisterSettingsRoutes(r, features.Payment.Settings, features.Org.Resolver, secret, secure)
			}
			if features.Webhook != nil && features.Webhook.Settings != nil {
				webhook.RegisterSettingsRoutes(r, features.Webhook.Settings, features.Org.Resolver, secret, secure)
			}
			if cfg.Multitenant {
				organization.RegisterOnboardingRoutes(r, features.Org.Handler)
			}
		}
		// Rutas con datos de tenant: exigen organización activa (membresía validada).
		// Sin ella: onboarding (multitenant) o recuperación de la org por defecto /
		// 403 (single-tenant). Ver docs/multitenant-organizations.md.
		r.Group(func(r chi.Router) {
			r.Use(appmw.RequireActiveOrg(cfg.Multitenant, activeOrgRecoverer(cfg, features.Org)))
			if features.Catalog != nil {
				catalog.RegisterRoutes(r, features.Catalog.Handler)
			}
			if features.Order != nil && features.Order.Panel != nil {
				order.RegisterRoutes(r, features.Order.Panel)
			}
			if features.Coupon != nil && features.Coupon.Panel != nil {
				coupon.RegisterRoutes(r, features.Coupon.Panel)
			}
			if features.Home != nil && features.Home.Handler != nil {
				home.RegisterRoutes(r, features.Home.Handler)
			}
			if features.PublicLinks != nil {
				publiclink.RegisterRoutes(r, features.PublicLinks.Handler)
			}
			if features.Search != nil {
				search.RegisterRoutes(r, features.Search.Handler, limiter, search.DefaultRateLimitPerMin)
			}
		})
		if features.Org != nil && cfg.Multitenant {
			organization.RegisterAuthenticatedInviteRoute(r, features.Org.Handler)
		}
	})

	// Platform admin panel: deliberately OUTSIDE the tenant/subscription groups above.
	if features.Admin != nil {
		var adminMounts []func(chi.Router)
		if features.Outbox != nil {
			adminMounts = append(adminMounts, features.Outbox.MountAdmin) // /admin/outbox
		}
		admin.RegisterRoutes(r, features.Admin.Handler, sess, resolver, cfg.Session.FreshAge, adminMounts...)
	}

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		inertia.RenderNotFound(w, r)
	})

	return r
}
