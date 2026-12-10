// Package ordermail arma y encola los correos de un pedido pagado.
package ordermail

import (
	"context"
	"database/sql"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
)

// Mail es un correo ya renderizado.
type Mail struct {
	To, Subject, HTML string
}

// Service renders and enqueues the e-mails of a paid order.
//
// orders no está en el boceto de New de design.md. PaidHook lo necesita para
// leer las líneas con order.Service.ItemsTx dentro de la transacción de pago.
type Service struct {
	stores     *store.Service
	orders     *order.Service
	appBaseURL string
}

// New arma el servicio. appBaseURL es el origen del enlace al panel.
func New(stores *store.Service, orders *order.Service, appBaseURL string) *Service {
	return &Service{stores: stores, orders: orders, appBaseURL: appBaseURL}
}

// PaidHook is registered with payment.Service.OnPaid.
func (s *Service) PaidHook(ctx context.Context, tx *sql.Tx, o order.Order, p payment.Payment) error {
	st, err := s.stores.Get(ctx, o.OrgID)
	if err != nil {
		return err
	}
	items, err := s.orders.ItemsTx(ctx, tx, o.OrgID, o.ID)
	if err != nil {
		return err
	}
	o.Items = items
	buyer, merchant, err := s.Render(st, o)
	if err != nil {
		return err
	}
	if err := enqueue(ctx, tx, o, buyer, "order:"+o.ID+":paid:buyer"); err != nil {
		return err
	}
	if merchant != nil {
		return enqueue(ctx, tx, o, merchant, "order:"+o.ID+":paid:merchant")
	}
	return nil
}

// FulfilledHook se registra con order.Service.OnFulfilled.
func (s *Service) FulfilledHook(ctx context.Context, tx *sql.Tx, ev order.ActionEvent) error {
	if !ev.NotifyBuyer || ev.Order.ShippingMethod != order.ShippingDelivery {
		return nil
	}
	st, err := s.stores.Get(ctx, ev.Order.OrgID)
	if err != nil {
		return err
	}
	mail, err := s.RenderFulfilled(st, ev.Order)
	if err != nil {
		return err
	}
	return enqueue(ctx, tx, ev.Order, mail, "order:"+ev.Order.ID+":fulfilled:buyer")
}

// CancelledHook se registra con order.Service.OnCancelled.
func (s *Service) CancelledHook(ctx context.Context, tx *sql.Tx, ev order.ActionEvent) error {
	if !ev.NotifyBuyer {
		return nil
	}
	st, err := s.stores.Get(ctx, ev.Order.OrgID)
	if err != nil {
		return err
	}
	mail, err := s.RenderCancelled(st, ev.Order, ev.WasPaid)
	if err != nil {
		return err
	}
	return enqueue(ctx, tx, ev.Order, mail, "order:"+ev.Order.ID+":cancelled:buyer")
}

func enqueue(ctx context.Context, tx *sql.Tx, o order.Order, m *Mail, key string) error {
	_, _, err := outbox.Enqueue(ctx, tx, outbox.Message{
		OrgID:          o.OrgID,
		Channel:        outbox.ChannelEmail,
		Recipient:      m.To,
		Subject:        m.Subject,
		Body:           m.HTML,
		IdempotencyKey: key,
		ReferenceType:  "order",
		ReferenceID:    o.ID,
	})
	return err
}
