package webhook_test

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

// Escenario «Pago que queda para revisión»: un pago confirmado con monto
// distinto no marca el pedido pagado ni dispara PaidHook.
func TestPaidHook_PagoQueQuedaParaRevision(t *testing.T) {
	e := newIntegrationEnv(t)
	_ = e.enableWebhook(t, "https://hooks.example/x")
	_, token, err := e.orders.Create(context.Background(), publicapi.Principal{OrgID: e.orgID, Livemode: false}, order.CreateInput{
		Items:          []pricing.Line{{ProductID: "polera-negra", Quantity: 2}},
		Customer:       order.Customer{Email: "ana@example.com", Name: "Ana"},
		ShippingMethod: "delivery",
		Address:        &order.Address{Line1: "Calle 1", Comuna: "Providencia", Region: "RM"},
		ExpectedTotal:  23980,
	})
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := e.pay.Start(context.Background(), publicapi.Principal{OrgID: e.orgID, Livemode: false}, token, payment.StartInput{
		Gateway: "fake", ReturnURL: "http://localhost:4321/gracias",
	})
	if err != nil {
		t.Fatal(err)
	}
	e.gw.SetState(p.ProviderRef, payment.ProviderState{
		Status: payment.ProviderPaid, Amount: p.Amount + 1, Currency: "CLP",
	})
	if err := e.pay.Reconcile(context.Background(), p.ID, payment.SourceReturn); err != nil {
		t.Fatal(err)
	}
	var n int
	err = e.db.QueryRow(`SELECT COUNT(*) FROM outbound_messages WHERE org_id = $1 AND channel = 'webhook'`, e.orgID).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no debió encolar webhook en revisión, n=%d", n)
	}
	got, err := e.orders.GetByToken(context.Background(), e.orgID, false, token)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status == order.StatusPaid {
		t.Fatal("el pedido no debió quedar pagado")
	}
}
