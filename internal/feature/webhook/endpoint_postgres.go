package webhook

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
)

// NewStore cifra secretos con box. Sin clave, guardar falla con ErrSecretsKeyMissing.
func NewStore(db *sql.DB, box *secretbox.Box) *Store {
	ready := false
	if box != nil {
		if _, err := box.Seal([]byte{0}, "probe"); err == nil {
			ready = true
		}
	}
	return &Store{db: db, box: box, keyReady: ready}
}

// Get returns the endpoint. ok is false when none exists.
func (s *Store) Get(ctx context.Context, orgID string, livemode bool) (Endpoint, bool, error) {
	return s.GetQ(ctx, s.db, orgID, livemode)
}

// GetQ lee con la conexión o transacción dada (el gancho de pago usa *sql.Tx).
func (s *Store) GetQ(ctx context.Context, q Querier, orgID string, livemode bool) (Endpoint, bool, error) {
	var ep Endpoint
	var enc []byte
	err := q.QueryRowContext(ctx, `
		SELECT org_id, livemode, url, enabled, secret_enc, created_at, updated_at
		FROM webhook_endpoints
		WHERE org_id = $1 AND livemode = $2`, orgID, livemode,
	).Scan(&ep.OrgID, &ep.Livemode, &ep.URL, &ep.Enabled, &enc, &ep.CreatedAt, &ep.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Endpoint{}, false, nil
	}
	if err != nil {
		return Endpoint{}, false, err
	}
	if s.box == nil {
		return Endpoint{}, false, ErrSecretsKeyMissing
	}
	plain, err := s.box.Open(enc, secretContext(orgID, livemode))
	if err != nil {
		if errors.Is(err, secretbox.ErrNoKey) {
			return Endpoint{}, false, ErrSecretsKeyMissing
		}
		return Endpoint{}, false, err
	}
	ep.Secret = plain
	return ep, true, nil
}

// Save upserts url and enabled. On first insert it generates a secret and
// returns it in plaintext once (displayed). Subsequent saves return "".
func (s *Store) Save(ctx context.Context, orgID string, livemode bool, rawURL string, enabled bool) (plainSecret string, created bool, err error) {
	if !s.keyReady || s.box == nil {
		return "", false, ErrSecretsKeyMissing
	}
	_, ok, err := s.Get(ctx, orgID, livemode)
	if err != nil {
		return "", false, err
	}
	now := time.Now().UTC()
	if ok {
		_, err = s.db.ExecContext(ctx, `
			UPDATE webhook_endpoints
			SET url = $3, enabled = $4, updated_at = $5
			WHERE org_id = $1 AND livemode = $2`,
			orgID, livemode, rawURL, enabled, now,
		)
		return "", false, err
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", false, err
	}
	enc, err := s.box.Seal(secret, secretContext(orgID, livemode))
	if err != nil {
		if errors.Is(err, secretbox.ErrNoKey) {
			return "", false, ErrSecretsKeyMissing
		}
		return "", false, err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO webhook_endpoints (
			org_id, livemode, url, enabled, secret_enc, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $6)`,
		orgID, livemode, rawURL, enabled, enc, now,
	)
	if err != nil {
		return "", false, err
	}
	return FormatSecret(secret), true, nil
}

// SetEnabled cambia el flag enabled. ErrNotFound si no hay destino.
func (s *Store) SetEnabled(ctx context.Context, orgID string, livemode, enabled bool) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE webhook_endpoints
		SET enabled = $3, updated_at = $4
		WHERE org_id = $1 AND livemode = $2`,
		orgID, livemode, enabled, time.Now().UTC(),
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// RotateSecret genera un secreto nuevo e invalida el anterior. Devuelve el
// valor mostrado una sola vez.
func (s *Store) RotateSecret(ctx context.Context, orgID string, livemode bool) (string, error) {
	if !s.keyReady || s.box == nil {
		return "", ErrSecretsKeyMissing
	}
	_, ok, err := s.Get(ctx, orgID, livemode)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrNotFound
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	enc, err := s.box.Seal(secret, secretContext(orgID, livemode))
	if err != nil {
		if errors.Is(err, secretbox.ErrNoKey) {
			return "", ErrSecretsKeyMissing
		}
		return "", err
	}
	_, err = s.db.ExecContext(ctx, `
		UPDATE webhook_endpoints
		SET secret_enc = $3, updated_at = $4
		WHERE org_id = $1 AND livemode = $2`,
		orgID, livemode, enc, time.Now().UTC(),
	)
	if err != nil {
		return "", err
	}
	return FormatSecret(secret), nil
}
