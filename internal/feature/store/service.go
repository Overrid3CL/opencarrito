package store

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

const (
	maxNameLen         = 80
	maxInstructionsLen = 500
	maxEmailLen        = 254

	fieldPublicName   = "public_name"
	fieldEmail        = "notification_email"
	fieldDelivery     = "delivery_enabled"
	fieldCost         = "shipping_flat_cost"
	fieldInstructions = "pickup_instructions"
)

// Service implementa las reglas de la tienda. Los métodos del panel exigen
// store.manage; Get, ResolveKey y HostAllowed los usa la API pública.
type Service struct {
	repo  Repository
	now   func() time.Time
	audit *audit.Recorder
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// SetAudit enciende el registro de auditoría. Un recorder nil no hace nada.
func (s *Service) SetAudit(a *audit.Recorder) { s.audit = a }

// SetClock reemplaza el reloj (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

func (s *Service) requireManage(ctx context.Context, sc scope.Scope) error {
	if sc.OrgID == "" || sc.UserID == "" {
		return ErrForbidden
	}
	m, ok := orgctx.OrgMemberFromContext(ctx)
	if !ok || m.OrgID != sc.OrgID || !permission.Can(ctx, PermManage) {
		return ErrForbidden
	}
	return nil
}

// Ensure crea la tienda y las dos claves si aún no existen. Es idempotente.
func (s *Service) Ensure(ctx context.Context, sc scope.Scope) (Store, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return Store{}, err
	}
	now := s.now().UTC()
	testKey, err := s.newKey(sc.OrgID, false, now)
	if err != nil {
		return Store{}, err
	}
	liveKey, err := s.newKey(sc.OrgID, true, now)
	if err != nil {
		return Store{}, err
	}
	return s.repo.Ensure(ctx, sc.OrgID, now, testKey, liveKey)
}

// LockShippingMode devuelve el modo de despacho y bloquea la fila de la tienda
// hasta el fin de tx. No exige permiso: lo llama shipping.Service, que ya lo comprobó.
func (s *Service) LockShippingMode(ctx context.Context, tx *sql.Tx, orgID string) (string, error) {
	return s.repo.LockShippingMode(ctx, tx, orgID)
}

// SetShippingMode cambia el modo de despacho dentro de tx. Sin permiso propio,
// igual que LockShippingMode.
func (s *Service) SetShippingMode(ctx context.Context, tx *sql.Tx, orgID, mode string) error {
	return s.repo.SetShippingMode(ctx, tx, orgID, mode, s.now())
}

// Get devuelve la tienda de la organización, o ErrNotFound.
func (s *Service) Get(ctx context.Context, orgID string) (Store, error) {
	return s.repo.Get(ctx, orgID)
}

// Update guarda los datos y los métodos de entrega. No escribe nada si hay un campo inválido.
func (s *Service) Update(ctx context.Context, sc scope.Scope, in UpdateInput) (Store, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return Store{}, err
	}
	current, err := s.repo.Get(ctx, sc.OrgID)
	if err != nil {
		return Store{}, err
	}
	next, fields := validateUpdate(current, in)
	if len(fields) > 0 {
		return Store{}, &InputError{Fields: fields}
	}
	next.UpdatedAt = s.now().UTC()
	if err := s.repo.Update(ctx, next); err != nil {
		return Store{}, err
	}
	s.audit.Record(ctx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionStoreUpdated,
		EntityType: audit.EntityStore,
		EntityID:   sc.OrgID,
		Metadata: map[string]any{
			"public_name":        next.PublicName,
			"delivery_enabled":   next.DeliveryEnabled,
			"pickup_enabled":     next.PickupEnabled,
			"shipping_flat_cost": int64(next.ShippingFlatCost),
			"invoice_enabled":    next.InvoiceEnabled,
		},
	})
	return next, nil
}

func validateUpdate(current Store, in UpdateInput) (Store, map[string]string) {
	fields := map[string]string{}
	name := strings.TrimSpace(in.PublicName)
	if name == "" || utf8.RuneCountInString(name) > maxNameLen {
		fields[fieldPublicName] = "Ingresa un nombre público de 1 a 80 caracteres."
	}
	email := strings.TrimSpace(in.NotificationEmail)
	if !validNotificationEmail(email) {
		fields[fieldEmail] = "El correo de avisos no es válido."
	}
	cost, err := amount.Parse(strings.TrimSpace(in.ShippingFlatCost))
	if err != nil {
		fields[fieldCost] = "El costo de envío debe ser un entero en pesos, sin puntos ni signo."
	}
	instructions := strings.TrimSpace(in.PickupInstructions)
	if utf8.RuneCountInString(instructions) > maxInstructionsLen {
		fields[fieldInstructions] = "Las instrucciones de retiro admiten hasta 500 caracteres."
	}
	if !in.DeliveryEnabled && !in.PickupEnabled {
		fields[fieldDelivery] = "Debe quedar habilitado al menos un método de entrega."
	}
	if len(fields) > 0 {
		return Store{}, fields
	}
	current.PublicName = name
	current.NotificationEmail = email
	current.DeliveryEnabled = in.DeliveryEnabled
	current.ShippingFlatCost = cost
	current.PickupEnabled = in.PickupEnabled
	current.PickupInstructions = instructions
	current.InvoiceEnabled = in.InvoiceEnabled
	return current, nil
}

func validNotificationEmail(s string) bool {
	if s == "" {
		return true
	}
	if len(s) > maxEmailLen || strings.ContainsAny(s, " \t") {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	at := strings.LastIndex(s, "@")
	return at > 0 && strings.Contains(s[at+1:], ".")
}

// ListDomains devuelve los dominios de la organización, ordenados por host.
func (s *Service) ListDomains(ctx context.Context, sc scope.Scope) ([]Domain, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return nil, err
	}
	return s.repo.ListDomains(ctx, sc.OrgID)
}

// AddDomain normaliza y guarda un host. No duplica ni pasa de 20.
func (s *Service) AddDomain(ctx context.Context, sc scope.Scope, raw string) (Domain, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return Domain{}, err
	}
	host, err := NormalizeHost(raw)
	if err != nil {
		return Domain{}, err
	}
	d := Domain{
		ID:        uuid.NewString(),
		OrgID:     sc.OrgID,
		Host:      host,
		CreatedAt: s.now().UTC(),
	}
	if err := s.repo.AddDomain(ctx, d); err != nil {
		return Domain{}, err
	}
	s.audit.Record(ctx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionStoreDomainAdded,
		EntityType: audit.EntityStoreDomain,
		EntityID:   d.ID,
		Metadata:   map[string]any{"host": d.Host},
	})
	return d, nil
}

// RemoveDomain quita un dominio de la organización. ErrNotFound si es de otra.
func (s *Service) RemoveDomain(ctx context.Context, sc scope.Scope, id string) error {
	if err := s.requireManage(ctx, sc); err != nil {
		return err
	}
	host, err := s.repo.RemoveDomain(ctx, sc.OrgID, id)
	if err != nil {
		return err
	}
	s.audit.Record(ctx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionStoreDomainRemoved,
		EntityType: audit.EntityStoreDomain,
		EntityID:   id,
		Metadata:   map[string]any{"host": host},
	})
	return nil
}

// ActiveKeys devuelve la clave de prueba y la real que están vigentes.
func (s *Service) ActiveKeys(ctx context.Context, orgID string) (test, live string, err error) {
	return s.repo.ActiveKeys(ctx, orgID)
}

// RotateKey revoca la clave activa del modo y emite otra. La real no cambia
// cuando se rota la de prueba, y al revés. El texto de la clave no se audita.
func (s *Service) RotateKey(ctx context.Context, sc scope.Scope, livemode bool) (string, error) {
	if err := s.requireManage(ctx, sc); err != nil {
		return "", err
	}
	now := s.now().UTC()
	next, err := s.newKey(sc.OrgID, livemode, now)
	if err != nil {
		return "", err
	}
	if err := s.repo.RotateKey(ctx, next); err != nil {
		return "", err
	}
	s.audit.Record(ctx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionStoreKeyRotated,
		EntityType: audit.EntityStoreKey,
		EntityID:   next.ID,
		Metadata:   map[string]any{"livemode": livemode},
	})
	return next.Key, nil
}

// ResolveKey mapea una clave activa a su tienda y modo.
// Una clave desconocida, mal formada o revocada devuelve ErrInvalidKey.
func (s *Service) ResolveKey(ctx context.Context, key string) (KeyInfo, error) {
	if !ValidKey(key) {
		return KeyInfo{}, ErrInvalidKey
	}
	info, err := s.repo.FindActiveKey(ctx, key)
	if errors.Is(err, ErrNotFound) {
		return KeyInfo{}, ErrInvalidKey
	}
	return info, err
}

// HostAllowed informa si host (ya normalizado) puede usar la tienda.
// Con livemode == false, "localhost" y "127.0.0.1" siempre están permitidos.
func (s *Service) HostAllowed(ctx context.Context, orgID, host string, livemode bool) (bool, error) {
	if !livemode && (host == "localhost" || host == "127.0.0.1") {
		return true, nil
	}
	return s.repo.HasDomain(ctx, orgID, host)
}

func (s *Service) newKey(orgID string, livemode bool, now time.Time) (PublishableKey, error) {
	raw, err := GenerateKey(livemode)
	if err != nil {
		return PublishableKey{}, err
	}
	return PublishableKey{
		ID:        uuid.NewString(),
		OrgID:     orgID,
		Livemode:  livemode,
		Key:       raw,
		CreatedAt: now,
	}, nil
}
