package config

import (
	"fmt"
	"time"
)

// OutboxConfig ajusta el outbox de mensajes salientes (OUTBOX_*). Ver
// docs/outbox.md. Los valores no positivos caen al valor por defecto, salvo
// RetentionDays, donde 0 significa "conservar siempre".
type OutboxConfig struct {
	// BatchSize: mensajes que una pasada del worker reclama de una vez.
	BatchSize int
	// MaxAttempts: intentos de envío antes de pasar el mensaje a "dead".
	MaxAttempts int
	// BaseBackoff: espera tras el primer fallo; se duplica en cada intento.
	BaseBackoff time.Duration
	// PollInterval: cada cuánto corre el job de envío.
	PollInterval time.Duration
	// StaleAfter: tiempo en "sending" tras el cual se considera que el worker
	// murió y el mensaje vuelve a la cola.
	StaleAfter time.Duration
	// RetentionDays: días que se conservan los mensajes enviados (0 = siempre).
	RetentionDays int
}

const (
	DefaultOutboxBatchSize    = 25
	DefaultOutboxMaxAttempts  = 5
	DefaultOutboxBaseBackoff  = 30 * time.Second
	DefaultOutboxPollInterval = 30 * time.Second
	DefaultOutboxStaleAfter   = 10 * time.Minute
	DefaultOutboxRetentionDay = 30
)

func loadOutboxConfig() OutboxConfig {
	pos := func(v, fb int) int {
		if v <= 0 {
			return fb
		}
		return v
	}
	posDur := func(v, fb time.Duration) time.Duration {
		if v <= 0 {
			return fb
		}
		return v
	}
	days := intEnv("OUTBOX_RETENTION_DAYS", DefaultOutboxRetentionDay)
	if days < 0 {
		days = DefaultOutboxRetentionDay
	}
	return OutboxConfig{
		BatchSize:     pos(intEnv("OUTBOX_BATCH_SIZE", DefaultOutboxBatchSize), DefaultOutboxBatchSize),
		MaxAttempts:   pos(intEnv("OUTBOX_MAX_ATTEMPTS", DefaultOutboxMaxAttempts), DefaultOutboxMaxAttempts),
		BaseBackoff:   posDur(durationEnv("OUTBOX_BASE_BACKOFF", DefaultOutboxBaseBackoff), DefaultOutboxBaseBackoff),
		PollInterval:  posDur(durationEnv("OUTBOX_POLL_INTERVAL", DefaultOutboxPollInterval), DefaultOutboxPollInterval),
		StaleAfter:    posDur(durationEnv("OUTBOX_STALE_AFTER", DefaultOutboxStaleAfter), DefaultOutboxStaleAfter),
		RetentionDays: days,
	}
}

// validateOutbox exige coherencia: un mensaje atascado no puede recuperarse
// antes de que un envío normal razonablemente termine.
func (c Config) validateOutbox() error {
	o := c.Outbox
	if o.StaleAfter != 0 && o.StaleAfter < 30*time.Second {
		return fmt.Errorf("OUTBOX_STALE_AFTER must be at least 30s (got %s)", o.StaleAfter)
	}
	return nil
}
