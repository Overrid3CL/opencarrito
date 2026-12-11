package webhook_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
)

func decodeCoupon(t *testing.T, body []byte) (raw map[string]json.RawMessage, discount float64) {
	t.Helper()
	var env struct {
		Data struct {
			Order map[string]json.RawMessage `json:"order"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(env.Data.Order["discount_total"], &discount); err != nil {
		t.Fatal(err)
	}
	return env.Data.Order, discount
}

// Escenario «Webhook» de specs/cupones: el cuerpo trae discount_total y coupon.
func TestWebhook_PedidoConCupon(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	o.Totals = pricing.Totals{Subtotal: 25980, DiscountTotal: 2598, ShippingTotal: 3990, Total: 27372, TaxIncluded: 4370}
	o.CouponCode = "VERANO10"
	items := []pricing.PricedLine{{
		ProductID: "polera-negra", Name: "Polera negra", UnitPrice: 12990, Quantity: 2, Total: 25980,
		URL: "https://tienda.example/polera-negra", ImageURL: "https://cdn.example/polera.jpg",
	}}
	id, body, err := webhook.NewOrderPaid(o, items, payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 27372}, now)
	if err != nil {
		t.Fatal(err)
	}
	assertGoldenOrderPaid(t, "pedido_con_cupon.json", id, body)
	order, discount := decodeCoupon(t, body)
	if discount != 2598 || string(order["coupon"]) != `{"code":"VERANO10"}` {
		t.Fatalf("discount_total %v coupon %s", discount, order["coupon"])
	}
}

func TestWebhook_PedidoSinCuponTraeNull(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	_, body, err := webhook.NewOrderPaid(sampleOrder(false, &paidAt), nil, payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 23980}, now)
	if err != nil {
		t.Fatal(err)
	}
	order, discount := decodeCoupon(t, body)
	if discount != 0 || string(order["coupon"]) != "null" {
		t.Fatalf("discount_total %v coupon %s", discount, order["coupon"])
	}
}
