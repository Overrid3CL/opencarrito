package config

import (
	"strings"
	"testing"
)

func TestProduccionSinClaveMaestra(t *testing.T) {
	t.Setenv("OPENCARRITO_SECRETS_KEY", "")
	c := productionConfig()
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), "OPENCARRITO_SECRETS_KEY") {
		t.Fatalf("Validate() = %v", err)
	}
}

func TestProduccionConClaveMaestra(t *testing.T) {
	t.Setenv("OPENCARRITO_SECRETS_KEY", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	c := productionConfig()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func productionConfig() Config {
	return Config{
		AppEnv:     "production",
		AuthDriver: AuthDriverWorkOS,
		Session: SessionConfig{
			Secret:     "prod-session-secret-long-enough-at-least-32bytes",
			CSRFSecret: "prod-csrf-secret-long-enough-at-least-32bytes!",
		},
		WorkOS: WorkOSConfig{
			APIKey:         "sk_test",
			ClientID:       "client_test",
			RedirectURI:    "https://app.example/callback",
			CookiePassword: "prod-cookie-password-at-least-32b",
		},
		RateLimitStore: RateLimitStoreMemory,
		MailDriver:     "noop",
		Database:       DatabaseConfig{MaxOpenConns: 2, MaxIdleConns: 1},
		Storage: StorageConfig{
			Driver:      "r2",
			R2AccountID: "account",
			R2AccessKey: "access",
			R2SecretKey: "secret",
			R2Bucket:    "bucket",
		},
	}
}
