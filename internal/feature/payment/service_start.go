package payment

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/google/uuid"
)

type storeReader interface {
	Get(ctx context.Context, orgID string) (store.Store, error)
	HostAllowed(ctx context.Context, orgID, host string, livemode bool) (bool, error)
}

// Service inicia pagos y los reconcilia.
type Service struct {
	repo     Repository
	orders   *order.Service
	stores   storeReader
	registry *Registry
	cfg      config.Config
	hooks    []PaidHook
	now      func() time.Time
}

func NewService(repo Repository, orders *order.Service, stores storeReader, reg *Registry, cfg config.Config) *Service {
	if reg == nil {
		reg = NewRegistry()
	}
	return &Service{repo: repo, orders: orders, stores: stores, registry: reg, cfg: cfg, now: time.Now}
}

// SetClock reemplaza el reloj (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Start abre un intento de pago o devuelve el que ya está abierto con la misma pasarela.
// created es false cuando se devuelve un pago que ya existía.
func (s *Service) Start(ctx context.Context, p publicapi.Principal, token string, in StartInput) (Payment, bool, error) {
	var err error
	in, err = normalizeStart(in)
	if err != nil {
		return Payment{}, false, err
	}
	conflictRetry := false
	for range 4 {
		o, err := s.orders.GetByToken(ctx, p.OrgID, p.Livemode, token)
		if err != nil {
			return Payment{}, false, err
		}
		reg, cfg, err := s.gatewayFor(ctx, p, in.Gateway)
		if err != nil {
			return Payment{}, false, err
		}
		if err := s.returnAllowed(ctx, p, in.ReturnURL); err != nil {
			return Payment{}, false, err
		}
		now := s.now().UTC()
		if !o.Payable(now) {
			return Payment{}, false, ErrOrderNotPayable
		}
		open, found, err := s.repo.openByOrder(ctx, o.ID)
		if err != nil {
			return Payment{}, false, err
		}
		if found {
			pay, done, err := s.resolveOpen(ctx, open, in.Gateway, now)
			if err != nil {
				return Payment{}, false, err
			}
			if done {
				return pay, false, nil
			}
			continue
		}
		pay, err := s.createAttempt(ctx, p, o, reg, cfg, in, token, now)
		if isUniqueViolation(err) && !conflictRetry {
			conflictRetry = true
			continue
		}
		if err != nil {
			return Payment{}, false, err
		}
		return pay, true, nil
	}
	return Payment{}, false, ErrPaymentInProgress
}

func (s *Service) gatewayFor(ctx context.Context, p publicapi.Principal, id string) (Registration, GatewayConfig, error) {
	reg, ok := s.registry.Get(id)
	if !ok {
		return Registration{}, GatewayConfig{}, ErrGatewayUnavailable
	}
	cfg, enabled, err := reg.Config.GatewayConfig(ctx, p.OrgID, p.Livemode)
	if err != nil {
		return Registration{}, GatewayConfig{}, err
	}
	if !enabled {
		return Registration{}, GatewayConfig{}, ErrGatewayUnavailable
	}
	return reg, cfg, nil
}

func (s *Service) returnAllowed(ctx context.Context, p publicapi.Principal, raw string) error {
	host, err := store.NormalizeHost(raw)
	if err != nil {
		return ErrReturnURLNotAllowed
	}
	ok, err := s.stores.HostAllowed(ctx, p.OrgID, host, p.Livemode)
	if err != nil {
		return err
	}
	if !ok {
		return ErrReturnURLNotAllowed
	}
	return nil
}

// resolveOpen aplica el paso 6. done indica que hay que devolver pay sin crear otro.
func (s *Service) resolveOpen(ctx context.Context, open Payment, gateway string, now time.Time) (Payment, bool, error) {
	switch open.Status {
	case StatusPending:
		if !now.Before(open.ExpiresAt) {
			if err := s.Reconcile(ctx, open.ID, SourceCreate); err != nil {
				return Payment{}, false, err
			}
			return Payment{}, false, nil
		}
		if open.Gateway == gateway {
			return open, true, nil
		}
		return Payment{}, false, ErrPaymentInProgress
	case StatusCreated:
		if now.Before(open.CreatedAt.Add(CreateGrace)) {
			return Payment{}, false, ErrPaymentInProgress
		}
		if err := s.failCreated(ctx, open, ReasonCreateAbandoned, SourceCreate, now); err != nil {
			return Payment{}, false, err
		}
		return Payment{}, false, nil
	default:
		return Payment{}, false, nil
	}
}

func (s *Service) createAttempt(ctx context.Context, p publicapi.Principal, o order.Order, reg Registration, cfg GatewayConfig, in StartInput, token string, now time.Time) (Payment, error) {
	pay := Payment{
		ID: uuid.NewString(), OrgID: o.OrgID, OrderID: o.ID, Livemode: o.Livemode,
		Gateway: in.Gateway, Status: StatusCreated, Amount: o.Totals.Total, Currency: "CLP",
		ReturnURL: in.ReturnURL, CreatedAt: now, UpdatedAt: now, ExpiresAt: now.Add(TTL),
	}
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Payment{}, err
	}
	defer func() { _ = tx.Rollback() }()
	attempt, err := s.repo.insertCreated(ctx, tx, pay)
	if err != nil {
		return Payment{}, err
	}
	pay.Attempt = attempt
	if err := s.repo.insertEvent(ctx, tx, Event{
		ID: uuid.NewString(), OrgID: pay.OrgID, PaymentID: pay.ID,
		Source: SourceCreate, Kind: kindCreated, ToStatus: StatusCreated, CreatedAt: now,
	}); err != nil {
		return Payment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Payment{}, err
	}

	st, err := s.stores.Get(ctx, p.OrgID)
	if err != nil {
		return Payment{}, err
	}
	base := strings.TrimRight(strings.TrimSpace(s.cfg.Auth.AppBaseURL), "/")
	input := CreateInput{
		PaymentID: pay.ID, OrderNumber: o.Number, Amount: pay.Amount, Currency: "CLP",
		Subject:       fmt.Sprintf("Pedido %d - %s", o.Number, st.PublicName),
		CustomerEmail: o.Customer.Email,
		ReturnURL:     base + "/api/public/v1/orders/" + token + "/payments/" + pay.ID + "/return",
		NotifyURL:     base + "/api/hooks/" + reg.Gateway.ID() + "/" + pay.ID,
		ExpiresAt:     pay.ExpiresAt,
	}
	// Fuera de toda transacción: la pasarela no puede sostener un bloqueo.
	gctx, cancel := context.WithTimeout(ctx, GatewayTimeout)
	result, callErr := reg.Gateway.Create(gctx, cfg, input)
	cancel()
	if err := s.finishCreate(ctx, pay, result, callErr); err != nil {
		return Payment{}, err
	}
	return s.repo.getByID(ctx, pay.OrgID, pay.ID)
}

func (s *Service) finishCreate(ctx context.Context, pay Payment, result CreateResult, callErr error) error {
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	locked, err := s.repo.lock(ctx, tx, pay.OrgID, pay.ID)
	if err != nil {
		return err
	}
	if locked.Status != StatusCreated {
		return tx.Commit()
	}
	now := s.now().UTC()
	if callErr != nil || result.ProviderRef == "" || result.RedirectURL == "" {
		if callErr != nil {
			slog.Error("payment create", "payment_id", pay.ID, "gateway", pay.Gateway, "err", callErr)
		}
		if err := s.repo.markFailed(ctx, tx, pay.OrgID, pay.ID, ReasonGatewayError, now); err != nil {
			return err
		}
		if err := s.repo.insertEvent(ctx, tx, transition(pay, StatusCreated, StatusFailed, SourceCreate, "", nil, now)); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		return ErrGatewayError
	}
	if err := s.repo.markPending(ctx, tx, pay.OrgID, pay.ID, result.ProviderRef, result.RedirectURL, now); err != nil {
		return err
	}
	if err := s.repo.insertEvent(ctx, tx, transition(pay, StatusCreated, StatusPending, SourceCreate, "", nil, now)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) failCreated(ctx context.Context, pay Payment, reason, source string, now time.Time) error {
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	locked, err := s.repo.lock(ctx, tx, pay.OrgID, pay.ID)
	if err != nil {
		return err
	}
	if locked.Status != StatusCreated {
		return tx.Commit()
	}
	if err := s.repo.markFailed(ctx, tx, pay.OrgID, pay.ID, reason, now); err != nil {
		return err
	}
	if err := s.repo.insertEvent(ctx, tx, transition(pay, StatusCreated, StatusFailed, source, "", map[string]any{"reason": reason}, now)); err != nil {
		return err
	}
	return tx.Commit()
}

func transition(p Payment, from, to, source, provider string, detail map[string]any, now time.Time) Event {
	return Event{
		ID: uuid.NewString(), OrgID: p.OrgID, PaymentID: p.ID,
		Source: source, Kind: kindTransition, FromStatus: from, ToStatus: to,
		ProviderStatus: provider, Detail: detail, CreatedAt: now,
	}
}
