package database

import (
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestOpen_AppliesPoolSettings(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "7")
	t.Setenv("DB_MAX_IDLE_CONNS", "3")
	t.Setenv("DB_CONN_MAX_LIFETIME", "9m")
	t.Setenv("DB_CONN_MAX_IDLE_TIME", "90s")
	cfg := config.Load()
	if cfg.Database.ConnMaxLifetime != 9*time.Minute || cfg.Database.ConnMaxIdleTime != 90*time.Second {
		t.Fatalf("pool config no leída del entorno: %+v", cfg.Database)
	}

	db, err := Open(cfg.Database)
	if err != nil {
		t.Fatalf("open (is DB running?): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if got := db.Stats().MaxOpenConnections; got != 7 {
		t.Fatalf("MaxOpenConnections = %d, want 7", got)
	}
}
