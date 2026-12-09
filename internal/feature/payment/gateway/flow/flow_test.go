package flow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

const (
	testAPIKey = "test-api-key"
	testSecret = "test-secret-key"
)

type flowServer struct {
	mu         sync.Mutex
	requests   int
	delay      time.Duration
	createCode int
	createBody string
	fetchCode  int
	fetchBody  string
	lastCreate url.Values
	srv        *httptest.Server
	secret     string
}

func newFlowServer(t *testing.T, secret string) *flowServer {
	t.Helper()
	f := &flowServer{secret: secret, createCode: http.StatusOK, fetchCode: http.StatusOK}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *flowServer) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests++
	delay := f.delay
	f.mu.Unlock()
	if delay > 0 {
		time.Sleep(delay)
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "form", http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	params := map[string]string{}
	for k := range r.Form {
		params[k] = r.Form.Get(k)
	}
	got := params["s"]
	delete(params, "s")
	want := sign(params, f.secret)
	path := r.URL.Path
	f.mu.Unlock()
	if got != want {
		http.Error(w, `{"code":401,"message":"bad signature"}`, http.StatusUnauthorized)
		return
	}
	switch path {
	case pathCreate:
		for _, key := range []string{"apiKey", "commerceOrder", "subject", "amount", "email", "urlConfirmation", "urlReturn"} {
			if params[key] == "" {
				http.Error(w, `{"code":400,"message":"missing"}`, http.StatusBadRequest)
				return
			}
		}
		f.mu.Lock()
		f.lastCreate = r.PostForm
		body, code := f.createBody, f.createCode
		f.mu.Unlock()
		writeFlow(w, code, body)
	case pathStatus:
		for _, key := range []string{"apiKey", "token"} {
			if params[key] == "" {
				http.Error(w, `{"code":400,"message":"missing"}`, http.StatusBadRequest)
				return
			}
		}
		f.mu.Lock()
		body, code := f.fetchBody, f.fetchCode
		f.mu.Unlock()
		writeFlow(w, code, body)
	default:
		http.NotFound(w, r)
	}
}

func writeFlow(w http.ResponseWriter, code int, body string) {
	if code == 0 {
		code = http.StatusOK
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = io.WriteString(w, body)
}

func (f *flowServer) gateway(live bool) *Gateway {
	opts := Options{HTTPClient: f.srv.Client()}
	if live {
		opts.BaseURLLive = f.srv.URL
		opts.BaseURLTest = "http://test-mode-should-not-be-called.invalid"
	} else {
		opts.BaseURLTest = f.srv.URL
		opts.BaseURLLive = "http://live-mode-should-not-be-called.invalid"
	}
	return New(opts)
}

func testConfig(live bool, apiKey, secret string) payment.GatewayConfig {
	return payment.GatewayConfig{
		Livemode:    live,
		Credentials: map[string]string{"api_key": apiKey, "secret_key": secret},
	}
}

func sampleInput() payment.CreateInput {
	return payment.CreateInput{
		PaymentID:     "pay-29970",
		Amount:        29970,
		Currency:      "CLP",
		Subject:       "Pedido 1 - Poleras",
		CustomerEmail: "ana@example.com",
		ReturnURL:     "https://tienda.example/volver",
		NotifyURL:     "https://tienda.example/aviso",
		ExpiresAt:     time.Now().Add(30 * time.Minute),
	}
}

func TestPagoDePrueba(t *testing.T) {
	sandbox := newFlowServer(t, "secret-prueba")
	sandbox.createBody = `{"url":"https://sandbox.flow.cl/pay","token":"tok-test","flowOrder":1}`
	live := newFlowServer(t, "secret-real")
	gw := New(Options{BaseURLTest: sandbox.srv.URL, BaseURLLive: live.srv.URL, HTTPClient: sandbox.srv.Client()})
	if _, err := gw.Create(context.Background(), testConfig(false, "api-prueba", "secret-prueba"), sampleInput()); err != nil {
		t.Fatal(err)
	}
	if sandbox.hits() != 1 || live.hits() != 0 {
		t.Fatalf("prueba=%d real=%d", sandbox.hits(), live.hits())
	}
	if sandbox.last().Get("apiKey") != "api-prueba" {
		t.Fatalf("apiKey = %s", sandbox.last().Get("apiKey"))
	}
}

func TestPagoReal(t *testing.T) {
	sandbox := newFlowServer(t, "secret-prueba")
	live := newFlowServer(t, "secret-real")
	live.createBody = `{"url":"https://www.flow.cl/pay","token":"tok-live","flowOrder":2}`
	gw := New(Options{
		BaseURLTest: sandbox.srv.URL,
		BaseURLLive: live.srv.URL,
		HTTPClient:  live.srv.Client(),
	})
	if _, err := gw.Create(context.Background(), testConfig(true, "api-real", "secret-real"), sampleInput()); err != nil {
		t.Fatal(err)
	}
	if live.hits() != 1 || sandbox.hits() != 0 {
		t.Fatalf("real=%d prueba=%d", live.hits(), sandbox.hits())
	}
	if live.last().Get("apiKey") != "api-real" {
		t.Fatalf("apiKey = %s", live.last().Get("apiKey"))
	}
}

func (f *flowServer) hits() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests
}

func (f *flowServer) last() url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastCreate
}

func TestCobroCreado(t *testing.T) {
	srv := newFlowServer(t, testSecret)
	srv.createBody = `{"url":"https://sandbox.flow.cl/app/web/pay.php","token":"tok en","flowOrder":9}`
	res, err := srv.gateway(false).Create(context.Background(), testConfig(false, testAPIKey, testSecret), sampleInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.ProviderRef == "" || res.RedirectURL == "" {
		t.Fatalf("resultado %+v", res)
	}
	if res.ProviderRef != "tok en" || res.RedirectURL != "https://sandbox.flow.cl/app/web/pay.php?token=tok+en" {
		t.Fatalf("redirect %+v", res)
	}
	got := srv.last()
	if got.Get("amount") != "29970" || got.Get("commerceOrder") != "pay-29970" {
		t.Fatalf("petición amount=%s order=%s", got.Get("amount"), got.Get("commerceOrder"))
	}
	if got.Get("s") == "" {
		t.Fatal("falta la firma")
	}
}

func TestFlowRechazaLaCreacion(t *testing.T) {
	srv := newFlowServer(t, testSecret)
	srv.createCode = http.StatusBadRequest
	srv.createBody = `{"code":401,"message":"` + testSecret + ` firma ` + sign(map[string]string{"a": "b"}, testSecret) + `"}`
	_, err := srv.gateway(false).Create(context.Background(), testConfig(false, testAPIKey, testSecret), sampleInput())
	if err == nil || !strings.Contains(err.Error(), "code=401") {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(err.Error(), testSecret) || strings.Contains(err.Error(), testAPIKey) || strings.Contains(err.Error(), "firma") {
		t.Fatalf("el error filtra datos: %v", err)
	}
}

func TestMontoReportado(t *testing.T) {
	srv := newFlowServer(t, testSecret)
	srv.fetchBody = `{
		"flowOrder": 77,
		"status": 2,
		"amount": 29970,
		"currency": "CLP",
		"payer": "ana@example.com",
		"paymentData": {"media": "webpay", "fee": 10}
	}`
	st, err := srv.gateway(false).Fetch(context.Background(), testConfig(false, testAPIKey, testSecret), "tok-1")
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != payment.ProviderPaid || st.Amount != 29970 || st.Currency != "CLP" {
		t.Fatalf("estado %+v", st)
	}
	if st.PaidAt != nil {
		t.Fatal("PaidAt no debe salir de Flow")
	}
	raw, _ := json.Marshal(st.Detail)
	if strings.Contains(string(raw), "ana@example.com") || strings.Contains(string(raw), "payer") || strings.Contains(string(raw), "fee") {
		t.Fatalf("Detail filtra datos: %s", raw)
	}
	if st.Detail["media"] != "webpay" || st.Detail["flow_order"] != int64(77) {
		t.Fatalf("Detail = %#v", st.Detail)
	}
}

func TestRespuestaQueNoEsJSON(t *testing.T) {
	srv := newFlowServer(t, testSecret)
	srv.createBody = "<html>no es json</html>"
	_, err := srv.gateway(false).Create(context.Background(), testConfig(false, testAPIKey, testSecret), sampleInput())
	if err == nil || !strings.Contains(err.Error(), "invalid response") {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(err.Error(), "html") || strings.Contains(err.Error(), testSecret) {
		t.Fatalf("el error incluye el cuerpo: %v", err)
	}
}

func TestTiempoAgotado(t *testing.T) {
	srv := newFlowServer(t, testSecret)
	srv.delay = 200 * time.Millisecond
	srv.createBody = `{"url":"https://sandbox.flow.cl/pay","token":"tok","flowOrder":1}`
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	_, err := srv.gateway(false).Create(ctx, testConfig(false, testAPIKey, testSecret), sampleInput())
	if err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("err = %v", err)
	}
	if srv.hits() != 1 {
		t.Fatalf("reintentos: %d peticiones", srv.hits())
	}
}

func TestCredencialesNoAparecenEnElErrorNiEnDetail(t *testing.T) {
	srv := newFlowServer(t, testSecret)
	srv.fetchCode = http.StatusUnauthorized
	signature := sign(map[string]string{"apiKey": testAPIKey, "token": "tok"}, testSecret)
	srv.fetchBody = `{"code":401,"message":"` + testSecret + " " + testAPIKey + " " + signature + `"}`
	_, err := srv.gateway(false).Fetch(context.Background(), testConfig(false, testAPIKey, testSecret), "tok")
	if err == nil {
		t.Fatal("esperaba error")
	}
	msg := err.Error()
	for _, leak := range []string{testSecret, testAPIKey, signature} {
		if strings.Contains(msg, leak) {
			t.Fatalf("el error contiene %q: %s", leak, msg)
		}
	}
}

func TestDatoSinFuente(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "docs", "pasarelas", "flow.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(doc)
	re := regexp.MustCompile(`"(https://[^"\\]+|/payment/[^"\\]*)"`)
	hits := 0
	err = filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			hits++
			if !strings.Contains(text, m[1]) {
				t.Errorf("%s usa %q y no está en docs/pasarelas/flow.md", path, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if hits == 0 {
		t.Fatal("el adaptador no tiene rutas ni URL de Flow")
	}
}

func TestLiveReadyBloqueado(t *testing.T) {
	if New(Options{}).LiveReady() {
		t.Fatal("Flow no debe declararse listo para cobros reales")
	}
}
