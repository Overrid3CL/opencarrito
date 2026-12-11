package webhook

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("webhook: endpoint not found")
	ErrSecretsKeyMissing = errors.New("webhook: secrets key missing")
)

// Endpoint es el destino de webhooks de una tienda en un modo.
type Endpoint struct {
	OrgID     string
	Livemode  bool
	URL       string
	Enabled   bool
	Secret    []byte // plaintext al cargar; nunca se serializa
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ModeName es "test" o "live".
func ModeName(livemode bool) string {
	if livemode {
		return "live"
	}
	return "test"
}

func secretContext(orgID string, livemode bool) string {
	return "webhook:" + orgID + ":" + ModeName(livemode)
}

// Store persiste destinos cifrados por organización y modo.
type Store struct {
	db       *sql.DB
	box      sealer
	keyReady bool
}

type sealer interface {
	Seal(plaintext []byte, context string) ([]byte, error)
	Open(sealed []byte, context string) ([]byte, error)
}

// Querier lo cumplen *sql.DB y *sql.Tx.
type Querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// SecretsKeyConfigured indica si la caja puede cifrar.
func (s *Store) SecretsKeyConfigured() bool {
	return s != nil && s.keyReady
}
