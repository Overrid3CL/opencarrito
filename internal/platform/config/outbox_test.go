package config

import (
	"testing"
	"time"
)

func clearOutboxEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"OUTBOX_BATCH_SIZE", "OUTBOX_MAX_ATTEMPTS", "OUTBOX_BASE_BACKOFF",
		"OUTBOX_POLL_INTERVAL", "OUTBOX_STALE_AFTER", "OUTBOX_RETENTION_DAYS",
	} {
		t.Setenv(k, "")
	}
}

func TestLoadOutboxConfig_Defaults(t *testing.T) {
	clearOutboxEnv(t)
	o := loadOutboxConfig()
	want := OutboxConfig{
		BatchSize: 25, MaxAttempts: 5, BaseBackoff: 30 * time.Second,
		PollInterval: 30 * time.Second, StaleAfter: 10 * time.Minute, RetentionDays: 30,
	}
	if o != want {
		t.Fatalf("defaults = %+v, want %+v", o, want)
	}
}

func TestLoadOutboxConfig_Overrides(t *testing.T) {
	clearOutboxEnv(t)
	t.Setenv("OUTBOX_BATCH_SIZE", "7")
	t.Setenv("OUTBOX_MAX_ATTEMPTS", "3")
	t.Setenv("OUTBOX_BASE_BACKOFF", "2s")
	t.Setenv("OUTBOX_POLL_INTERVAL", "5s")
	t.Setenv("OUTBOX_STALE_AFTER", "2m")
	t.Setenv("OUTBOX_RETENTION_DAYS", "0")
	o := loadOutboxConfig()
	if o.BatchSize != 7 || o.MaxAttempts != 3 || o.BaseBackoff != 2*time.Second ||
		o.PollInterval != 5*time.Second || o.StaleAfter != 2*time.Minute || o.RetentionDays != 0 {
		t.Fatalf("overrides = %+v", o)
	}
}

func TestLoadOutboxConfig_InvalidFallsBack(t *testing.T) {
	clearOutboxEnv(t)
	t.Setenv("OUTBOX_BATCH_SIZE", "-4")
	t.Setenv("OUTBOX_MAX_ATTEMPTS", "abc")
	t.Setenv("OUTBOX_RETENTION_DAYS", "-1")
	o := loadOutboxConfig()
	if o.BatchSize != 25 || o.MaxAttempts != 5 || o.RetentionDays != 30 {
		t.Fatalf("invalid values must fall back: %+v", o)
	}
}

func TestValidateOutbox_StaleAfterFloor(t *testing.T) {
	if err := (Config{Outbox: OutboxConfig{StaleAfter: 5 * time.Second}}).validateOutbox(); err == nil {
		t.Fatal("expected error for StaleAfter below 30s")
	}
	if err := (Config{Outbox: OutboxConfig{StaleAfter: time.Minute}}).validateOutbox(); err != nil {
		t.Fatal(err)
	}
	if err := (Config{}).validateOutbox(); err != nil {
		t.Fatalf("zero value must be valid: %v", err)
	}
}
