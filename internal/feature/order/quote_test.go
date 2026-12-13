package order_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

const quoteBody = `{
  "items": [{"id": "polera-negra", "quantity": 2}],
  "shipping": {"method": "delivery", "address": {"region": "RM", "comuna": "Ñuñoa"}}
}`

func TestCotizacionConDespacho(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"currency": "CLP", "subtotal": float64(25980), "discount_total": float64(0),
		"shipping_total": float64(3990), "total": float64(29970), "tax_included": float64(4785),
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s = %#v, want %#v\n%s", k, got[k], v, rec.Body.String())
		}
	}
	items, _ := got["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items %#v", got["items"])
	}
	line := items[0].(map[string]any)
	if line["id"] != "polera-negra" || line["name"] != "Polera negra" || line["unit_price"] != float64(12990) || line["quantity"] != float64(2) || line["total"] != float64(25980) {
		t.Fatalf("línea %#v", line)
	}
}

func TestCotizacionConRetiro(t *testing.T) {
	f := newFixture(t)
	f.configureStore(t, true, "3990", true)
	body := `{
	  "items": [{"id": "polera-blanca", "quantity": 1}],
	  "shipping": {"method": "pickup"}
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["shipping_total"] != float64(0) || got["total"] != float64(11990) || got["discount_total"] != float64(0) {
		t.Fatalf("totales %#v", got)
	}
}

func TestCotizacion_NoDejaRastro(t *testing.T) {
	f := newFixture(t)
	var before int64
	if err := f.db.QueryRow(`SELECT COALESCE(last_number, 0) FROM order_counters WHERE org_id = $1 AND livemode = false`, f.orgID).Scan(&before); err != nil {
		before = 0
	}
	var ordersBefore int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE org_id = $1`, f.orgID).Scan(&ordersBefore); err != nil {
		t.Fatal(err)
	}
	h := f.router(100)
	for i := 0; i < 10; i++ {
		rec := do(h, http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteBody)
		if rec.Code != http.StatusOK {
			t.Fatalf("cotización %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	created := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody)
	if created.Code != http.StatusCreated {
		t.Fatalf("crear %d %s", created.Code, created.Body.String())
	}
	var got struct {
		Number float64 `json:"number"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	wantNumber := before + 1
	if before == 0 {
		wantNumber = 1
	}
	if int64(got.Number) != wantNumber {
		t.Fatalf("número %v, want %d (antes %d)", got.Number, wantNumber, before)
	}
	var ordersAfter int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE org_id = $1`, f.orgID).Scan(&ordersAfter); err != nil {
		t.Fatal(err)
	}
	if ordersAfter != ordersBefore+1 {
		t.Fatalf("pedidos %d → %d", ordersBefore, ordersAfter)
	}
}

func TestCotizacion_OrdenDeLasLineas(t *testing.T) {
	f := newFixture(t)
	body := `{
	  "items": [
	    {"id": "polera-blanca", "quantity": 1},
	    {"id": "polera-negra", "quantity": 1}
	  ],
	  "shipping": {"method": "delivery", "address": {"region": "RM", "comuna": "Ñuñoa"}}
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 || got.Items[0].ID != "polera-blanca" || got.Items[1].ID != "polera-negra" {
		t.Fatalf("orden %#v", got.Items)
	}
}

func TestCotizacion_ProductoInexistente(t *testing.T) {
	f := newFixture(t)
	body := `{
	  "items": [{"id": "polera-roja", "quantity": 1}],
	  "shipping": {"method": "delivery", "address": {"region": "RM", "comuna": "Ñuñoa"}}
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "cart_invalid" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !hasItemCode(t, rec, "polera-roja", "not_found") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestCotizacion_MetodoNoHabilitado(t *testing.T) {
	f := newFixture(t)
	body := `{
	  "items": [{"id": "polera-blanca", "quantity": 1}],
	  "shipping": {"method": "pickup"}
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "shipping_method_unavailable" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestCotizacion_CantidadInvalida(t *testing.T) {
	f := newFixture(t)
	body := `{
	  "items": [{"id": "polera-negra", "quantity": 0}],
	  "shipping": {"method": "delivery", "address": {"region": "RM", "comuna": "Ñuñoa"}}
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Error struct {
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got.Error.Fields["items[0].quantity"]; !ok {
		t.Fatalf("fields %#v", got.Error.Fields)
	}
}

func TestCotizacion_CampoDePrecio(t *testing.T) {
	f := newFixture(t)
	body := strings.Replace(quoteBody, `"id": "polera-negra"`, `"id": "polera-negra", "price": 1`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestCotizarYComprar(t *testing.T) {
	f := newFixture(t)
	cases := []struct {
		name   string
		items  []pricing.Line
		method string
		pickup bool
	}{
		{"despacho dos negras", []pricing.Line{{ProductID: "polera-negra", Quantity: 2}}, "delivery", false},
		{"retiro una blanca", []pricing.Line{{ProductID: "polera-blanca", Quantity: 1}}, "pickup", true},
		{"despacho una blanca", []pricing.Line{{ProductID: "polera-blanca", Quantity: 1}}, "delivery", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f.configureStore(t, true, "3990", tc.pickup)
			quote, err := f.svc.Quote(context.Background(), f.principal(false), order.QuoteInput{
				Items: tc.items, ShippingMethod: tc.method,
			})
			if err != nil {
				t.Fatal(err)
			}
			in := order.CreateInput{
				Items: tc.items, Customer: order.Customer{Email: "ana@example.com", Name: "Ana Rojas"},
				ShippingMethod: tc.method, ExpectedTotal: quote.Totals.Total,
			}
			if tc.method == "delivery" {
				in.Address = &order.Address{Line1: "Av. 1", Comuna: "Ñuñoa", Region: "RM"}
			}
			created, _, err := f.svc.Create(context.Background(), f.principal(false), in)
			if err != nil {
				t.Fatal(err)
			}
			if created.Totals != quote.Totals {
				t.Fatalf("pedido %+v cotización %+v", created.Totals, quote.Totals)
			}
		})
	}
}

func TestCotizacion_ElCatalogoCambioEntreMedio(t *testing.T) {
	f := newFixture(t)
	quote, err := f.svc.Quote(context.Background(), f.principal(false), order.QuoteInput{
		Items: []pricing.Line{{ProductID: "polera-negra", Quantity: 2}}, ShippingMethod: "delivery",
	})
	if err != nil {
		t.Fatal(err)
	}
	changed := negra()
	changed.Price = 15990
	f.sync(t, changed, blanca())
	_, _, err = f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", int64(quote.Totals.Total)))
	var changedErr *order.TotalChangedError
	if err == nil || !errors.As(err, &changedErr) {
		t.Fatalf("err %v", err)
	}
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE org_id = $1`, f.orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("se creó un pedido")
	}
}

func TestCotizacion_SinClave(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", "", quoteBody)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestCotizacion_ProductoDeOtraTienda(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	b.sync(t, negra())
	a.sync(t, blanca())
	rec := do(a.router(100), http.MethodPost, publicapi.Prefix+"/quotes", a.testKey, quoteBody)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "cart_invalid" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !hasItemCode(t, rec, "polera-negra", "not_found") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestCotizacion_LimiteSuperado(t *testing.T) {
	f := newFixture(t)
	h := f.routerWithLimits(100, 2)
	for i := 0; i < 2; i++ {
		rec := do(h, http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteBody)
		if rec.Code != http.StatusOK {
			t.Fatalf("petición %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	rec := do(h, http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteBody)
	if rec.Code != http.StatusTooManyRequests || codeOf(t, rec) != "rate_limited" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("falta Retry-After")
	}
}

func TestPedidoSinDescuento_DiscountTotalCero(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["subtotal"] != float64(25980) || got["discount_total"] != float64(0) || got["shipping_total"] != float64(3990) || got["total"] != float64(29970) {
		t.Fatalf("totales %#v", got)
	}
}

func TestDetalleDelTotalCambiado_TraeDiscountTotal(t *testing.T) {
	f := newFixture(t)
	body := strings.Replace(orderBody, `"expected_total": 29970`, `"expected_total": 25980`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusConflict || codeOf(t, rec) != "total_changed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Error struct {
			Preview struct {
				DiscountTotal int64 `json:"discount_total"`
			} `json:"preview"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Error.Preview.DiscountTotal != 0 {
		t.Fatalf("preview %#v", got.Error.Preview)
	}
}
