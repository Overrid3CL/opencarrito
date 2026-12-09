package payment

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
)

// PaymentWithEvents es un intento con su bitácora, del más antiguo al más nuevo.
type PaymentWithEvents struct {
	Payment
	Events []Event
}

// ListByOrder devuelve los intentos de un pedido, del más reciente al más antiguo.
// Cada bitácora va en orden cronológico y no incluye el detalle de la pasarela.
func (s *Service) ListByOrder(ctx context.Context, orgID, orderID string) ([]PaymentWithEvents, error) {
	pays, err := s.repo.listByOrder(ctx, orgID, orderID)
	if err != nil {
		return nil, err
	}
	out := make([]PaymentWithEvents, 0, len(pays))
	for _, p := range pays {
		events, err := s.repo.listEvents(ctx, orgID, p.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, PaymentWithEvents{Payment: p, Events: events})
	}
	return out, nil
}

// ListForPanel implementa order.PaymentLister. No copia payment_events.detail.
func (s *Service) ListForPanel(ctx context.Context, orgID, orderID string) ([]order.PanelPayment, error) {
	rows, err := s.ListByOrder(ctx, orgID, orderID)
	if err != nil {
		return nil, err
	}
	out := make([]order.PanelPayment, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPanelPayment(row))
	}
	return out, nil
}

func toPanelPayment(row PaymentWithEvents) order.PanelPayment {
	events := make([]order.PanelEvent, 0, len(row.Events))
	for _, e := range row.Events {
		events = append(events, order.PanelEvent{
			Source: e.Source, Kind: e.Kind, FromStatus: e.FromStatus, ToStatus: e.ToStatus,
			ProviderStatus: e.ProviderStatus, CreatedAt: e.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	out := order.PanelPayment{
		ID: row.ID, Attempt: row.Attempt, Gateway: row.Gateway, Status: row.Status,
		Amount: row.Amount, Currency: row.Currency, FailureReason: row.FailureReason,
		ProviderRef: row.ProviderRef,
		CreatedAt:   row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   row.UpdatedAt.UTC().Format(time.RFC3339),
		ExpiresAt:   row.ExpiresAt.UTC().Format(time.RFC3339),
		Events:      events,
	}
	if row.PaidAt != nil {
		out.PaidAt = row.PaidAt.UTC().Format(time.RFC3339)
	}
	return out
}
