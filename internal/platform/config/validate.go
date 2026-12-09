package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
)

// Validate checks configuration before serving traffic.
func (c Config) Validate() error {
	if c.Auth.AppBaseURL != "" {
		u := strings.TrimSpace(c.Auth.AppBaseURL)
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			return fmt.Errorf("APP_BASE_URL must start with http:// or https://")
		}
	}
	if c.AuthDriver != AuthDriverWorkOS && c.AuthDriver != AuthDriverDev {
		return fmt.Errorf("AUTH_DRIVER must be %q or %q", AuthDriverWorkOS, AuthDriverDev)
	}
	if c.IsProduction() && c.AuthDriver == AuthDriverDev {
		return fmt.Errorf("AUTH_DRIVER=%q is not allowed in production", AuthDriverDev)
	}
	if c.IsProduction() {
		if len(c.Session.Secret) < 32 {
			return fmt.Errorf("SESSION_SECRET must be at least 32 bytes in production")
		}
		if len(c.Session.CSRFSecret) < 32 {
			return fmt.Errorf("CSRF_SECRET must be at least 32 bytes in production")
		}
		if c.Session.Secret == "dev-session-change-me" {
			return fmt.Errorf("SESSION_SECRET must not use the development default in production")
		}
		if c.Session.CSRFSecret == "dev-csrf-change-me" {
			return fmt.Errorf("CSRF_SECRET must not use the development default in production")
		}
	}
	if c.IsProduction() && c.MetricsEnabled && strings.TrimSpace(c.MetricsToken) == "" {
		return fmt.Errorf("METRICS_TOKEN is required when METRICS_ENABLED=true in production")
	}
	if s := c.RateLimitStore; s != "" && s != RateLimitStoreMemory && s != RateLimitStorePostgres {
		return fmt.Errorf("RATE_LIMIT_STORE must be %q or %q", RateLimitStoreMemory, RateLimitStorePostgres)
	}
	if c.IsProduction() && c.AuthDriver == AuthDriverWorkOS {
		if c.WorkOS.APIKey == "" {
			return fmt.Errorf("WORKOS_API_KEY is required in production")
		}
		if c.WorkOS.ClientID == "" {
			return fmt.Errorf("WORKOS_CLIENT_ID is required in production")
		}
		if c.WorkOS.RedirectURI == "" {
			return fmt.Errorf("WORKOS_REDIRECT_URI is required in production")
		}
		if len(c.WorkOS.CookiePassword) < 32 {
			return fmt.Errorf("WORKOS_COOKIE_PASSWORD must be at least 32 bytes in production")
		}
	}
	if err := c.validateMail(); err != nil {
		return err
	}
	if err := c.Database.validatePool(); err != nil {
		return err
	}
	if err := c.Storage.validate(c.AppEnv); err != nil {
		return err
	}
	if err := c.validateAssistant(); err != nil {
		return err
	}
	if err := c.validateOutbox(); err != nil {
		return err
	}
	if err := c.validateSecretsKey(); err != nil {
		return err
	}
	return nil
}

// validateMail exige un driver de correo EXPLÍCITO en producción.
//
// Sin esto, el default "log" (o un typo) dejaba la app arrancando sana
// mientras verificación de email, reset de contraseña, magic link e
// invitaciones no llegaban a nadie (mail.New cae a noop en producción), sin un
// solo error visible. Un despliegue que no manda correo tiene que negarse a
// arrancar. "noop" sigue siendo válido, pero hay que escribirlo.
func (c Config) validateMail() error {
	if !c.IsProduction() {
		return nil
	}
	driver := strings.TrimSpace(c.MailDriver)
	switch driver {
	case "resend":
		if c.ResendAPIKey == "" {
			return fmt.Errorf("RESEND_API_KEY is required when MAIL_DRIVER=resend in production")
		}
		if strings.TrimSpace(c.MailFrom) == "" {
			return fmt.Errorf("MAIL_FROM is required when MAIL_DRIVER=resend in production")
		}
		return nil
	case "noop":
		return nil
	default:
		return fmt.Errorf(
			"MAIL_DRIVER=%q no envía correo en producción: usa \"resend\" (con RESEND_API_KEY y MAIL_FROM) "+
				"o declara \"noop\" explícitamente si este despliegue no debe mandar correo",
			driver,
		)
	}
}

func (c Config) validateSecretsKey() error {
	v := os.Getenv("OPENCARRITO_SECRETS_KEY")
	if v == "" {
		if c.IsProduction() {
			return fmt.Errorf("OPENCARRITO_SECRETS_KEY is required in production")
		}
		return nil
	}

	_, err := secretbox.KeyFromBase64(v)
	if err != nil {
		return fmt.Errorf("OPENCARRITO_SECRETS_KEY must be 32 bytes in base64 encoding")
	}

	return nil
}
