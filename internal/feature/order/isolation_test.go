package order_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

func TestAislamiento_CatalogoDeOtraTienda(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	b.sync(t, negra())
	a.sync(t, blanca())
	rec := do(a.router(100), http.MethodPost, publicapi.Prefix+"/orders", a.testKey, orderBody)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "cart_invalid" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !hasItemCode(t, rec, "polera-negra", "not_found") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestTokenDeOtraTiendaDeOtroModoDesconocidoOMalFormado(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	created := do(a.router(100), http.MethodPost, publicapi.Prefix+"/orders", a.testKey, orderBody)
	if created.Code != http.StatusCreated {
		t.Fatalf("crear %d %s", created.Code, created.Body.String())
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	unknown, _, err := order.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	h := a.router(100)
	recs := []*httptest.ResponseRecorder{
		do(b.router(100), http.MethodGet, publicapi.Prefix+"/orders/"+body.Token, b.testKey, ""),
		do(h, http.MethodGet, publicapi.Prefix+"/orders/"+body.Token, a.liveKey, ""),
		do(h, http.MethodGet, publicapi.Prefix+"/orders/"+unknown, a.testKey, ""),
		do(h, http.MethodGet, publicapi.Prefix+"/orders/abc", a.testKey, ""),
	}
	first := errorCore(t, recs[0])
	for i, rec := range recs {
		if rec.Code != http.StatusNotFound {
			t.Fatalf("caso %d status %d body %s", i, rec.Code, rec.Body.String())
		}
		if errorCore(t, rec) != first {
			t.Fatalf("caso %d cuerpo %s distinto de %s", i, rec.Body.String(), first)
		}
	}
}

func errorCore(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v body %s", err, rec.Body.String())
	}
	return body.Error.Code + "\n" + body.Error.Message
}
