package coupon

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

// listLimit acota la lista del panel: los cupones no se borran y la lista solo crece.
const listLimit = 200

// usageReader cuenta los usos de cupones. Lo implementa order.Service, dueño de
// la tabla de pedidos.
type usageReader interface {
	CouponUsage(ctx context.Context, orgID string, ids []string, now time.Time) (map[string]Usage, error)
}

// Service administra cupones.
type Service struct {
	repo  Repository
	audit *audit.Recorder
	usage usageReader
	now   func() time.Time
}

func NewService(repo Repository) *Service { return &Service{repo: repo, now: time.Now} }

// SetAudit registra los cambios del panel. Un recorder nil no hace nada.
func (s *Service) SetAudit(rec *audit.Recorder) { s.audit = rec }

// SetUsage conecta el conteo de usos de los pedidos.
func (s *Service) SetUsage(u usageReader) { s.usage = u }

// SetClock reemplaza el reloj (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Item es una fila de la lista del panel.
type Item struct {
	Coupon Coupon
	Usage  Usage
	Status string
}

// Validate normaliza y valida. create exige y normaliza el código.
func Validate(in Input, create bool) (Input, error) {
	fields := map[string]string{}
	if create {
		code, ok := NormalizeCode(in.Code)
		if !ok {
			fields["code"] = "El código debe tener entre 3 y 40 caracteres: letras, números, guion o guion bajo."
		}
		in.Code = code
	}
	switch in.Kind {
	case KindPercent:
		if in.Value < 1 || in.Value > 100 {
			fields["value"] = "El porcentaje debe ser un entero entre 1 y 100."
		}
	case KindFixed:
		if in.Value < 1 || in.Value > MaxValue {
			fields["value"] = "El monto debe ser un entero entre 1 y 999.999.999.999."
		}
	default:
		fields["kind"] = "Elige si el descuento es un porcentaje o un monto fijo."
	}
	if in.MinSubtotal < 0 || in.MinSubtotal > MaxValue {
		fields["min_subtotal"] = "La compra mínima debe ser un entero entre 0 y 999.999.999.999."
	}
	if in.MaxUses != nil && (*in.MaxUses < 1 || *in.MaxUses > MaxUsesLimit) {
		fields["max_uses"] = "El tope de usos debe ser un entero mayor o igual a 1."
	}
	if in.StartsAt != nil && in.EndsAt != nil && !in.StartsAt.Before(*in.EndsAt) {
		fields["ends_at"] = "La fecha de término debe ser posterior a la de inicio."
	}
	if len(fields) > 0 {
		return in, &ValidationError{Fields: fields}
	}
	return in, nil
}

// Create guarda un cupón nuevo y lo audita en la misma transacción.
func (s *Service) Create(ctx context.Context, sc scope.Scope, in Input) (Coupon, error) {
	in, err := Validate(in, true)
	if err != nil {
		return Coupon{}, err
	}
	now := s.now().UTC()
	c := Coupon{
		ID: uuid.NewString(), OrgID: sc.OrgID, Code: in.Code, Kind: in.Kind, Value: in.Value,
		MinSubtotal: in.MinSubtotal, MaxUses: in.MaxUses, StartsAt: in.StartsAt, EndsAt: in.EndsAt,
		Enabled: true, CreatedAt: now, UpdatedAt: now,
	}
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Coupon{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.repo.insert(ctx, tx, c); err != nil {
		if errors.Is(err, ErrDuplicateCode) {
			return Coupon{}, &ValidationError{Fields: map[string]string{"code": "Ya existe un cupón con ese código"}}
		}
		return Coupon{}, err
	}
	if err := s.record(ctx, tx, sc, audit.ActionCouponCreated, c); err != nil {
		return Coupon{}, err
	}
	if err := tx.Commit(); err != nil {
		return Coupon{}, err
	}
	return c, nil
}

// Update cambia todo menos el código. No altera los pedidos ya creados.
func (s *Service) Update(ctx context.Context, sc scope.Scope, id string, in Input) (Coupon, error) {
	in, err := Validate(in, false)
	if err != nil {
		return Coupon{}, err
	}
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Coupon{}, err
	}
	defer func() { _ = tx.Rollback() }()
	c, err := s.repo.getByIDForUpdate(ctx, tx, sc.OrgID, id)
	if err != nil {
		return Coupon{}, err
	}
	c.Kind, c.Value, c.MinSubtotal, c.MaxUses = in.Kind, in.Value, in.MinSubtotal, in.MaxUses
	c.StartsAt, c.EndsAt = in.StartsAt, in.EndsAt
	c.UpdatedAt = s.now().UTC()
	if err := s.repo.update(ctx, tx, sc.OrgID, c); err != nil {
		return Coupon{}, err
	}
	if err := s.record(ctx, tx, sc, audit.ActionCouponUpdated, c); err != nil {
		return Coupon{}, err
	}
	if err := tx.Commit(); err != nil {
		return Coupon{}, err
	}
	return c, nil
}

// SetEnabled habilita o deshabilita un cupón.
func (s *Service) SetEnabled(ctx context.Context, sc scope.Scope, id string, enabled bool) (Coupon, error) {
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Coupon{}, err
	}
	defer func() { _ = tx.Rollback() }()
	c, err := s.repo.setEnabled(ctx, tx, sc.OrgID, id, enabled, s.now())
	if err != nil {
		return Coupon{}, err
	}
	action := audit.ActionCouponDisabled
	if enabled {
		action = audit.ActionCouponEnabled
	}
	if err := s.record(ctx, tx, sc, action, c); err != nil {
		return Coupon{}, err
	}
	if err := tx.Commit(); err != nil {
		return Coupon{}, err
	}
	return c, nil
}

func (s *Service) record(ctx context.Context, tx *sql.Tx, sc scope.Scope, action string, c Coupon) error {
	return s.audit.RecordTx(ctx, tx, audit.Entry{
		OrgID: sc.OrgID, Action: action, EntityType: audit.EntityCoupon, EntityID: c.ID,
		Metadata: map[string]any{"code": c.Code},
	})
}

// Get lee un cupón de la organización.
func (s *Service) Get(ctx context.Context, orgID, id string) (Coupon, error) {
	return s.repo.getByID(ctx, orgID, id)
}

// FindByCode busca por código normalizado, sin bloqueo (cotización).
func (s *Service) FindByCode(ctx context.Context, orgID, code string) (Coupon, error) {
	return s.repo.getByCode(ctx, orgID, code)
}

// FindByCodeForUpdate lee el cupón con SELECT … FOR UPDATE dentro de tx. Dos
// pedidos del mismo cupón se atienden uno tras otro.
func (s *Service) FindByCodeForUpdate(ctx context.Context, tx *sql.Tx, orgID, code string) (Coupon, error) {
	return s.repo.getByCodeForUpdate(ctx, tx, orgID, code)
}

// List devuelve los cupones de la organización con sus usos y su estado.
func (s *Service) List(ctx context.Context, orgID string) ([]Item, error) {
	cs, err := s.repo.list(ctx, orgID, listLimit)
	if err != nil {
		return nil, err
	}
	var usage map[string]Usage
	if s.usage != nil && len(cs) > 0 {
		ids := make([]string, len(cs))
		for i, c := range cs {
			ids[i] = c.ID
		}
		if usage, err = s.usage.CouponUsage(ctx, orgID, ids, s.now()); err != nil {
			return nil, err
		}
	}
	now := s.now()
	out := make([]Item, len(cs))
	for i, c := range cs {
		u := usage[c.ID]
		out[i] = Item{Coupon: c, Usage: u, Status: c.Status(now, u.Live)}
	}
	return out, nil
}
