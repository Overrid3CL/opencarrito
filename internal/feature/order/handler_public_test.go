package order_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/go-chi/chi/v5"
)

func TestPedidoValido_JSONCompleto(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	f.svc.SetClock(func() time.Time { return now })
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("cache %q", rec.Header().Get("Cache-Control"))
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"currency": "CLP", "subtotal": float64(25980), "discount_total": float64(0),
		"shipping_total": float64(3990), "total": float64(29970), "tax_included": float64(4785),
		"number": float64(1), "status": "pending_payment", "livemode": false,
		"shipping_method": "delivery",
		"created_at":      now.Format(time.RFC3339),
		"expires_at":      now.Add(order.TTL).Format(time.RFC3339),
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
	token, _ := got["token"].(string)
	if len(token) != 43 {
		t.Fatalf("token %q", token)
	}
	for _, absent := range []string{"paid_at", "last_payment_status", "needs_review", "review_reason"} {
		if _, ok := got[absent]; ok {
			t.Fatalf("sobra %s", absent)
		}
	}

	gotRec := do(f.router(100), http.MethodGet, publicapi.Prefix+"/orders/"+token, f.testKey, "")
	if gotRec.Code != http.StatusOK {
		t.Fatalf("get %d %s", gotRec.Code, gotRec.Body.String())
	}
	var viewed map[string]any
	if err := json.Unmarshal(gotRec.Body.Bytes(), &viewed); err != nil {
		t.Fatal(err)
	}
	if _, ok := viewed["token"]; ok {
		t.Fatal("GET incluye token")
	}
	if viewed["total"] != float64(29970) || viewed["number"] != float64(1) {
		t.Fatalf("consulta %#v", viewed)
	}
}

func TestContrato_CamposObligatorios(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"currency", "subtotal", "discount_total", "shipping_total", "total", "tax_included", "number", "status", "livemode", "items", "shipping_method", "created_at", "expires_at", "token"} {
		if _, ok := created[key]; !ok {
			t.Fatalf("falta %s en %s", key, rec.Body.String())
		}
	}
	item := created["items"].([]any)[0].(map[string]any)
	for _, key := range []string{"id", "name", "unit_price", "quantity", "total"} {
		if _, ok := item[key]; !ok {
			t.Fatalf("la línea no tiene %s", key)
		}
	}
	token := created["token"].(string)
	got := do(f.router(100), http.MethodGet, publicapi.Prefix+"/orders/"+token, f.testKey, "")
	var viewed map[string]any
	if err := json.Unmarshal(got.Body.Bytes(), &viewed); err != nil {
		t.Fatal(err)
	}
	if _, ok := viewed["token"]; ok {
		t.Fatal("GET tiene token")
	}
	for _, key := range []string{"currency", "subtotal", "discount_total", "shipping_total", "total", "tax_included", "number", "status", "livemode", "items", "shipping_method", "created_at", "expires_at"} {
		if _, ok := viewed[key]; !ok {
			t.Fatalf("GET no tiene %s", key)
		}
	}
}

func TestElClienteIntentaEnviarUnPrecio(t *testing.T) {
	f := newFixture(t)
	body := strings.Replace(orderBody, `"id": "polera-negra"`, `"id": "polera-negra", "price": 1`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE org_id = $1`, f.orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("se crearon %d pedidos", n)
	}
}

func TestConfirmacionDelTotal_TotalDistinto_JSON(t *testing.T) {
	f := newFixture(t)
	body := strings.Replace(orderBody, `"expected_total": 29970`, `"expected_total": 25980`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusConflict || codeOf(t, rec) != "total_changed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Error struct {
			Preview struct {
				Subtotal      int64 `json:"subtotal"`
				ShippingTotal int64 `json:"shipping_total"`
				Total         int64 `json:"total"`
				TaxIncluded   int64 `json:"tax_included"`
				Items         []any `json:"items"`
			} `json:"preview"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	p := got.Error.Preview
	if p.Subtotal != 25980 || p.ShippingTotal != 3990 || p.Total != 29970 || p.TaxIncluded != 4785 || len(p.Items) != 1 {
		t.Fatalf("preview %+v", p)
	}
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE org_id = $1`, f.orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("se creó un pedido")
	}
}

func TestValidacionDelCarrito_JSON(t *testing.T) {
	f := newFixture(t)
	body := `{
	  "items": [{"id": "polera-roja", "quantity": 1}, {"id": "polera-negra", "quantity": 6}],
	  "customer": {"email": "ana@example.com", "name": "Ana Rojas"},
	  "shipping": {"method": "delivery", "address": {"line1": "Av. 1", "comuna": "Ñuñoa", "region": "RM"}},
	  "expected_total": 1
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "cart_invalid" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Error struct {
			Items []struct {
				ID          string `json:"id"`
				Code        string `json:"code"`
				MaxQuantity int    `json:"max_quantity"`
			} `json:"items"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	items := got.Error.Items
	if len(items) != 2 || items[0].ID != "polera-roja" || items[0].Code != "not_found" || items[0].MaxQuantity != 0 ||
		items[1].ID != "polera-negra" || items[1].Code != "max_quantity_exceeded" || items[1].MaxQuantity != 5 {
		t.Fatalf("items %+v body %s", items, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"max_quantity":0`) || strings.Contains(rec.Body.String(), `"max_quantity": 0`) {
		t.Fatal("not_found no debe traer max_quantity")
	}
}

func TestMetodoDeEntrega_RetiroDeshabilitado_JSON(t *testing.T) {
	f := newFixture(t)
	body := strings.Replace(orderBody, `"method": "delivery"`, `"method": "pickup"`, 1)
	body = strings.Replace(body, `"expected_total": 29970`, `"expected_total": 25980`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "shipping_method_unavailable" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestConsulta_NoEncontrado(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodGet, publicapi.Prefix+"/orders/abc", f.testKey, "")
	if rec.Code != http.StatusNotFound || codeOf(t, rec) != "not_found" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("cache %q", rec.Header().Get("Cache-Control"))
	}
}

func TestMarcaDeRevision_NoSaleEnLaAPI(t *testing.T) {
	f := newFixture(t)
	got, token, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	tx := begin(t, f.db)
	if err := f.svc.FlagForReview(context.Background(), tx, f.orgID, got.ID, "amount_mismatch"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	rec := do(f.router(100), http.MethodGet, publicapi.Prefix+"/orders/"+token, f.testKey, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "needs_review") || strings.Contains(rec.Body.String(), "review_reason") || strings.Contains(rec.Body.String(), "amount_mismatch") {
		t.Fatalf("la respuesta expone la revisión: %s", rec.Body.String())
	}
}

func TestLimite_DemasiadosPedidos(t *testing.T) {
	f := newFixture(t)
	h := f.router(2)
	for i := 1; i <= 2; i++ {
		rec := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody)
		if rec.Code != http.StatusCreated {
			t.Fatalf("petición %d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	rec := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody)
	if rec.Code != http.StatusTooManyRequests || codeOf(t, rec) != "rate_limited" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

type failingStatus struct{}

func (failingStatus) LastStatus(context.Context, string, string) (string, bool, error) {
	return "", false, errors.New("db down")
}

func TestErrorInternoRegistraLaRutaSinElToken(t *testing.T) {
	token, _, err := order.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	h := order.NewPublicHandler(nil)
	req := httptest.NewRequest(http.MethodGet, publicapi.Prefix+"/orders/"+token, nil)
	rec := httptest.NewRecorder()
	h.Get(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	log := buf.String()
	if strings.Contains(log, token) {
		t.Fatalf("el log conserva el token: %s", log)
	}
	if !strings.Contains(log, publicapi.Prefix+"/orders/[token]") {
		t.Fatalf("la ruta no está redactada: %s", log)
	}

	f := newFixture(t)
	buf.Reset()
	created := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, orderBody)
	if created.Code != http.StatusCreated {
		t.Fatalf("crear %d %s", created.Code, created.Body.String())
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	pub := order.NewPublicHandler(f.svc)
	pub.SetPaymentStatusSource(failingStatus{})
	api := publicapi.New(f.stores, config.Config{
		PublicAPIRateLimitPerMin:   1000,
		PublicOrderRateLimitPerMin: 1000,
	})
	api.Routes.GetOrder = pub.Get
	r := chi.NewRouter()
	publicapi.Mount(r, api, nil)
	got := do(r, http.MethodGet, publicapi.Prefix+"/orders/"+body.Token, f.testKey, "")
	if got.Code != http.StatusInternalServerError {
		t.Fatalf("consulta %d %s", got.Code, got.Body.String())
	}
	log = buf.String()
	if strings.Contains(log, body.Token) {
		t.Fatalf("el log de la consulta conserva el token: %s", log)
	}
	if !strings.Contains(log, "db down") || !strings.Contains(log, publicapi.Prefix+"/orders/[token]") {
		t.Fatalf("log %s", log)
	}
}

func codeOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v body %s", err, rec.Body.String())
	}
	return body.Error.Code
}
