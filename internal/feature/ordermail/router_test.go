package ordermail_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

func TestRouter_PagarDejaDosMensajes(t *testing.T) {
	e := newEnv(t, "ventas@polerasnunoa.cl")
	id := e.payThroughRouter(t, "ana@example.com", false)
	keys := e.keys(t, id)
	want := []string{"order:" + id + ":paid:buyer", "order:" + id + ":paid:merchant"}
	if len(keys) != 2 || keys[0] != want[0] || keys[1] != want[1] {
		t.Fatalf("claves %v, want %v", keys, want)
	}
}

func TestRouter_PedidoMarcadoParaRevision(t *testing.T) {
	e := newEnv(t, "ventas@polerasnunoa.cl")
	id := e.payThroughRouter(t, "otra@example.com", true)
	if n := e.count(t, id); n != 0 {
		t.Fatalf("se encolaron %d correos", n)
	}
	var review bool
	var reason, status string
	err := e.db.QueryRow(`SELECT status, needs_review, review_reason FROM orders WHERE id = $1 AND org_id = $2`, id, e.orgID).
		Scan(&status, &review, &reason)
	if err != nil {
		t.Fatal(err)
	}
	if status == "paid" || !review || reason != payment.ReasonAmountMismatch {
		t.Fatalf("status %s review %v reason %s", status, review, reason)
	}
}

func (e *env) payThroughRouter(t *testing.T, email string, mismatch bool) string {
	t.Helper()
	created := do(e.router, http.MethodPost, publicapi.Prefix+"/orders", e.testKey, orderJSON(email), "")
	if created.Code != http.StatusCreated {
		t.Fatalf("pedido %d %s", created.Code, created.Body.String())
	}
	var orderBody struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &orderBody); err != nil {
		t.Fatal(err)
	}
	started := do(e.router, http.MethodPost, publicapi.Prefix+"/orders/"+orderBody.Token+"/payments", e.testKey,
		`{"gateway":"fake","return_url":"`+returnURL+`"}`, "")
	if started.Code != http.StatusCreated {
		t.Fatalf("pago %d %s", started.Code, started.Body.String())
	}
	var session struct {
		PaymentID   string `json:"payment_id"`
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.Unmarshal(started.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if mismatch {
		e.gw.SetState(session.PaymentID, payment.ProviderState{
			Status: payment.ProviderPaid, Amount: amount.Minor(1000), Currency: "CLP",
		})
		returned := do(e.router, http.MethodGet, publicapi.Prefix+"/orders/"+orderBody.Token+"/payments/"+session.PaymentID+"/return", "", "", "")
		if returned.Code != http.StatusSeeOther {
			t.Fatalf("retorno %d %s", returned.Code, returned.Body.String())
		}
	} else {
		page, err := url.Parse(session.RedirectURL)
		if err != nil {
			t.Fatal(err)
		}
		approved := do(e.router, http.MethodPost, page.Path, "", "result=approve", "application/x-www-form-urlencoded")
		if approved.Code != http.StatusSeeOther {
			t.Fatalf("aprobar %d %s", approved.Code, approved.Body.String())
		}
		back, err := url.Parse(approved.Header().Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		returned := do(e.router, http.MethodGet, back.Path, "", "", "")
		if returned.Code != http.StatusSeeOther {
			t.Fatalf("retorno %d %s", returned.Code, returned.Body.String())
		}
	}
	var id string
	if err := e.db.QueryRow(`SELECT id FROM orders WHERE org_id = $1 AND customer_email = $2`, e.orgID, email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
