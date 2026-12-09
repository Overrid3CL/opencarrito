package payment_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

func TestHandler_PagoCreado(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("fake", returnURL, 29970), "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		PaymentID   string `json:"payment_id"`
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.PaymentID == "" || !strings.Contains(body.RedirectURL, "/api/dev/fake-gateway/") {
		t.Fatalf("cuerpo %s", rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("cache %q", rec.Header().Get("Cache-Control"))
	}
}

func TestHandler_PasarelaNoHabilitada(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("noexiste", returnURL, 0), "")
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "gateway_unavailable" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestHandler_ClaveRealEnDesarrollo(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, true)
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.liveKey, payBody("fake", returnURL, 0), "")
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "gateway_unavailable" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestHandler_URLDeRetornoDeOtroSitio(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("fake", "https://sitio-ajeno.cl/gracias", 0), "")
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "return_url_not_allowed" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if f.countPayments(t, o.ID) != 0 {
		t.Fatal("se creó un pago")
	}
}

func TestHandler_URLDeRetornoInvalida(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	for _, raw := range []string{"javascript:alert(1)", "/gracias"} {
		rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("fake", raw, 0), "")
		if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "validation_failed" || errorFields(t, rec)["return_url"] == "" {
			t.Fatalf("%s %d %s", raw, rec.Code, rec.Body.String())
		}
	}
}

func TestHandler_PedidoYaPagadoOVencido(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	tx, err := f.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := f.orders.MarkPaid(context.Background(), tx, f.orgID, o.ID, o.CreatedAt); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("fake", returnURL, 0), "")
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "order_not_payable" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestHandler_OtraPasarelaConUnPagoAbierto(t *testing.T) {
	f := newFix(t)
	otra := echoGateway{id: "otra", state: payment.ProviderState{Status: payment.ProviderPending, Amount: 29970, Currency: "CLP"}}
	if err := f.reg.Register(payment.Registration{Gateway: otra, Config: otra}); err != nil {
		t.Fatal(err)
	}
	_, token := f.placeOrder(t, false)
	f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("otra", returnURL, 0), "")
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "payment_in_progress" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestHandler_LaPasarelaNoResponde(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	f.gw.FailNextCreate(errors.New("caída"))
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("fake", returnURL, 0), "")
	if rec.Code != http.StatusBadGateway || errorCode(t, rec) != "gateway_error" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestHandler_CuerpoIlegible(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	rec := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, "{", "")
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "validation_failed" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestElCuerpoMiente(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	rec := do(f.router(), http.MethodPost, "/api/hooks/fake/"+p.ID, "", "status=paid", "application/x-www-form-urlencoded")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"received":true}` {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	status, _ := f.paymentStatus(t, p.ID)
	if status != payment.StatusPending {
		t.Fatalf("pago %s", status)
	}
}

func TestNotificacionRepetida(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	for range 3 {
		rec := do(f.router(), http.MethodPost, "/api/hooks/fake/"+p.ID, "", "", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	}
	orderStatus, _, _, _ := f.orderState(t, o.ID)
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM payment_events WHERE payment_id = $1 AND to_status = 'paid'`, p.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if orderStatus != "paid" || n != 1 {
		t.Fatalf("pedido %s eventos %d", orderStatus, n)
	}
}

func TestPagoDesconocido(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	missing := do(f.router(), http.MethodPost, "/api/hooks/fake/00000000-0000-0000-0000-000000000000", "", "", "")
	other := do(f.router(), http.MethodPost, "/api/hooks/flow/"+p.ID, "", "", "")
	if missing.Code != http.StatusNotFound || errorCode(t, missing) != "not_found" {
		t.Fatalf("missing %d %s", missing.Code, missing.Body.String())
	}
	if other.Code != http.StatusNotFound || errorCode(t, other) != "not_found" {
		t.Fatalf("otra pasarela %d %s", other.Code, other.Body.String())
	}
}

func TestLaPasarelaNoRespondeDuranteLaNotificacion(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.FailFetch(errors.New("caída"))
	rec := do(f.router(), http.MethodPost, "/api/hooks/fake/"+p.ID, "", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var status string
	var checked interface{ Scan(dest ...any) error }
	_ = checked
	var last interface{}
	err := f.db.QueryRow(`SELECT status, last_checked_at IS NOT NULL FROM payments WHERE id = $1`, p.ID).Scan(&status, &last)
	if err != nil {
		t.Fatal(err)
	}
	seen, _ := last.(bool)
	if status != payment.StatusPending || !seen {
		t.Fatalf("status %s revisado %v", status, last)
	}
}

func TestRetornoDespuesDePagar(t *testing.T) {
	f := newFix(t)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		o, token := f.placeOrder(t, false)
		p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnRef})
		f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
		rec := do(f.router(), method, publicapi.Prefix+"/orders/"+token+"/payments/"+p.ID+"/return", "", "status=paid", "application/x-www-form-urlencoded")
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("%s %d %s", method, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Location") != merchantOK+token {
			t.Fatalf("%s location %s", method, rec.Header().Get("Location"))
		}
		if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Fatalf("headers cache %q referrer %q", rec.Header().Get("Cache-Control"), rec.Header().Get("Referrer-Policy"))
		}
		orderStatus, _, _, _ := f.orderState(t, o.ID)
		if orderStatus != "paid" {
			t.Fatalf("%s pedido %s", method, orderStatus)
		}
	}
}

func TestPagoDeOtroPedido(t *testing.T) {
	f := newFix(t)
	_, tokenA := f.placeOrder(t, false)
	_, tokenB := f.placeOrder(t, false)
	payA, _ := f.start(t, tokenA, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	rec := do(f.router(), http.MethodGet, publicapi.Prefix+"/orders/"+tokenB+"/payments/"+payA.ID+"/return", "", "", "")
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestModoDePruebaFueraDeProduccion(t *testing.T) {
	f := newFix(t)
	rec := do(f.router(), http.MethodGet, publicapi.Prefix+"/config", f.testKey, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Gateways []struct {
			ID    string `json:"id"`
			Label string `json:"label"`
		} `json:"gateways"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Gateways) != 1 || body.Gateways[0].ID != "fake" || body.Gateways[0].Label != "Pago de prueba" {
		t.Fatalf("gateways %#v", body.Gateways)
	}
}

func TestModoReal(t *testing.T) {
	f := newFix(t)
	rec := do(f.router(), http.MethodGet, publicapi.Prefix+"/config", f.liveKey, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Gateways []struct {
			ID string `json:"id"`
		} `json:"gateways"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, g := range body.Gateways {
		if g.ID == "fake" {
			t.Fatal("la clave real lista fake")
		}
	}
}

func TestRepeticionConLaMismaPasarela_HTTP(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	first := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("fake", returnURL, 0), "")
	second := do(f.router(), http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("fake", returnURL, 0), "")
	if first.Code != http.StatusCreated || second.Code != http.StatusOK {
		t.Fatalf("first %d second %d %s", first.Code, second.Code, second.Body.String())
	}
	if first.Body.String() == "" || first.Body.String() != second.Body.String() {
		t.Fatalf("cuerpos\n%s\n%s", first.Body.String(), second.Body.String())
	}
}
