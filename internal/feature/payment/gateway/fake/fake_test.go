package fake

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/go-chi/chi/v5"
)

func TestAprobar(t *testing.T) {
	g := New("http://localhost:8080")
	res, err := g.Create(context.Background(), payment.GatewayConfig{}, payment.CreateInput{
		PaymentID: "pay-1", OrderNumber: 12, Amount: 29970, Currency: "CLP",
		ReturnURL: "http://localhost:8080/api/public/v1/orders/tok/payments/pay-1/return",
	})
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	g.Mount(r)
	req := httptest.NewRequest(http.MethodGet, "/api/dev/fake-gateway/pay-1", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "Pago de prueba") || !strings.Contains(body, "Pedido 12") || !strings.Contains(body, amount.Minor(29970).Format()) {
		t.Fatalf("página %d %s", rec.Code, body)
	}
	form := url.Values{"result": {"approve"}}
	post := httptest.NewRequest(http.MethodPost, "/api/dev/fake-gateway/pay-1", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	posted := httptest.NewRecorder()
	r.ServeHTTP(posted, post)
	if posted.Code != http.StatusSeeOther || posted.Header().Get("Location") != res.RedirectURL[len("http://localhost:8080"):] && posted.Header().Get("Location") != "http://localhost:8080/api/public/v1/orders/tok/payments/pay-1/return" {
		t.Fatalf("redirect %d %s", posted.Code, posted.Header().Get("Location"))
	}
	st, err := g.Fetch(context.Background(), payment.GatewayConfig{}, "pay-1")
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != payment.ProviderPaid || st.Amount != 29970 || st.Currency != "CLP" {
		t.Fatalf("estado %#v", st)
	}
}

func TestRechazarYCancelar(t *testing.T) {
	g := New("http://localhost:8080")
	r := chi.NewRouter()
	g.Mount(r)
	for _, tc := range []struct {
		ref, result string
		want        payment.ProviderStatus
	}{
		{"pay-r", "reject", payment.ProviderFailed},
		{"pay-c", "cancel", payment.ProviderCancelled},
	} {
		if _, err := g.Create(context.Background(), payment.GatewayConfig{}, payment.CreateInput{
			PaymentID: tc.ref, Amount: 1000, Currency: "CLP", ReturnURL: "http://localhost/back",
		}); err != nil {
			t.Fatal(err)
		}
		form := url.Values{"result": {tc.result}}
		req := httptest.NewRequest(http.MethodPost, "/api/dev/fake-gateway/"+tc.ref, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("%s %d", tc.result, rec.Code)
		}
		st, err := g.Fetch(context.Background(), payment.GatewayConfig{}, tc.ref)
		if err != nil {
			t.Fatal(err)
		}
		if st.Status != tc.want {
			t.Fatalf("%s estado %s", tc.result, st.Status)
		}
	}
}

func TestAntesDeElegir(t *testing.T) {
	g := New("http://localhost:8080")
	if _, err := g.Create(context.Background(), payment.GatewayConfig{}, payment.CreateInput{PaymentID: "pay-1", Amount: 29970, Currency: "CLP"}); err != nil {
		t.Fatal(err)
	}
	st, err := g.Fetch(context.Background(), payment.GatewayConfig{}, "pay-1")
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != payment.ProviderPending {
		t.Fatalf("estado %s", st.Status)
	}
}

func TestCobroInexistente(t *testing.T) {
	g := New("http://localhost:8080")
	r := chi.NewRouter()
	g.Mount(r)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/dev/fake-gateway/no-esta", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	_, _ = io.ReadAll(rec.Body)
}

func TestMontoDistinto(t *testing.T) {
	g := New("http://localhost:8080")
	if _, err := g.Create(context.Background(), payment.GatewayConfig{}, payment.CreateInput{PaymentID: "pay-1", Amount: 29970, Currency: "CLP"}); err != nil {
		t.Fatal(err)
	}
	g.SetState("pay-1", payment.ProviderState{Status: payment.ProviderPaid, Amount: 1000, Currency: "CLP"})
	st, err := g.Fetch(context.Background(), payment.GatewayConfig{}, "pay-1")
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != payment.ProviderPaid || st.Amount != 1000 {
		t.Fatalf("estado %#v", st)
	}
}

func TestClaveRealEnDesarrollo(t *testing.T) {
	g := New("http://localhost:8080")
	_, enabled, err := g.GatewayConfig(context.Background(), "org", true)
	if err != nil {
		t.Fatal(err)
	}
	if enabled {
		t.Fatal("fake está habilitada con la clave real")
	}
	_, testEnabled, err := g.GatewayConfig(context.Background(), "org", false)
	if err != nil || !testEnabled {
		t.Fatalf("modo prueba enabled=%v err=%v", testEnabled, err)
	}
}

func TestFailNextCreate(t *testing.T) {
	g := New("http://localhost:8080")
	g.FailNextCreate(errors.New("caída"))
	if _, err := g.Create(context.Background(), payment.GatewayConfig{}, payment.CreateInput{PaymentID: "x"}); err == nil {
		t.Fatal("no falló")
	}
	if _, err := g.Create(context.Background(), payment.GatewayConfig{}, payment.CreateInput{PaymentID: "y", Amount: 1, Currency: "CLP"}); err != nil {
		t.Fatal(err)
	}
}
