package order_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

func init() { _ = inertia.Init(config.Config{}) }

var panelSecret = []byte("test-secret-test-secret-test-secret")

type roleResolver struct{ role string }

func (r roleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role}, nil
}

type emptyPayments struct{}

func (emptyPayments) ListForPanel(context.Context, string, string) ([]order.PanelPayment, error) {
	return nil, nil
}

func ordersRouter(f fixture, role string, pay order.PaymentLister) http.Handler {
	if pay == nil {
		pay = emptyPayments{}
	}
	h := order.NewPanelHandler(f.svc, pay)
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: f.userID})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	r.Use(appmw.RequireOrgMember(roleResolver{role: role}, panelSecret, false))
	order.RegisterRoutes(r, h)
	return r
}

func panelRequest(method, path, orgID string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, panelSecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	return req
}

func serve(h http.Handler, method, path, orgID string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, panelRequest(method, path, orgID))
	return rec
}

func decodeProps(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var page struct {
		Component string         `json:"component"`
		Props     map[string]any `json:"props"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("json: %v body %s", err, rec.Body.String())
	}
	if page.Props == nil {
		t.Fatalf("sin props: %s", rec.Body.String())
	}
	page.Props["component"] = page.Component
	return page.Props
}

func TestUsuarioSinElPermiso(t *testing.T) {
	f := newFixture(t)
	rec := serve(ordersRouter(f, "guest", nil), http.MethodGet, "/orders", f.orgID)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403: %s", rec.Code, rec.Body.String())
	}
}

func TestEstadoInvalido(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPaid, email: "pagado@example.com", name: "Ana", live: true, at: at})
	f.seedOrder(t, seeded{number: 2, status: order.StatusExpired, email: "vencido@example.com", name: "Bea", live: true, at: at.Add(time.Minute)})
	rec := serve(ordersRouter(f, orgctx.RoleMember, nil), http.MethodGet, "/orders?status=inventado", f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	props := decodeProps(t, rec)
	filters := props["filters"].(map[string]any)
	if filters["status"] != "" {
		t.Fatalf("el filtro inválido quedó en %#v", filters["status"])
	}
	raw, _ := json.Marshal(props["orders"])
	body := string(raw)
	if !containsAll(body, "pagado@example.com", "vencido@example.com") {
		t.Fatalf("no se mostraron todos los estados: %s", body)
	}
}

func TestModoPorDefecto(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 4, 11, 0, 0, 0, time.UTC)
	for i, live := range []bool{true, true, false, false, false} {
		f.seedOrder(t, seeded{
			number: int64(i + 1), status: order.StatusPendingPayment,
			email: "m@example.com", name: "Modo", live: live, at: at.Add(time.Duration(i) * time.Minute),
		})
	}
	rec := serve(ordersRouter(f, orgctx.RoleMember, nil), http.MethodGet, "/orders", f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	props := decodeProps(t, rec)
	filters := props["filters"].(map[string]any)
	orders := props["orders"].([]any)
	if filters["mode"] != "live" || len(orders) != 2 {
		t.Fatalf("mode %#v filas %d", filters["mode"], len(orders))
	}
}

func TestModoDePrueba(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	for i, live := range []bool{true, true, false, false, false} {
		f.seedOrder(t, seeded{
			number: int64(i + 1), status: order.StatusPendingPayment,
			email: "m@example.com", name: "Modo", live: live, at: at.Add(time.Duration(i) * time.Minute),
		})
	}
	rec := serve(ordersRouter(f, orgctx.RoleMember, nil), http.MethodGet, "/orders?mode=test", f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	props := decodeProps(t, rec)
	filters := props["filters"].(map[string]any)
	orders := props["orders"].([]any)
	if filters["mode"] != "test" || len(orders) != 3 {
		t.Fatalf("mode %#v filas %d", filters["mode"], len(orders))
	}
}

func TestPedidoDeOtraOrganizacion(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	other, _, err := b.svc.Create(context.Background(), b.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	rec := serve(ordersRouter(a, orgctx.RoleMember, nil), http.MethodGet, "/orders/"+other.ID, a.orgID)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404: %s", rec.Code, rec.Body.String())
	}
}

func TestSinRutasDeEscritura(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	h := ordersRouter(f, orgctx.RoleOwner, nil)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		for _, path := range []string{"/orders", "/orders/" + o.ID} {
			rec := serve(h, method, path, f.orgID)
			if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s → %d %s", method, path, rec.Code, rec.Body.String())
			}
		}
	}
}

func TestPedidoPagadoConDespacho(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 12, 8, 15, 4, 0, 0, time.UTC)
	f.svc.SetClock(func() time.Time { return now })
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	paidAt := now.Add(time.Minute)
	if _, err := f.db.Exec(`UPDATE orders SET status = 'paid', paid_at = $1, updated_at = $1 WHERE id = $2 AND org_id = $3`, paidAt, o.ID, f.orgID); err != nil {
		t.Fatal(err)
	}
	rec := serve(ordersRouter(f, orgctx.RoleMember, nil), http.MethodGet, "/orders/"+o.ID, f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	props := decodeProps(t, rec)
	if props["component"] != "Orders/Show" {
		t.Fatalf("component %#v", props["component"])
	}
	got := props["order"].(map[string]any)
	if got["status"] != order.StatusPaid || got["shippingMethod"] != "delivery" || got["paidAt"] != paidAt.Format(time.RFC3339) {
		t.Fatalf("cabecera %#v", got)
	}
	if got["subtotal"] != float64(25980) || got["shippingTotal"] != float64(3990) || got["total"] != float64(29970) || got["taxIncluded"] != float64(4785) {
		t.Fatalf("totales %#v", got)
	}
	items := got["items"].([]any)
	line := items[0].(map[string]any)
	if len(items) != 1 || line["name"] != "Polera negra" || line["unitPrice"] != float64(12990) || line["quantity"] != float64(2) || line["total"] != float64(25980) {
		t.Fatalf("línea %#v", items)
	}
	addr := got["address"].(map[string]any)
	if addr["line1"] != "Av. Siempre Viva 742" || addr["comuna"] != "Ñuñoa" || addr["regionName"] != "Metropolitana de Santiago" {
		t.Fatalf("dirección %#v", addr)
	}
	customer := got["customer"].(map[string]any)
	if customer["name"] != "Ana Rojas" || customer["email"] != "ana@example.com" {
		t.Fatalf("comprador %#v", customer)
	}
}

func TestPedidoSinIntentos(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	rec := serve(ordersRouter(f, orgctx.RoleMember, nil), http.MethodGet, "/orders/"+o.ID, f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	props := decodeProps(t, rec)
	pays, ok := props["payments"].([]any)
	if !ok || len(pays) != 0 {
		t.Fatalf("payments %#v", props["payments"])
	}
	if props["order"].(map[string]any)["lastPaymentStatus"] != nil {
		t.Fatalf("hay un estado de pago sin intentos: %#v", props["order"])
	}
}

func TestPedidoEnModoDePrueba(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	rec := serve(ordersRouter(f, orgctx.RoleMember, nil), http.MethodGet, "/orders/"+o.ID, f.orgID)
	props := decodeProps(t, rec)
	if props["order"].(map[string]any)["livemode"] != false {
		t.Fatalf("livemode %#v", props["order"])
	}
}

func TestMontoDistinto(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`UPDATE orders SET needs_review = TRUE, review_reason = 'amount_mismatch' WHERE id = $1 AND org_id = $2`, o.ID, f.orgID); err != nil {
		t.Fatal(err)
	}
	rec := serve(ordersRouter(f, orgctx.RoleMember, nil), http.MethodGet, "/orders/"+o.ID, f.orgID)
	props := decodeProps(t, rec)
	got := props["order"].(map[string]any)
	if got["needsReview"] != true || got["reviewReason"] != "amount_mismatch" {
		t.Fatalf("revisión %#v", got)
	}
}

func containsAll(body string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(body, part) {
			return false
		}
	}
	return true
}
