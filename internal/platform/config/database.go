package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	// URL is a full connection string (postgresql:// or libpq key=value).
	// Set from DATABASE_PRIVATE_URL or DATABASE_URL when present.
	URL string

	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string

	// Pool de conexiones. El techo real es max_connections de Postgres
	// dividido por el número de réplicas, así que tiene que ser configurable.
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

func loadPool() DatabaseConfig {
	return DatabaseConfig{
		MaxOpenConns:    intEnv("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    intEnv("DB_MAX_IDLE_CONNS", 10),
		ConnMaxLifetime: durationEnv("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		ConnMaxIdleTime: durationEnv("DB_CONN_MAX_IDLE_TIME", 2*time.Minute),
	}
}

func loadDatabase() DatabaseConfig {
	appEnv := envOr("APP_ENV", "development")
	sslMode := envOr("DB_SSLMODE", defaultDBSSLMode(appEnv))

	cfg := loadPool()
	cfg.SSLMode = sslMode

	for _, key := range []string{"DATABASE_PRIVATE_URL", "DATABASE_URL"} {
		if u := strings.TrimSpace(os.Getenv(key)); u != "" {
			cfg.URL = u
			return cfg
		}
	}

	cfg.Host = envOr("DB_HOST", "127.0.0.1")
	cfg.Port = envOr("DB_PORT", "5432")
	cfg.Name = envOr("DB_DATABASE", "opencarrito")
	cfg.User = envOr("DB_USERNAME", "postgres")
	cfg.Password = envOr("DB_PASSWORD", "")
	return cfg
}

// validatePool rechaza valores de pool que database/sql interpretaría de forma
// engañosa (0 conexiones abiertas = ilimitadas) o que no tienen sentido.
func (d DatabaseConfig) validatePool() error {
	if d.MaxOpenConns < 1 {
		return fmt.Errorf("DB_MAX_OPEN_CONNS must be >= 1")
	}
	if d.MaxIdleConns < 0 {
		return fmt.Errorf("DB_MAX_IDLE_CONNS must be >= 0")
	}
	if d.ConnMaxLifetime < 0 {
		return fmt.Errorf("DB_CONN_MAX_LIFETIME must be >= 0")
	}
	if d.ConnMaxIdleTime < 0 {
		return fmt.Errorf("DB_CONN_MAX_IDLE_TIME must be >= 0")
	}
	return nil
}

func defaultDBSSLMode(appEnv string) string {
	if appEnv == "production" {
		return "require"
	}
	return "disable"
}

// DSN returns a libpq or URL connection string for pgx stdlib.
//
// An empty password is omitted. pgx's keyword parser trims the value after
// '=' and, when that value is blank, consumes the next keyword as the
// password, so `password= dbname=opencarrito` connects to the default database
// (`postgres`) and never selects opencarrito. Values with spaces, quotes or
// backslashes are quoted per libpq rules.
func (d DatabaseConfig) DSN() string {
	if d.URL != "" {
		return ensureSSLMode(d.URL, d.SSLMode)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "host=%s port=%s user=%s ", dsnValue(d.Host), dsnValue(d.Port), dsnValue(d.User))
	if d.Password != "" {
		fmt.Fprintf(&b, "password=%s ", dsnValue(d.Password))
	}
	fmt.Fprintf(&b, "dbname=%s sslmode=%s", dsnValue(d.Name), dsnValue(d.SSLMode))
	return b.String()
}

// dsnValue quotea un valor de connection string libpq solo si hace falta:
// vacío, con espacios/tabs, comillas simples o backslashes.
func dsnValue(v string) string {
	if v != "" && !strings.ContainsAny(v, " \t\r\n'\\") {
		return v
	}
	v = strings.ReplaceAll(v, "\\", "\\\\")
	v = strings.ReplaceAll(v, `'`, `\'`)
	return "'" + v + "'"
}

func ensureSSLMode(conn string, sslMode string) string {
	if sslMode == "" || strings.Contains(conn, "sslmode=") {
		return conn
	}
	if strings.HasPrefix(conn, "postgres://") || strings.HasPrefix(conn, "postgresql://") {
		u, err := url.Parse(conn)
		if err != nil {
			return conn
		}
		q := u.Query()
		q.Set("sslmode", sslMode)
		u.RawQuery = q.Encode()
		return u.String()
	}
	return conn + " sslmode=" + sslMode
}
