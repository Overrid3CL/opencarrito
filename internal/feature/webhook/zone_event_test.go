package webhook_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
)

func decodeShipping(t *testing.T, body []byte) map[string]json.RawMessage {
	t.Helper()
	var env struct {
		Data struct {
			Order map[string]json.RawMessage `json:"order"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	return env.Data.Order
}

// Escenario «Webhook» de specs/despacho-por-zona: el cuerpo trae shipping_zone,
// shipping_weight_grams y el código de la comuna.
func TestWebhook_PedidoConZonaYPeso(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	o.Totals = pricing.Totals{Subtotal: 25980, ShippingTotal: 2990, Total: 28970, TaxIncluded: 4625}
	o.Address = &order.Address{Line1: "Av. 1", Comuna: "Maipú", ComunaCode: "13119", Region: "RM"}
	o.ShippingZoneName = "Santiago"
	o.ShippingWeightGrams = 500
	items := []pricing.PricedLine{{
		ProductID: "polera-negra", Name: "Polera negra", UnitPrice: 12990, Quantity: 2, Total: 25980,
		URL: "https://tienda.example/polera-negra", ImageURL: "https://cdn.example/polera.jpg",
	}}
	id, body, err := webhook.NewOrderPaid(o, items, payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 28970}, now)
	if err != nil {
		t.Fatal(err)
	}
	assertGoldenOrderPaid(t, "pedido_con_zona.json", id, body)
	got := decodeShipping(t, body)
	if string(got["shipping_zone"]) != `"Santiago"` || string(got["shipping_weight_grams"]) != `500` {
		t.Fatalf("zona %s peso %s", got["shipping_zone"], got["shipping_weight_grams"])
	}
	var addr struct {
		ComunaCode string `json:"comuna_code"`
	}
	if err := json.Unmarshal(got["shipping_address"], &addr); err != nil || addr.ComunaCode != "13119" {
		t.Fatalf("dirección %s (%v)", got["shipping_address"], err)
	}
}

// Con costo fijo la zona va vacía y el peso sigue; con retiro, ambos en cero.
func TestWebhook_SinZonaLlevaCadenaVaciaYPeso(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	o := sampleOrder(false, &now)
	o.ShippingWeightGrams = 500
	_, body, err := webhook.NewOrderPaid(o, nil, payment.Payment{ID: "p", Gateway: "flow", Amount: 1}, now)
	if err != nil {
		t.Fatal(err)
	}
	got := decodeShipping(t, body)
	if string(got["shipping_zone"]) != `""` || string(got["shipping_weight_grams"]) != `500` {
		t.Fatalf("costo fijo: zona %s peso %s", got["shipping_zone"], got["shipping_weight_grams"])
	}

	o = sampleOrder(false, &now)
	o.ShippingMethod, o.Address = "pickup", nil
	_, body, err = webhook.NewOrderPaid(o, nil, payment.Payment{ID: "p", Gateway: "flow", Amount: 1}, now)
	if err != nil {
		t.Fatal(err)
	}
	got = decodeShipping(t, body)
	if string(got["shipping_zone"]) != `""` || string(got["shipping_weight_grams"]) != `0` {
		t.Fatalf("retiro: zona %s peso %s", got["shipping_zone"], got["shipping_weight_grams"])
	}
}
