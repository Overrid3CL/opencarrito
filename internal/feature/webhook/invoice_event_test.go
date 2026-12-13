package webhook_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
)

func invoiceOf(t *testing.T, body []byte) (keys []string, invoice json.RawMessage) {
	t.Helper()
	var env struct {
		Data struct {
			Order json.RawMessage `json:"order"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	// Las claves en el orden en que están escritas en el cuerpo.
	dec := json.NewDecoder(bytes.NewReader(env.Data.Order))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, k.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(env.Data.Order, &fields); err != nil {
		t.Fatal(err)
	}
	return keys, fields["invoice"]
}

// Escenario «Webhook» de specs/datos-factura: el cuerpo trae `invoice` con los datos.
func TestWebhook_PedidoConFactura(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	o := sampleOrder(false, &paidAt)
	o.Invoice = &order.Invoice{
		BusinessName: "Comercial Los Aromos SpA",
		RUT:          "77777777-7",
		Activity:     "Venta al por menor de prendas de vestir",
		Address: order.InvoiceAddress{
			Line1: "Av. Providencia 1234, of. 56", Comuna: "Providencia", ComunaCode: "13123", Region: "RM",
		},
	}
	id, body, err := webhook.NewOrderPaid(o, nil, payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 23980}, now)
	if err != nil {
		t.Fatal(err)
	}
	assertGoldenOrderPaid(t, "pedido_con_factura.json", id, body)
	keys, invoice := invoiceOf(t, body)
	want := `{"business_name":"Comercial Los Aromos SpA","rut":"77777777-7","activity":"Venta al por menor de prendas de vestir","address":{"line1":"Av. Providencia 1234, of. 56","comuna":"Providencia","comuna_code":"13123","region":"RM"}}`
	if string(invoice) != want {
		t.Fatalf("invoice = %s", invoice)
	}
	// Va después de customer.
	pos := map[string]int{}
	for i, k := range keys {
		pos[k] = i
	}
	if pos["invoice"] != pos["customer"]+1 {
		t.Fatalf("invoice debe ir justo después de customer: %v", keys)
	}
}

// Un pedido sin factura lleva `invoice: null` (la clave siempre está).
func TestWebhook_PedidoSinFacturaTraeNull(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	paidAt := now
	_, body, err := webhook.NewOrderPaid(sampleOrder(false, &paidAt), nil, payment.Payment{ID: "pay_abc", Gateway: "flow", Amount: 23980}, now)
	if err != nil {
		t.Fatal(err)
	}
	_, invoice := invoiceOf(t, body)
	if string(invoice) != "null" {
		t.Fatalf("invoice = %q, quiero null", invoice)
	}
}

// El camino completo: pedido con factura, pago aprobado y entrega por el outbox. El cuerpo
// recibido trae `invoice` tal como se guardó.
func TestIntegracion_PagoDePedidoConFacturaEntregaInvoice(t *testing.T) {
	var mu sync.Mutex
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	e := newIntegrationEnv(t)
	ctx, sc := e.owner()
	if _, err := e.stores.Update(ctx, sc, store.UpdateInput{
		PublicName: "Tienda", DeliveryEnabled: true, ShippingFlatCost: "3990", PickupEnabled: true, InvoiceEnabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	_ = e.enableWebhook(t, srv.URL)
	e.payApprovedWith(t, &order.Invoice{
		BusinessName: "Comercial Los Aromos SpA", RUT: "77777777-7", Activity: "Venta al por menor de prendas de vestir",
		Address: order.InvoiceAddress{Line1: "Av. Providencia 1234, of. 56", Comuna: "Providencia", ComunaCode: "13123", Region: "RM"},
	})
	e.dispatch(t)

	mu.Lock()
	defer mu.Unlock()
	_, invoice := invoiceOf(t, gotBody)
	want := `{"business_name":"Comercial Los Aromos SpA","rut":"77777777-7","activity":"Venta al por menor de prendas de vestir","address":{"line1":"Av. Providencia 1234, of. 56","comuna":"Providencia","comuna_code":"13123","region":"RM"}}`
	if string(invoice) != want {
		t.Fatalf("invoice recibido = %s (cuerpo %s)", invoice, gotBody)
	}
}
