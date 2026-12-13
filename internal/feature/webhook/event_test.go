package webhook_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
)

func TestNewOrderPaid_PedidoConDespacho(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	o.ShippingMethod = "delivery"
	o.Address = &order.Address{Line1: "Av. Siempre Viva 742", Line2: "", Comuna: "Providencia", ComunaCode: "13123", Region: "RM"}
	items := []pricing.PricedLine{{
		ProductID: "polera-negra", Name: "Polera negra",
		UnitPrice: 9995, Quantity: 2, Total: 19990,
		URL: "https://tienda.example/polera-negra", ImageURL: "https://cdn.example/polera.jpg",
	}}
	p := payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 23980}
	id, body, err := webhook.NewOrderPaid(o, items, p, now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(id, "evt_") || strings.Contains(id, "-") {
		t.Fatalf("id = %q", id)
	}
	assertGoldenOrderPaid(t, "pedido_con_despacho.json", id, body)
	var env map[string]any
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	data := env["data"].(map[string]any)
	ord := data["order"].(map[string]any)
	if ord["total"].(float64) != 23980 {
		t.Fatalf("total = %v", ord["total"])
	}
	line := ord["items"].([]any)[0].(map[string]any)
	if line["quantity"].(float64) != 2 || line["total"].(float64) != 19990 {
		t.Fatalf("línea %#v", line)
	}
	addr := ord["shipping_address"].(map[string]any)
	if addr["comuna"] != "Providencia" || addr["region"] != "RM" {
		t.Fatalf("dirección %#v", addr)
	}
	if addr["comuna_code"] != "13123" {
		t.Fatalf("comuna_code = %#v", addr["comuna_code"])
	}
}

// TestNewOrderPaid_PedidoAnteriorSinCodigoDeComuna: los pedidos creados antes
// de f1b-09 no tienen código; el cuerpo lo lleva como "" y no lo omite.
func TestNewOrderPaid_PedidoAnteriorSinCodigoDeComuna(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	o := sampleOrder(false, &now)
	o.Address = &order.Address{Line1: "Calle 1", Comuna: "Stgo Centro", Region: "RM"}
	_, body, err := webhook.NewOrderPaid(o, nil, payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 23980}, now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"comuna":"Stgo Centro","comuna_code":"","region":"RM"`) {
		t.Fatalf("cuerpo sin comuna_code vacío: %s", body)
	}
}

// TestWebhook_OpcionesPorItem cubre el escenario «Webhook» de variantes: el
// ítem trae options con los mismos tres campos por opción que la API pública.
func TestWebhook_OpcionesPorItem(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	o.Totals = pricing.Totals{Subtotal: 26990, ShippingTotal: 3990, Total: 30980, TaxIncluded: 4946}
	items := []pricing.PricedLine{{
		ProductID: "poleron-gris", Name: "Polerón gris",
		UnitPrice: 26990, Quantity: 1, Total: 26990,
		URL: "https://tienda.example/poleron-gris", ImageURL: "https://cdn.example/poleron.jpg",
		Options: []pricing.ChosenOption{
			{Name: "Talla", Value: "XL", PriceDelta: 2000},
			{Name: "Estampado", Value: "Sin estampado", PriceDelta: 0},
		},
	}}
	id, body, err := webhook.NewOrderPaid(o, items, payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 30980}, now)
	if err != nil {
		t.Fatal(err)
	}
	assertGoldenOrderPaid(t, "pedido_con_opciones.json", id, body)
	var env struct {
		Data struct {
			Order struct {
				Items []struct {
					Options []map[string]any `json:"options"`
				} `json:"items"`
			} `json:"order"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	opts := env.Data.Order.Items[0].Options
	if len(opts) != 2 || opts[0]["name"] != "Talla" || opts[0]["value"] != "XL" || opts[0]["price_delta"] != float64(2000) ||
		opts[1]["value"] != "Sin estampado" || opts[1]["price_delta"] != float64(0) {
		t.Fatalf("options = %#v", opts)
	}
}

func TestNewOrderPaid_RetiroEnTienda(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	o.ShippingMethod = "pickup"
	o.Address = nil
	o.Totals.ShippingTotal = 0
	o.Totals.Total = 19990
	items := []pricing.PricedLine{{
		ProductID: "polera-negra", Name: "Polera negra",
		UnitPrice: 9995, Quantity: 2, Total: 19990,
	}}
	p := payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 19990}
	id, body, err := webhook.NewOrderPaid(o, items, p, now)
	if err != nil {
		t.Fatal(err)
	}
	assertGoldenOrderPaid(t, "retiro_en_tienda.json", id, body)
	var env map[string]any
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	ord := env["data"].(map[string]any)["order"].(map[string]any)
	if ord["shipping_address"] != nil {
		t.Fatalf("shipping_address = %#v, want null", ord["shipping_address"])
	}
}

func TestNewOrderPaid_SinElToken(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	_, body, err := webhook.NewOrderPaid(o, nil, payment.Payment{ID: "p1", Gateway: "flow", Amount: 100}, now)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(body, []byte("token")) {
		t.Fatalf("el cuerpo no debe contener token: %s", body)
	}
	if bytes.Contains(body, []byte("origin_host")) || bytes.Contains(body, []byte("needs_review")) {
		t.Fatalf("campos prohibidos en el cuerpo: %s", body)
	}
}

func TestNewOrderPaid_PedidoDe100LineasConDireccionesLargas(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	long := strings.Repeat("a", 2000)
	items := make([]pricing.PricedLine, 100)
	for i := range items {
		items[i] = pricing.PricedLine{
			ProductID: "p", Name: "Producto", UnitPrice: 100, Quantity: 1, Total: 100,
			URL: "https://example.com/" + long, ImageURL: "https://cdn.example/" + long,
		}
	}
	_, body, err := webhook.NewOrderPaid(o, items, payment.Payment{ID: "p1", Gateway: "flow", Amount: 100}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) > 200*1024 {
		t.Fatalf("cuerpo demasiado grande: %d", len(body))
	}
	var env struct {
		Data struct {
			Order struct {
				Items []struct {
					URL      string `json:"url"`
					ImageURL string `json:"image_url"`
				} `json:"items"`
			} `json:"order"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data.Order.Items) != 100 {
		t.Fatalf("líneas = %d", len(env.Data.Order.Items))
	}
	for i, it := range env.Data.Order.Items {
		if it.URL != "" || it.ImageURL != "" {
			t.Fatalf("línea %d aún tiene URL", i)
		}
	}
}

func TestNewOrderPaid_PedidoNormal(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	items := []pricing.PricedLine{
		{ProductID: "a", Name: "A", UnitPrice: 1000, Quantity: 1, Total: 1000, URL: "https://a", ImageURL: "https://ia"},
		{ProductID: "b", Name: "B", UnitPrice: 2000, Quantity: 1, Total: 2000, URL: "https://b", ImageURL: "https://ib"},
		{ProductID: "c", Name: "C", UnitPrice: 3000, Quantity: 1, Total: 3000, URL: "https://c", ImageURL: "https://ic"},
	}
	_, body, err := webhook.NewOrderPaid(o, items, payment.Payment{ID: "p1", Gateway: "flow", Amount: 6000}, now)
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data struct {
			Order struct {
				Items []struct {
					URL      string `json:"url"`
					ImageURL string `json:"image_url"`
				} `json:"items"`
			} `json:"order"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	for i, it := range env.Data.Order.Items {
		if it.URL == "" || it.ImageURL == "" {
			t.Fatalf("línea %d sin URL", i)
		}
	}
}

func TestNewTestEvent(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	id, body, err := webhook.NewTestEvent(false, now)
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	if env["type"] != webhook.TypeWebhookTest || env["id"] != id {
		t.Fatalf("%#v", env)
	}
	data, ok := env["data"].(map[string]any)
	if !ok || len(data) != 0 {
		t.Fatalf("data = %#v", env["data"])
	}
}

func sampleOrder(livemode bool, paidAt *time.Time) order.Order {
	return order.Order{
		ID: "9f3c0000000000000000000000000000", OrgID: "org_1", Livemode: livemode,
		Number: 12, Status: order.StatusPaid, Currency: "CLP",
		Totals: pricing.Totals{
			Subtotal: 19990, ShippingTotal: 3990, Total: 23980, TaxIncluded: 3829,
		},
		Customer: order.Customer{
			Name: "Ana Pérez", Email: "ana@example.com", Phone: "+56912345678", RUT: "12.345.678-5",
		},
		ShippingMethod: "delivery",
		Address: &order.Address{
			Line1: "Av. Siempre Viva 742", Line2: "", Comuna: "Providencia", ComunaCode: "13123", Region: "RM",
		},
		CreatedAt: time.Date(2026, 12, 10, 14, 58, 11, 0, time.UTC),
		PaidAt:    paidAt,
	}
}

func assertGoldenOrderPaid(t *testing.T, name, id string, body []byte) {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	got["id"] = "evt_GOLDEN"
	if data, ok := got["data"].(map[string]any); ok {
		if ord, ok := data["order"].(map[string]any); ok {
			_ = ord
		}
	}
	normalized, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	// Re-marshal with fixed id in the raw body for stable golden comparison.
	fixed := bytes.ReplaceAll(body, []byte(id), []byte("evt_GOLDEN"))
	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, append(fixed, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("lee golden %s (UPDATE_GOLDEN=1 para crearlo): %v", path, err)
	}
	want = bytes.TrimSpace(want)
	fixed = bytes.TrimSpace(fixed)
	if !bytes.Equal(fixed, want) {
		t.Fatalf("cuerpo != golden %s\ngot:\n%s\nwant:\n%s\n(normalized map: %s)", name, fixed, want, normalized)
	}
}
