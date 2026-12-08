package payment

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/google/uuid"
)

// PaidHook runs inside the transaction that marks an order as paid.
// It must only write to the database through tx (for example, outbox.Enqueue).
type PaidHook func(ctx context.Context, tx *sql.Tx, o order.Order, p Payment) error

// OnPaid registra una acción que corre, en orden, al marcar un pedido como pagado.
func (s *Service) OnPaid(h PaidHook) { s.hooks = append(s.hooks, h) }

// Reconcile es la única operación que cambia el estado de un pago ya creado
// y la única que hace que un pedido pase a pagado.
func (s *Service) Reconcile(ctx context.Context, paymentID, source string) error {
	p, err := s.repo.getAny(ctx, paymentID)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	if p.Status == StatusPaid {
		return nil
	}
	if p.Status == StatusCreated {
		if now.Before(p.CreatedAt.Add(CreateGrace)) {
			return nil
		}
		return s.failCreated(ctx, p, ReasonCreateAbandoned, source, now)
	}
	reg, ok := s.registry.Get(p.Gateway)
	if !ok {
		return ErrGatewayUnavailable
	}
	cfg, _, err := reg.Config.GatewayConfig(ctx, p.OrgID, p.Livemode)
	if err != nil {
		return err
	}
	gctx, cancel := context.WithTimeout(ctx, GatewayTimeout)
	state, ferr := reg.Gateway.Fetch(gctx, cfg, p.ProviderRef)
	cancel()
	if ferr != nil {
		if err := s.repo.touchChecked(ctx, p.OrgID, p.ID, now); err != nil {
			return err
		}
		return ferr
	}
	return s.applyObserved(ctx, p.OrgID, p.ID, state, cfg, source, now)
}

func (s *Service) applyObserved(ctx context.Context, orgID, paymentID string, state ProviderState, cfg GatewayConfig, source string, now time.Time) error {
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	p, err := s.repo.lock(ctx, tx, orgID, paymentID)
	if err != nil {
		return err
	}
	target := next(p.Status, state.Status, !now.Before(p.ExpiresAt))
	if target == "" {
		if err := s.repo.setLastChecked(ctx, tx, p.OrgID, p.ID, now); err != nil {
			return err
		}
		return tx.Commit()
	}
	reason := ""
	var paidAt *time.Time
	if target == StatusPaid {
		paidAt = &now
	} else {
		reason = state.Reason
	}
	if err := s.repo.apply(ctx, tx, p.OrgID, p.ID, p.Status, target, reason, paidAt, now); err != nil {
		return err
	}
	if err := s.repo.insertEvent(ctx, tx, transition(p, p.Status, target, source, string(state.Status), safeDetail(state.Detail, cfg.Credentials), now)); err != nil {
		return err
	}
	if target == StatusPaid {
		if err := s.onPaid(ctx, tx, p, state, source, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Service) onPaid(ctx context.Context, tx *sql.Tx, p Payment, state ProviderState, source string, now time.Time) error {
	o, err := s.orders.GetForUpdate(ctx, tx, p.OrgID, p.OrderID)
	if err != nil {
		return err
	}
	if reason := reviewReason(p, state, o); reason != "" {
		if err := s.orders.FlagForReview(ctx, tx, p.OrgID, p.OrderID, reason); err != nil {
			return err
		}
		return s.repo.insertEvent(ctx, tx, Event{
			ID: uuid.NewString(), OrgID: p.OrgID, PaymentID: p.ID,
			Source: source, Kind: kindReview, FromStatus: StatusPaid, ToStatus: StatusPaid,
			ProviderStatus: string(state.Status), Detail: map[string]any{"reason": reason}, CreatedAt: now,
		})
	}
	if err := s.orders.MarkPaid(ctx, tx, p.OrgID, p.OrderID, now); err != nil {
		return err
	}
	o.Status = order.StatusPaid
	o.PaidAt = &now
	p.Status = StatusPaid
	p.PaidAt = &now
	for _, h := range s.hooks {
		if err := h(ctx, tx, o, p); err != nil {
			return err
		}
	}
	return nil
}

func reviewReason(p Payment, state ProviderState, o order.Order) string {
	if state.Amount != p.Amount || state.Currency != p.Currency || p.Amount != o.Totals.Total {
		return ReasonAmountMismatch
	}
	if o.Status == order.StatusPaid {
		return ReasonDuplicatePayment
	}
	if o.Status == order.StatusCancelled {
		return ReasonOrderNotPayable
	}
	return ""
}

func safeDetail(detail map[string]any, creds map[string]string) map[string]any {
	if len(detail) == 0 {
		return nil
	}
	out := make(map[string]any, len(detail))
	for k, v := range detail {
		if _, secretKey := creds[k]; secretKey {
			continue
		}
		if s, ok := v.(string); ok && credentialValue(creds, s) {
			continue
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func credentialValue(creds map[string]string, v string) bool {
	if v == "" {
		return false
	}
	for _, c := range creds {
		if c != "" && c == v {
			return true
		}
	}
	return false
}

// LastStatus es el estado del intento más reciente del pedido.
func (s *Service) LastStatus(ctx context.Context, orgID, orderID string) (string, bool, error) {
	return s.repo.lastStatus(ctx, orgID, orderID)
}

// ReconcileDue revisa los pagos abiertos que la tarea periódica debe mirar.
func (s *Service) ReconcileDue(ctx context.Context, now time.Time) (int64, error) {
	now = now.UTC()
	ids, err := s.repo.listDue(ctx, now.Add(-RecheckEvery), now.Add(-CreateGrace))
	if err != nil {
		return 0, err
	}
	var n int64
	for _, id := range ids {
		if err := s.Reconcile(ctx, id, SourceJob); err != nil {
			slog.Error("payment reconcile", "payment_id", id, "err", err)
			continue
		}
		n++
	}
	return n, nil
}

func (s *Service) paymentForReturn(ctx context.Context, token, paymentID string) (Payment, error) {
	o, err := s.orders.GetByTokenAnyStore(ctx, token)
	if err != nil {
		return Payment{}, err
	}
	return s.repo.getForOrder(ctx, o.OrgID, o.ID, paymentID)
}

func (s *Service) paymentForHook(ctx context.Context, gateway, paymentID string) (Payment, error) {
	return s.repo.getForHook(ctx, paymentID, gateway)
}
