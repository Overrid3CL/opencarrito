package payment_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

func TestPagoAprobado_DePuntaAPunta(t *testing.T) {
	f := newFix(t)
	h := f.router()
	created := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody(), "")
	if created.Code != http.StatusCreated {
		t.Fatalf("pedido %d %s", created.Code, created.Body.String())
	}
	var orderBody map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &orderBody); err != nil {
		t.Fatal(err)
	}
	token, _ := orderBody["token"].(string)
	started := do(h, http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("fake", returnURL, 0), "")
	if started.Code != http.StatusCreated {
		t.Fatalf("pago %d %s", started.Code, started.Body.String())
	}
	var session struct {
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.Unmarshal(started.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	page, err := url.Parse(session.RedirectURL)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"result": {"approve"}}
	approved := do(h, http.MethodPost, page.Path, "", form.Encode(), "application/x-www-form-urlencoded")
	if approved.Code != http.StatusSeeOther {
		t.Fatalf("aprobar %d %s", approved.Code, approved.Body.String())
	}
	back, err := url.Parse(approved.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	returned := do(h, http.MethodGet, back.Path, "", "", "")
	if returned.Code != http.StatusSeeOther || !strings.Contains(returned.Header().Get("Location"), "opencarrito_order="+token) {
		t.Fatalf("retorno %d %s", returned.Code, returned.Header().Get("Location"))
	}
	got := do(h, http.MethodGet, publicapi.Prefix+"/orders/"+token, f.testKey, "", "")
	if got.Code != http.StatusOK {
		t.Fatalf("consulta %d %s", got.Code, got.Body.String())
	}
	var viewed map[string]any
	if err := json.Unmarshal(got.Body.Bytes(), &viewed); err != nil {
		t.Fatal(err)
	}
	if viewed["status"] != "paid" || viewed["last_payment_status"] != "paid" {
		t.Fatalf("pedido %#v", viewed)
	}
	_, _ = io.ReadAll(got.Body)
}
