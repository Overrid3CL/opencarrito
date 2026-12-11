package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
	"github.com/joho/godotenv"
)

// AuthConfig groups credential and registration settings.
type AuthConfig struct {
	SeedUserEmail string
	SeedUserRole  string
	AppBaseURL    string
}

// SessionConfig groups session and CSRF secrets.
type SessionConfig struct {
	Secret     string
	CSRFSecret string
	TTL        time.Duration
	UpdateAge  float64
	FreshAge   time.Duration
}

// WorkOSConfig groups WorkOS AuthKit settings for user authentication.
type WorkOSConfig struct {
	APIKey         string
	ClientID       string
	RedirectURI    string
	CookiePassword string
	WebhookSecret  string
}

const (
	// RATE_LIMIT_STORE values.
	RateLimitStoreMemory   = "memory"
	RateLimitStorePostgres = "postgres"

	// AuthDriver selects how panel users sign in.
	AuthDriverWorkOS = "workos"
	AuthDriverDev    = "dev"
)

type Config struct {
	Port            string
	Database        DatabaseConfig
	AppEnv          string
	LogLevel        string
	MetricsEnabled  bool
	MetricsToken    string
	RateLimitPerMin int
	// APIRateLimitPerMin is the per-API-key request budget per minute of /api/v1.
	APIRateLimitPerMin int
	// PublicAPIRateLimitPerMin es el tope por IP y minuto de /api/public/v1.
	PublicAPIRateLimitPerMin int
	// PublicOrderRateLimitPerMin es el tope adicional por IP y minuto de POST /api/public/v1/orders.
	PublicOrderRateLimitPerMin int
	// PublicQuoteRateLimitPerMin es el tope adicional por IP y minuto de POST /api/public/v1/quotes.
	PublicQuoteRateLimitPerMin int
	// RateLimitStore: "memory" (default) or "postgres" (shared across replicas).
	RateLimitStore   string
	MailDriver       string
	MailFrom         string
	ResendAPIKey     string
	ShutdownTimeout  time.Duration
	HTTPReadTimeout  time.Duration
	HTTPWriteTimeout time.Duration
	Multitenant      bool
	JobsEnabled      bool
	// AuditRetentionDays: días que se conserva el registro de auditoría
	// (audit_log). 0 = conservar siempre (valor por defecto).
	AuditRetentionDays int
	SentryDSN          string
	// AuthDriver selects how panel users sign in: "workos" or "dev".
	AuthDriver string

	Auth    AuthConfig
	Session SessionConfig
	WorkOS  WorkOSConfig
	Storage StorageConfig
	// Outbox ajusta el outbox de mensajes salientes (OUTBOX_*). Ver docs/outbox.md.
	Outbox OutboxConfig
	// Legal identifica al responsable en /terms y /privacy (LEGAL_*).
	Legal LegalConfig
	// PublicLinks ajusta los enlaces públicos firmados (PUBLIC_LINK_*).
	PublicLinks PublicLinkConfig
	// SecretsKey es la clave maestra para cifrar secretos con secretbox.
	// Leída de OPENCARRITO_SECRETS_KEY (base64, 32 bytes). Nil si no está configurada.
	SecretsKey []byte
	// WebhookAllowPrivateHosts permite destinos HTTP y IPs privadas en los
	// webhooks salientes (WEBHOOK_ALLOW_PRIVATE_HOSTS). Falso por defecto.
	WebhookAllowPrivateHosts bool
}

func Load() Config {
	_ = godotenv.Load(".env")

	port := envOr("PORT", "8080")
	appEnv := envOr("APP_ENV", "development")
	logLevel := envOr("LOG_LEVEL", defaultLogLevel(appEnv))
	csrfSecret := os.Getenv("CSRF_SECRET")
	if csrfSecret == "" {
		csrfSecret = envOr("SESSION_SECRET", "dev-csrf-change-me")
	}
	sessionSecret := envOr("SESSION_SECRET", "dev-session-change-me")

	cfg := Config{
		Port:                       port,
		Database:                   loadDatabase(),
		AppEnv:                     appEnv,
		LogLevel:                   logLevel,
		MetricsEnabled:             os.Getenv("METRICS_ENABLED") == "true",
		MetricsToken:               os.Getenv("METRICS_TOKEN"),
		SentryDSN:                  os.Getenv("SENTRY_DSN"),
		Multitenant:                envOr("MULTITENANT", "true") != "false",
		JobsEnabled:                envOr("JOBS_ENABLED", "true") != "false",
		AuditRetentionDays:         intEnv("AUDIT_RETENTION_DAYS", 0),
		RateLimitPerMin:            intEnv("RATE_LIMIT_PER_MIN", 60),
		APIRateLimitPerMin:         intEnv("API_RATE_LIMIT_PER_MIN", 120),
		PublicAPIRateLimitPerMin:   intEnv("PUBLIC_API_RATE_LIMIT_PER_MIN", 120),
		PublicOrderRateLimitPerMin: intEnv("PUBLIC_ORDER_RATE_LIMIT_PER_MIN", 20),
		PublicQuoteRateLimitPerMin: intEnv("PUBLIC_QUOTE_RATE_LIMIT_PER_MIN", 60),
		RateLimitStore:             strings.ToLower(strings.TrimSpace(envOr("RATE_LIMIT_STORE", RateLimitStoreMemory))),
		MailDriver:                 envOr("MAIL_DRIVER", "log"),
		MailFrom:                   os.Getenv("MAIL_FROM"),
		ResendAPIKey:               os.Getenv("RESEND_API_KEY"),
		ShutdownTimeout:            durationEnv("SHUTDOWN_TIMEOUT", 10*time.Second),
		HTTPReadTimeout:            durationEnv("HTTP_READ_TIMEOUT", 15*time.Second),
		HTTPWriteTimeout:           durationEnv("HTTP_WRITE_TIMEOUT", 15*time.Second),
		AuthDriver:                 envOr("AUTH_DRIVER", AuthDriverWorkOS),
		Session: SessionConfig{
			Secret:     sessionSecret,
			CSRFSecret: csrfSecret,
			TTL:        durationEnv("SESSION_TTL", 7*24*time.Hour),
			UpdateAge:  floatEnv("SESSION_UPDATE_AGE", 0.5),
			FreshAge:   durationEnv("SESSION_FRESH_AGE", 15*time.Minute),
		},
		Auth: AuthConfig{
			SeedUserEmail: envOr("SEED_USER_EMAIL", "demo@opencarrito.local"),
			SeedUserRole:  envOr("SEED_USER_ROLE", "user"),
			AppBaseURL:    appBaseURL(port),
		},
		WorkOS: WorkOSConfig{
			APIKey:         os.Getenv("WORKOS_API_KEY"),
			ClientID:       os.Getenv("WORKOS_CLIENT_ID"),
			RedirectURI:    os.Getenv("WORKOS_REDIRECT_URI"),
			CookiePassword: os.Getenv("WORKOS_COOKIE_PASSWORD"),
			WebhookSecret:  os.Getenv("WORKOS_WEBHOOK_SECRET"),
		},
		Storage:     loadStorageConfig(appEnv),
		Outbox:      loadOutboxConfig(),
		Legal:       loadLegalConfig(),
		PublicLinks: loadPublicLinkConfig(),
		SecretsKey:  loadSecretsKey(),
		WebhookAllowPrivateHosts: os.Getenv("WEBHOOK_ALLOW_PRIVATE_HOSTS") == "true",
	}
	return cfg
}

func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}

// CookiesSecure indica si las cookies deben llevar el flag Secure. No basta con
// mirar APP_ENV: un despliegue servido por HTTPS con APP_ENV en otro valor
// (staging, qa) mandaría la cookie de sesión en claro. Lo que importa es el
// esquema real por el que se sirve la app, así que también se mira APP_BASE_URL.
func (c Config) CookiesSecure() bool {
	if c.IsProduction() {
		return true
	}
	return strings.HasPrefix(strings.TrimSpace(c.Auth.AppBaseURL), "https://")
}

func defaultLogLevel(appEnv string) string {
	if appEnv == "production" {
		return "info"
	}
	return "debug"
}

func appBaseURL(port string) string {
	if v := os.Getenv("APP_BASE_URL"); v != "" {
		return v
	}
	// Coolify inyecta COOLIFY_URL (URL completa) y COOLIFY_FQDN (dominio).
	if v := strings.TrimSpace(os.Getenv("COOLIFY_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	if domain := strings.TrimSpace(os.Getenv("COOLIFY_FQDN")); domain != "" {
		return "https://" + domain
	}
	return "http://localhost:" + port
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func intEnv(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func floatEnv(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return n
}

func loadSecretsKey() []byte {
	v := os.Getenv("OPENCARRITO_SECRETS_KEY")
	if v == "" {
		return nil
	}

	// La decodificación y validación ocurre aquí, pero un error no impide
	// el arranque: Validate() lo atrapará y fallará el boot si es inválido.
	// Esto permite que Load() siempre devuelva un Config.
	key, _ := secretbox.KeyFromBase64(v)
	return key
}
