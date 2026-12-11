package webhook

import (
	"context"
	"database/sql"
	"net/url"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

// PaidHook returns a payment.PaidHook that enqueues order.paid when the
// destination for the order's mode is enabled.
func (f *Feature) PaidHook(orders *order.Service) payment.PaidHook {
	return func(ctx context.Context, tx *sql.Tx, o order.Order, p payment.Payment) error {
		ep, ok, err := f.Store.GetQ(ctx, tx, o.OrgID, o.Livemode)
		if err != nil {
			return err
		}
		if !ok || !ep.Enabled {
			return nil
		}
		items, err := orders.ItemsTx(ctx, tx, o.OrgID, o.ID)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		id, body, err := NewOrderPaid(o, items, p, now)
		if err != nil {
			return err
		}
		host := recipientHost(ep.URL)
		_, _, err = outbox.Enqueue(ctx, tx, outbox.Message{
			OrgID:          o.OrgID,
			Channel:        "webhook",
			Recipient:      host,
			Subject:        TypeOrderPaid,
			Body:           string(body),
			Data:           map[string]any{"event_id": id, "livemode": o.Livemode},
			IdempotencyKey: "order:" + o.ID + ":paid:webhook",
			ReferenceType:  "order",
			ReferenceID:    o.ID,
		})
		return err
	}
}

func recipientHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.Scheme == "" || u.Host == "" {
		return raw
	}
	return u.Scheme + "://" + u.Host
}
