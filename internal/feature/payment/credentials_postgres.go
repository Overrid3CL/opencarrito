package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
)

// CredentialStore guarda las credenciales de cada pasarela, cifradas por
// organización y por modo. Nunca registra el mapa de credenciales.
type CredentialStore struct {
	db       *sql.DB
	box      *secretbox.Box
	reg      *Registry
	audit    *audit.Recorder
	keyReady bool
}

// NewCredentialStore cifra con box. Una caja sin clave deja el almacén listo
// para desarrollo: guardar falla con ErrSecretsKeyMissing y no escribe nada.
func NewCredentialStore(db *sql.DB, box *secretbox.Box) *CredentialStore {
	ready := false
	if box != nil {
		if _, err := box.Seal([]byte{0}, "probe"); err == nil {
			ready = true
		}
	}
	return &CredentialStore{db: db, box: box, keyReady: ready}
}

// SetRegistry asocia el registro de pasarelas. Save y SetEnabled leen los
// campos en el momento de la llamada, así que el registro puede llenarse después.
func (s *CredentialStore) SetRegistry(reg *Registry) {
	if s != nil {
		s.reg = reg
	}
}

// SetAudit registra los cambios. Un recorder nil no hace nada.
func (s *CredentialStore) SetAudit(rec *audit.Recorder) {
	if s != nil {
		s.audit = rec
	}
}

// SecretsKeyConfigured indica si la caja puede cifrar.
func (s *CredentialStore) SecretsKeyConfigured() bool {
	return s != nil && s.keyReady
}

// Load returns the decrypted credentials. ok is false when none are stored.
func (s *CredentialStore) Load(ctx context.Context, orgID, gateway string, livemode bool) (creds map[string]string, enabled, ok bool, err error) {
	var enc []byte
	err = s.db.QueryRowContext(ctx, `
		SELECT credentials_enc, enabled
		FROM gateway_configs
		WHERE org_id = $1 AND gateway = $2 AND livemode = $3`,
		orgID, gateway, livemode,
	).Scan(&enc, &enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, false, nil
	}
	if err != nil {
		return nil, false, false, err
	}
	if len(enc) == 0 {
		return nil, enabled, false, nil
	}
	if s.box == nil {
		return nil, false, false, ErrSecretsKeyMissing
	}
	plain, err := s.box.Open(enc, credentialContext(orgID, gateway, livemode))
	if err != nil {
		if errors.Is(err, secretbox.ErrNoKey) {
			return nil, false, false, ErrSecretsKeyMissing
		}
		return nil, false, false, err
	}
	creds = map[string]string{}
	if err := json.Unmarshal(plain, &creds); err != nil {
		return nil, false, false, err
	}
	return creds, enabled, true, nil
}

// Save encrypts and stores credentials. It does not change `enabled`.
func (s *CredentialStore) Save(ctx context.Context, sc scope.Scope, gateway string, livemode bool, creds map[string]string, hint string) error {
	if sc.OrgID == "" {
		return errors.New("payment: missing organization")
	}
	fields, err := s.fields(gateway)
	if err != nil {
		return err
	}
	if err := validateCredentials(fields, creds); err != nil {
		return err
	}
	stored := storedCredentials(fields, creds)
	raw, err := json.Marshal(stored)
	if err != nil {
		return err
	}
	if s.box == nil {
		return ErrSecretsKeyMissing
	}
	sealed, err := s.box.Seal(raw, credentialContext(sc.OrgID, gateway, livemode))
	if err != nil {
		if errors.Is(err, secretbox.ErrNoKey) {
			return ErrSecretsKeyMissing
		}
		return err
	}
	safeHint := hintFromFields(fields, stored, hint)
	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO gateway_configs (
			org_id, gateway, livemode, enabled, credentials_enc, hint, created_at, updated_at
		) VALUES ($1, $2, $3, FALSE, $4, $5, $6, $6)
		ON CONFLICT (org_id, gateway, livemode) DO UPDATE
		SET credentials_enc = EXCLUDED.credentials_enc,
		    hint = EXCLUDED.hint,
		    updated_at = EXCLUDED.updated_at`,
		sc.OrgID, gateway, livemode, sealed, safeHint, now,
	)
	if err != nil {
		return err
	}
	s.audit.Record(ctx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionPaymentCredentialsUpdated,
		EntityType: audit.EntityGateway,
		EntityID:   gateway,
		Metadata:   map[string]any{"gateway": gateway, "mode": modeName(livemode)},
	})
	return nil
}

// SetEnabled fails with ErrCredentialsMissing when enabling without credentials.
func (s *CredentialStore) SetEnabled(ctx context.Context, sc scope.Scope, gateway string, livemode, enabled bool) error {
	if sc.OrgID == "" {
		return errors.New("payment: missing organization")
	}
	if _, err := s.fields(gateway); err != nil {
		return err
	}
	if enabled {
		creds, _, ok, err := s.Load(ctx, sc.OrgID, gateway, livemode)
		if err != nil {
			return err
		}
		fields, _ := s.fields(gateway)
		if !ok || !credentialsComplete(fields, creds) {
			return ErrCredentialsMissing
		}
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE gateway_configs
		SET enabled = $4, updated_at = $5
		WHERE org_id = $1 AND gateway = $2 AND livemode = $3`,
		sc.OrgID, gateway, livemode, enabled, time.Now().UTC(),
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		if enabled {
			return ErrCredentialsMissing
		}
		return nil
	}
	action := audit.ActionPaymentGatewayDisabled
	if enabled {
		action = audit.ActionPaymentGatewayEnabled
	}
	s.audit.Record(ctx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     action,
		EntityType: audit.EntityGateway,
		EntityID:   gateway,
		Metadata:   map[string]any{"gateway": gateway, "mode": modeName(livemode)},
	})
	return nil
}

// Statuses lista cada modo de las pasarelas configurables, sin credenciales.
func (s *CredentialStore) Statuses(ctx context.Context, orgID string, reg *Registry) ([]Status, error) {
	if reg == nil {
		return []Status{}, nil
	}
	out := make([]Status, 0)
	for _, item := range reg.order {
		if _, ok := item.Gateway.(Configurable); !ok {
			continue
		}
		for _, live := range []bool{false, true} {
			st, err := s.status(ctx, orgID, item.Gateway.ID(), item.Gateway.Label(), live)
			if err != nil {
				return nil, err
			}
			out = append(out, st)
		}
	}
	return out, nil
}

func (s *CredentialStore) status(ctx context.Context, orgID, gateway, label string, livemode bool) (Status, error) {
	st := Status{Gateway: gateway, Label: label, Livemode: livemode}
	var hint string
	var configured, enabled bool
	err := s.db.QueryRowContext(ctx, `
		SELECT hint, credentials_enc IS NOT NULL, enabled
		FROM gateway_configs
		WHERE org_id = $1 AND gateway = $2 AND livemode = $3`,
		orgID, gateway, livemode,
	).Scan(&hint, &configured, &enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return st, nil
	}
	if err != nil {
		return Status{}, err
	}
	st.Configured = configured
	st.Enabled = enabled
	st.Hint = hint
	return st, nil
}

// StoredConfig adapts the store to payment.ConfigSource for one gateway.
func (s *CredentialStore) StoredConfig(gateway string) ConfigSource {
	return storedConfig{store: s, gateway: gateway}
}

type storedConfig struct {
	store   *CredentialStore
	gateway string
}

func (c storedConfig) GatewayConfig(ctx context.Context, orgID string, livemode bool) (GatewayConfig, bool, error) {
	creds, enabled, ok, err := c.store.Load(ctx, orgID, c.gateway, livemode)
	if err != nil {
		return GatewayConfig{}, false, err
	}
	cfg := GatewayConfig{OrgID: orgID, Livemode: livemode}
	if !ok {
		return cfg, false, nil
	}
	cfg.Credentials = creds
	return cfg, enabled, nil
}

func (s *CredentialStore) fields(gateway string) ([]CredentialField, error) {
	if s == nil || s.reg == nil {
		return nil, ErrGatewayUnknown
	}
	reg, ok := s.reg.Get(gateway)
	if !ok {
		return nil, ErrGatewayUnknown
	}
	cfg, ok := reg.Gateway.(Configurable)
	if !ok {
		return nil, ErrGatewayUnknown
	}
	return cfg.CredentialFields(), nil
}
