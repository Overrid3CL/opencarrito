package config

import (
	"strings"
	"testing"
)

func TestValidate_AuthDriver_Default(t *testing.T) {
	c := Config{
		AppEnv:     "development",
		AuthDriver: AuthDriverWorkOS,
		Session: SessionConfig{
			Secret:     "dev-session-secret-long-enough-123",
			CSRFSecret: "dev-csrf-secret-long-enough-12345",
		},
		RateLimitStore: RateLimitStoreMemory,
		MailDriver:     "log",
		Database:       DatabaseConfig{MaxOpenConns: 10},
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate() con driver por defecto (workos): %v", err)
	}
}

func TestValidate_AuthDriver_Unknown(t *testing.T) {
	c := Config{
		AppEnv:     "development",
		AuthDriver: "otro",
		Session: SessionConfig{
			Secret:     "dev-session-secret-long-enough-123",
			CSRFSecret: "dev-csrf-secret-long-enough-12345",
		},
		RateLimitStore: RateLimitStoreMemory,
		MailDriver:     "log",
		Database:       DatabaseConfig{MaxOpenConns: 10},
	}
	err := c.Validate()
	if err == nil {
		t.Fatal("Validate() debió fallar con driver desconocido")
	}
	if !strings.Contains(err.Error(), "AUTH_DRIVER") {
		t.Fatalf("el error debería mencionar AUTH_DRIVER, recibido: %v", err)
	}
}

func TestValidate_AuthDriver_DevInProduction(t *testing.T) {
	c := Config{
		AppEnv:     "production",
		AuthDriver: AuthDriverDev,
		Session: SessionConfig{
			Secret:     "prod-session-secret-long-enough-at-least-32bytes",
			CSRFSecret: "prod-csrf-secret-long-enough-at-least-32bytes!",
		},
		RateLimitStore: RateLimitStoreMemory,
		MailDriver:     "noop",
		Database:       DatabaseConfig{MaxOpenConns: 10},
	}
	err := c.Validate()
	if err == nil {
		t.Fatal("Validate() debió fallar con driver dev en producción")
	}
	if !strings.Contains(err.Error(), "AUTH_DRIVER") || !strings.Contains(err.Error(), "production") {
		t.Fatalf("el error debería mencionar AUTH_DRIVER y production, recibido: %v", err)
	}
}

func TestValidate_AuthDriver_DevInDevelopment(t *testing.T) {
	c := Config{
		AppEnv:     "development",
		AuthDriver: AuthDriverDev,
		Session: SessionConfig{
			Secret:     "dev-session-secret-long-enough-123",
			CSRFSecret: "dev-csrf-secret-long-enough-12345",
		},
		RateLimitStore: RateLimitStoreMemory,
		MailDriver:     "log",
		Database:       DatabaseConfig{MaxOpenConns: 10},
	}
	err := c.Validate()
	if err != nil {
		t.Fatalf("Validate() con driver dev en desarrollo debería pasar: %v", err)
	}
}
