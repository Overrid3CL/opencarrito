package config

import (
	"strings"
	"testing"
	"time"
)

func TestDatabaseConfig_DSN_FromURL_AddsSSLModeInProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgresql://user:pass@db.example.com:5432/opencarrito")
	t.Setenv("DB_HOST", "ignored")
	t.Setenv("APP_ENV", "production")

	cfg := loadDatabase()
	got := cfg.DSN()
	if !strings.Contains(got, "sslmode=require") {
		t.Fatalf("DSN() = %q, want sslmode=require", got)
	}
}

func TestDatabaseConfig_DSN_FromURL_RespectsExistingSSLMode(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgresql://user:pass@db.example.com:5432/opencarrito?sslmode=disable")
	t.Setenv("APP_ENV", "production")

	cfg := loadDatabase()
	got := cfg.DSN()
	if !strings.Contains(got, "sslmode=disable") {
		t.Fatalf("DSN() = %q, want existing sslmode preserved", got)
	}
}

func TestDatabaseConfig_DSN_FromParts(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_PRIVATE_URL", "")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_DATABASE", "opencarrito")
	t.Setenv("DB_USERNAME", "postgres")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("APP_ENV", "development")

	cfg := loadDatabase()
	want := "host=127.0.0.1 port=5433 user=postgres password=secret dbname=opencarrito sslmode=disable"
	if got := cfg.DSN(); got != want {
		t.Fatalf("DSN() = %q, want %q", got, want)
	}
}

func TestDatabaseConfig_PrefersPrivateURL(t *testing.T) {
	t.Setenv("DATABASE_PRIVATE_URL", "postgresql://private/internal")
	t.Setenv("DATABASE_URL", "postgresql://public/external")
	t.Setenv("APP_ENV", "development")

	cfg := loadDatabase()
	if cfg.URL != "postgresql://private/internal" {
		t.Fatalf("URL = %q, want private URL", cfg.URL)
	}
}

func TestDatabaseConfig_DSN_PasswordCases(t *testing.T) {
	base := DatabaseConfig{Host: "h", Port: "5432", User: "u", Name: "opencarrito", SSLMode: "disable"}
	cases := []struct {
		name, password, want string
	}{
		{"vacia se omite", "", "host=h port=5432 user=u dbname=opencarrito sslmode=disable"},
		{"con espacios", "a b", "host=h port=5432 user=u password='a b' dbname=opencarrito sslmode=disable"},
		{"con comilla", "it's", `host=h port=5432 user=u password='it\'s' dbname=opencarrito sslmode=disable`},
		{"con backslash", `a\b`, `host=h port=5432 user=u password='a\\b' dbname=opencarrito sslmode=disable`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := base
			d.Password = tc.password
			if got := d.DSN(); got != tc.want {
				t.Fatalf("DSN() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDatabaseConfig_PoolDefaults(t *testing.T) {
	for _, k := range []string{"DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONN_MAX_LIFETIME", "DB_CONN_MAX_IDLE_TIME"} {
		t.Setenv(k, "")
	}
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_PRIVATE_URL", "")
	cfg := loadDatabase()
	if cfg.MaxOpenConns != 25 || cfg.MaxIdleConns != 10 ||
		cfg.ConnMaxLifetime != 5*time.Minute || cfg.ConnMaxIdleTime != 2*time.Minute {
		t.Fatalf("defaults = %+v", cfg)
	}
}

func TestDatabaseConfig_PoolFromEnv(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "40")
	t.Setenv("DB_MAX_IDLE_CONNS", "4")
	t.Setenv("DB_CONN_MAX_LIFETIME", "30m")
	t.Setenv("DB_CONN_MAX_IDLE_TIME", "45s")
	t.Setenv("DATABASE_URL", "postgresql://u:p@h/db")
	cfg := loadDatabase() // el pool aplica también con DATABASE_URL
	if cfg.MaxOpenConns != 40 || cfg.MaxIdleConns != 4 ||
		cfg.ConnMaxLifetime != 30*time.Minute || cfg.ConnMaxIdleTime != 45*time.Second {
		t.Fatalf("pool = %+v", cfg)
	}
}
