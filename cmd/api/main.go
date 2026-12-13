package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	sentry "github.com/getsentry/sentry-go"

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
	"github.com/Overrid3CL/opencarrito/internal/feature/ordermail"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment/gateway/flow"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/feature/search"
	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
	"github.com/Overrid3CL/opencarrito/internal/platform/logx"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/Overrid3CL/opencarrito/internal/platform/server"
	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		slog.Error("invalid configuration", "err", err)
		os.Exit(1)
	}
	logx.Setup(cfg)

	if cfg.SentryDSN != "" {
		if err := sentry.Init(sentry.ClientOptions{
			Dsn:              cfg.SentryDSN,
			Environment:      cfg.AppEnv,
			Release:          sentryRelease(),
			TracesSampleRate: 0.1,
		}); err != nil {
			slog.Error("sentry init failed", "err", err)
		} else {
			defer sentry.Flush(2 * time.Second)
			slog.Info("sentry enabled")
		}
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		slog.Error("database open failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		slog.Error("migrations failed", "err", err)
		os.Exit(1)
	}
	slog.Info("migrations ok")

	mailer := mail.New(cfg)

	blobStore, err := storage.New(context.Background(), cfg.Storage.StoragePlatformConfig())
	if err != nil {
		slog.Error("storage init failed", "err", err)
		os.Exit(1)
	}
	slog.Info("storage ready", "driver", cfg.Storage.Driver)

	avatarStore := auth.NewAvatarStore(blobStore)
	logoStore := organization.NewOrgLogoStore(blobStore)

	orgFeature, err := organization.New(db, cfg, mailer, organization.HandlerDeps{}, organization.FeatureOptions{LogoStore: logoStore})
	if err != nil {
		slog.Error("organization feature init failed", "err", err)
		os.Exit(1)
	}

	// RBAC por organización: los roles personalizados leen sus permisos de la BD.
	// La caché es la misma que usan los middlewares y el servicio la invalida al
	// editar o borrar un rol (ver internal/feature/organization/roles_service.go).
	grants := permission.NewCachedGrants(orgFeature.Roles)
	appmw.ConfigureGrants(grants)
	orgFeature.Service.SetGrants(grants)


	authOpts := auth.Options{Config: cfg, Mailer: mailer, AvatarStore: avatarStore}
	if !cfg.Multitenant {
		secret := []byte(cfg.Session.Secret)
		secure := cfg.CookiesSecure()
		authOpts.PostLoginHook = func(w http.ResponseWriter, r *http.Request, userID string) {
			org, err := orgFeature.Service.EnsureDefaultOrg(r.Context(), userID)
			if err != nil {
				slog.Error("ensure default org on login", "err", err, "user", userID)
				return
			}
			orgcookie.Set(w, org.ID, secret, secure)
		}
	}

	authFeature, err := auth.New(db, authOpts)
	if err != nil {
		slog.Error("auth feature init failed", "err", err)
		os.Exit(1)
	}

	auditLogFeature := auditlog.New(db, cfg)

	// Webhooks salientes (docs/webhooks.md, ADR-0012): se crea antes del outbox
	// para registrar el Sender del canal "webhook".
	webhookFeature, err := webhook.New(db, cfg, webhook.Options{Audit: auditLogFeature.Recorder})
	if err != nil {
		slog.Error("webhook feature init failed", "err", err)
		os.Exit(1)
	}

	// Outbox de mensajes salientes (docs/outbox.md)
	outboxFeature, err := outbox.New(db, cfg, outbox.Options{
		Mailer: mailer,
		Audit:  auditLogFeature.Recorder,
		Senders: map[string]outbox.Sender{
			"webhook": webhookFeature.Sender,
		},
	})
	if err != nil {
		slog.Error("outbox feature init failed", "err", err)
		os.Exit(1)
	}
	webhookFeature.SetOutbox(outboxFeature.Service)

	adminFeature := admin.New(db, cfg, admin.Options{
		Sessions: authFeature.Store,
	})

	apiKeyFeature, err := apikey.New(db, cfg)
	if err != nil {
		slog.Error("apikey feature init failed", "err", err)
		os.Exit(1)
	}

	storeFeature, err := store.New(db, cfg)
	if err != nil {
		slog.Error("store feature init failed", "err", err)
		os.Exit(1)
	}
	catalogFeature, err := catalog.New(db, cfg)
	if err != nil {
		slog.Error("catalog feature init failed", "err", err)
		os.Exit(1)
	}
	shippingFeature, err := shipping.New(db, cfg, storeFeature.Service)
	if err != nil {
		slog.Error("shipping feature init failed", "err", err)
		os.Exit(1)
	}
	publicAPIFeature := publicapi.New(storeFeature.Service, cfg)
	publicAPIFeature.Routes.Config = publicAPIFeature.ServeConfig
	publicAPIFeature.Routes.Comunas = publicapi.ServeComunas
	// coupon antes que order: la migración 361 de pedidos referencia coupons.
	couponFeature, err := coupon.New(db, cfg)
	if err != nil {
		slog.Error("coupon feature init failed", "err", err)
		os.Exit(1)
	}
	orderFeature, err := order.New(db, cfg, storeFeature.Service, catalogFeature.Service, couponFeature.Service)
	if err != nil {
		slog.Error("order feature init failed", "err", err)
		os.Exit(1)
	}
	couponFeature.Service.SetUsage(orderFeature.Service)
	orderFeature.Service.SetZones(shippingFeature.Service)
	publicAPIFeature.Routes.CreateQuote = orderFeature.Public.Quote
	publicAPIFeature.Routes.CreateOrder = orderFeature.Public.Create
	publicAPIFeature.Routes.GetOrder = orderFeature.Public.Get
	payRegistry := payment.NewRegistry()
	paymentFeature, err := payment.New(db, cfg, orderFeature.Service, storeFeature.Service, payRegistry)
	if err != nil {
		slog.Error("payment feature init failed", "err", err)
		os.Exit(1)
	}
	paymentFeature.Fake = installDevGateway(payRegistry, cfg)
	flowGW := flow.New(flow.Options{})
	_ = payRegistry.Register(payment.Registration{Gateway: flowGW, Config: paymentFeature.Credentials.StoredConfig(flow.ID)})
	orderMail := ordermail.New(storeFeature.Service, orderFeature.Service, cfg.Auth.AppBaseURL)
	paymentFeature.Service.OnPaid(orderMail.PaidHook)
	paymentFeature.Service.OnPaid(webhookFeature.PaidHook(orderFeature.Service))
	publicAPIFeature.Gateways = payRegistry
	publicAPIFeature.Routes.CreatePayment = paymentFeature.Public.Start
	publicAPIFeature.Routes.PaymentReturn = paymentFeature.Public.Return
	publicAPIFeature.Routes.GatewayHook = paymentFeature.Public.Hook
	orderFeature.Public.SetPaymentStatusSource(paymentFeature.Service)
	orderFeature.Panel = order.NewPanelHandler(orderFeature.Service, paymentFeature.Service)
	orderFeature.Panel.SetConfig(cfg)
	orderFeature.Service.OnFulfilled(orderMail.FulfilledHook)
	orderFeature.Service.OnCancelled(orderMail.CancelledHook)

	homeFeature, err := home.New(db)
	if err != nil {
		slog.Error("home feature init failed", "err", err)
		os.Exit(1)
	}

	if err := inertia.Init(cfg); err != nil {
		slog.Error("inertia init failed", "err", err)
		os.Exit(1)
	}

	// Búsqueda global (Ctrl/Cmd+K): cada feature registra aquí su fuente. Una
	// feature nueva agrega una línea MustRegister (ver AGENTS.md).
	searchFeature := search.New()

	// Enlaces públicos firmados: cada feature registra el resolver de su recurso
	// (docs/enlaces-publicos.md).
	publicLinkFeature, err := publiclink.New(db, cfg)
	if err != nil {
		slog.Error("publiclink feature init failed", "err", err)
		os.Exit(1)
	}

	var limiter ratelimit.Limiter = ratelimit.NewMemory()
	var rateLimitJobs []jobs.Job
	if cfg.RateLimitStore == config.RateLimitStorePostgres {
		limiter = ratelimit.NewPostgres(db)
		rateLimitJobs = ratelimit.CleanupJobs(db)
		slog.Info("rate limit store", "store", config.RateLimitStorePostgres)
	}

	router := server.NewWithLimiter(cfg, db, server.Features{
		Auth:        authFeature,
		Home:        homeFeature,
		Org:         orgFeature,
		Admin:       adminFeature,
		Outbox:      outboxFeature,
		AuditLog:    auditLogFeature,
		APIKeys:     apiKeyFeature,
		APIV1:       apiv1.NewHandler(catalogFeature.Service),
		Store:       storeFeature,
		Catalog:     catalogFeature,
		PublicAPI:   publicAPIFeature,
		Payment:     paymentFeature,
		Order:       orderFeature,
		Coupon:      couponFeature,
		Shipping:    shippingFeature,
		Webhook:     webhookFeature,
		Search:      searchFeature,
		PublicLinks: publicLinkFeature,
		Legal: legal.NewHandler(legal.Entity{
			LegalName: cfg.Legal.LegalName,
			Address:   cfg.Legal.Address,
			Email:     cfg.Legal.Email,
		}),
	}, limiter)
	srv := server.NewHTTPServer(cfg, router)

	var scheduler *jobs.Scheduler
	if cfg.JobsEnabled {
		scheduler = jobs.New(jobs.NewPGLocker(db))
		for _, js := range [][]jobs.Job{
			auth.CleanupJobs(db),
			organization.CleanupJobs(db),
			rateLimitJobs,
			publicLinkFeature.Jobs(),
			outboxFeature.Jobs(),
			orderFeature.Jobs(),
			paymentFeature.Jobs(),
			audit.CleanupJobs(auditLogFeature.Recorder, cfg.AuditRetentionDays), // vacío con AUDIT_RETENTION_DAYS=0
		} {
			if err := scheduler.RegisterAll(js...); err != nil {
				slog.Error("jobs registration failed", "err", err)
				os.Exit(1)
			}
		}
		if err := scheduler.Start(context.Background()); err != nil {
			slog.Error("jobs start failed", "err", err)
			os.Exit(1)
		}
	} else {
		slog.Info("background jobs disabled (JOBS_ENABLED=false)")
	}

	go func() {
		slog.Info("listening", "addr", "http://localhost:"+cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	slog.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown failed", "err", err)
	}
	slog.Info("server stopped")

	// Wait for in-flight jobs within the remaining shutdown budget.
	if scheduler != nil {
		if err := scheduler.Stop(ctx); err != nil {
			slog.Error("jobs stop failed", "err", err)
		}
	}
}

// sentryRelease returns the current release identifier, checking common CI/CD
// platform env vars in order: APP_VERSION (custom), SOURCE_COMMIT (Coolify).
// Returns empty string if none are set.
func sentryRelease() string {
	for _, v := range []string{"APP_VERSION", "SOURCE_COMMIT"} {
		if r := os.Getenv(v); r != "" {
			return r
		}
	}
	return ""
}
