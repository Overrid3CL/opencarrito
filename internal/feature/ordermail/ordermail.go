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
	if err := enqueue(ctx, tx, o, buyer, "buyer"); err != nil {
		return err
	}
	if merchant != nil {
		return enqueue(ctx, tx, o, merchant, "merchant")
	}
	return nil
}

func enqueue(ctx context.Context, tx *sql.Tx, o order.Order, m *Mail, who string) error {
	_, _, err := outbox.Enqueue(ctx, tx, outbox.Message{
		OrgID:          o.OrgID,
		Channel:        outbox.ChannelEmail,
		Recipient:      m.To,
		Subject:        m.Subject,
		Body:           m.HTML,
		IdempotencyKey: "order:" + o.ID + ":paid:" + who,
		ReferenceType:  "order",
		ReferenceID:    o.ID,
	})
	return err
}
