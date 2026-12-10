package payment_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment/gateway/flow"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
)

// flowDouble imita los dos servicios que usa el adaptador y comprueba la firma.
type flowDouble struct {
	mu      sync.Mutex
	secret  string
	hits    int
	fetches int
	status  int
	ret     string
	srv     *httptest.Server
}

func newFlowDouble(t *testing.T, secret string) *flowDouble {
	t.Helper()
	d := &flowDouble{secret: secret, status: 1}
	d.srv = httptest.NewServer(http.HandlerFunc(d.serve))
	t.Cleanup(d.srv.Close)
	return d
}

func (d *flowDouble) serve(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "form", http.StatusBadRequest)
		return
	}
	params := map[string]string{}
	for k := range r.Form {
		if k == "s" {
			continue
		}
		params[k] = r.Form.Get(k)
	}
	if r.Form.Get("s") != flowSign(params, d.secret) {
		http.Error(w, `{"code":401,"message":"firma"}`, http.StatusUnauthorized)
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	switch r.URL.Path {
	case "/payment/create":
		d.hits++
		d.ret = params["urlReturn"]
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"url":"`+d.srv.URL+`/pay","token":"tok-pedido","flowOrder":15}`)
	case "/payment/getStatus":
		d.fetches++
		status := d.status
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"flowOrder":15,"commerceOrder":"`+params["token"]+`","status":`+itoa(status)+`,"subject":"Pedido","currency":"CLP","amount":29970,"payer":"ana@example.com","paymentData":{"media":"webpay"}}`)
	default:
		http.NotFound(w, r)
	}
}

func itoa(n int) string {
	return string(rune('0' + n))
}

func flowSign(params map[string]string, secret string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	mac := hmac.New(sha256.New, []byte(secret))
	for _, k := range keys {
		_, _ = mac.Write([]byte(k + params[k]))
	}
	return hex.EncodeToString(mac.Sum(nil))
}

func (d *flowDouble) markPaid() {
	d.mu.Lock()
	d.status = 2
	d.mu.Unlock()
}

func (d *flowDouble) fetchCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.fetches
}

func (d *flowDouble) returnPath() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	u, err := url.Parse(d.ret)
	if err != nil {
		return ""
	}
	return u.RequestURI()
}

type flowFix struct {
	*fix
	creds *payment.CredentialStore
	gw    *flow.Gateway
	fake  *flowDouble
}

func newFlowFix(t *testing.T) *flowFix {
	t.Helper()
	base := newFix(t)
	fake := newFlowDouble(t, "secret-de-prueba")
	box, err := secretbox.New(bytes.Repeat([]byte{3}, 32))
	if err != nil {
		t.Fatal(err)
	}
	creds := payment.NewCredentialStore(base.db, box)
	gw := flow.New(flow.Options{BaseURLTest: fake.srv.URL, BaseURLLive: "http://127.0.0.1:1", HTTPClient: fake.srv.Client()})
	if err := base.reg.Register(payment.Registration{Gateway: gw, Config: creds.StoredConfig(flow.ID)}); err != nil {
		t.Fatal(err)
	}
	creds.SetRegistry(base.reg)
	return &flowFix{fix: base, creds: creds, gw: gw, fake: fake}
}

func (f *flowFix) enableTest(t *testing.T) {
	t.Helper()
	sc := scope.Scope{OrgID: f.orgID, UserID: f.userID}
	err := f.creds.Save(context.Background(), sc, flow.ID, false, map[string]string{
		"api_key": "api-de-prueba", "secret_key": "secret-de-prueba",
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.creds.SetEnabled(context.Background(), sc, flow.ID, false, true); err != nil {
		t.Fatal(err)
	}
}

func TestPedidoPagadoConFlow(t *testing.T) {
	f := newFlowFix(t)
	f.enableTest(t)
	h := f.router()
	listed := do(h, http.MethodGet, publicapi.Prefix+"/config", f.testKey, "", "")
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), `"id":"flow"`) {
		t.Fatalf("config %d %s", listed.Code, listed.Body.String())
	}
	created := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody(), "")
	if created.Code != http.StatusCreated {
		t.Fatalf("pedido %d %s", created.Code, created.Body.String())
	}
	var orderBody map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &orderBody); err != nil {
		t.Fatal(err)
	}
	token, _ := orderBody["token"].(string)
	started := do(h, http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("flow", returnURL, 0), "")
	if started.Code != http.StatusCreated {
		t.Fatalf("pago %d %s", started.Code, started.Body.String())
	}
	f.fake.markPaid()
	path := f.fake.returnPath()
	if path == "" {
		t.Fatal("Flow no recibió urlReturn")
	}
	returned := do(h, http.MethodPost, path, "", "token=tok-pedido", "application/x-www-form-urlencoded")
	if returned.Code != http.StatusSeeOther {
		t.Fatalf("retorno %d %s", returned.Code, returned.Body.String())
	}
	got := do(h, http.MethodGet, publicapi.Prefix+"/orders/"+token, f.testKey, "", "")
	var viewed map[string]any
	if err := json.Unmarshal(got.Body.Bytes(), &viewed); err != nil {
		t.Fatal(err)
	}
	if viewed["status"] != "paid" || viewed["last_payment_status"] != "paid" {
		t.Fatalf("pedido %#v", viewed)
	}
}

func TestDeshabilitarConUnPagoEnCurso(t *testing.T) {
	f := newFlowFix(t)
	f.enableTest(t)
	h := f.router()
	first := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody(), "")
	if first.Code != http.StatusCreated {
		t.Fatalf("pedido %d %s", first.Code, first.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(first.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	token, _ := created["token"].(string)
	started := do(h, http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("flow", returnURL, 0), "")
	if started.Code != http.StatusCreated {
		t.Fatalf("pago %d %s", started.Code, started.Body.String())
	}
	var session struct {
		PaymentID string `json:"payment_id"`
	}
	if err := json.Unmarshal(started.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if err := f.creds.SetEnabled(context.Background(), scope.Scope{OrgID: f.orgID, UserID: f.userID}, flow.ID, false, false); err != nil {
		t.Fatal(err)
	}
	second := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody(), "")
	if second.Code != http.StatusCreated {
		t.Fatalf("segundo pedido %d %s", second.Code, second.Body.String())
	}
	var other map[string]any
	if err := json.Unmarshal(second.Body.Bytes(), &other); err != nil {
		t.Fatal(err)
	}
	otherToken, _ := other["token"].(string)
	blocked := do(h, http.MethodPost, publicapi.Prefix+"/orders/"+otherToken+"/payments", f.testKey, payBody("flow", returnURL, 0), "")
	if blocked.Code == http.StatusCreated || !strings.Contains(blocked.Body.String(), "gateway_unavailable") {
		t.Fatalf("un pago nuevo no debió crearse: %d %s", blocked.Code, blocked.Body.String())
	}
	before := f.fake.fetchCount()
	f.fake.markPaid()
	if err := f.pay.Reconcile(context.Background(), session.PaymentID, payment.SourceReturn); err != nil {
		t.Fatal(err)
	}
	if f.fake.fetchCount() <= before {
		t.Fatal("la reconciliación no consultó a Flow")
	}
	status, _ := f.paymentStatus(t, session.PaymentID)
	if status != "paid" {
		t.Fatalf("el pago en curso quedó %s", status)
	}
}

func TestEstadoDesconocidoNoCambiaElPago(t *testing.T) {
	f := newFlowFix(t)
	f.enableTest(t)
	h := f.router()
	created := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody(), "")
	if created.Code != http.StatusCreated {
		t.Fatalf("pedido %d %s", created.Code, created.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	token, _ := body["token"].(string)
	started := do(h, http.MethodPost, publicapi.Prefix+"/orders/"+token+"/payments", f.testKey, payBody("flow", returnURL, 0), "")
	if started.Code != http.StatusCreated {
		t.Fatalf("pago %d %s", started.Code, started.Body.String())
	}
	var session struct {
		PaymentID string `json:"payment_id"`
	}
	if err := json.Unmarshal(started.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	f.fake.mu.Lock()
	f.fake.status = 9
	f.fake.mu.Unlock()
	if err := f.pay.Reconcile(context.Background(), session.PaymentID, payment.SourceReturn); err == nil {
		t.Fatal("un estado desconocido no devolvió error")
	}
	status, _ := f.paymentStatus(t, session.PaymentID)
	if status != "pending" {
		t.Fatalf("el pago cambió a %s", status)
	}
}
