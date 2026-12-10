package order_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

func actionsRouter(f fixture, role string) http.Handler {
	f.withAudit()
	h := order.NewPanelHandler(f.svc, emptyPayments{})
	h.SetConfig(config.Config{})
	r := chi.NewRouter()
	r.Use(httpx.FormMiddleware)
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

func actionForm(h http.Handler, method, path, orgID string, form url.Values) *httptest.ResponseRecorder {
	var body *strings.Reader
	req := httptest.NewRequest(method, path, nil)
	if form != nil {
		body = strings.NewReader(form.Encode())
		req = httptest.NewRequest(method, path, body)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, panelSecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	return out
}

func actionJSON(h http.Handler, method, path, orgID string, payload map[string]any) *httptest.ResponseRecorder {
	raw, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, panelSecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	return out
}

func TestPermisoParaGestionarPedidos_UsuarioQueSoloPuedeVer(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	rec := actionForm(actionsRouter(f, orgctx.RoleMember), http.MethodPost, "/orders/"+o.ID+"/cancel", f.orgID, url.Values{
		"expected_status": {order.StatusPendingPayment},
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	got, _ := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if got.Status != order.StatusPendingPayment {
		t.Fatalf("status %s", got.Status)
	}
}

func TestRespuestasDeAccion_Exito(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	rec := actionForm(actionsRouter(f, orgctx.RoleAdmin), http.MethodPost, "/orders/"+o.ID+"/cancel", f.orgID, url.Values{
		"expected_status": {order.StatusPendingPayment},
		"reason":          {"Sin stock"},
		"notify_buyer":    {"0"},
	})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/orders/"+o.ID {
		t.Fatalf("status %d loc %s", rec.Code, rec.Header().Get("Location"))
	}
}

func TestRespuestasDeAccion_Validacion(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	rec := actionForm(actionsRouter(f, orgctx.RoleOwner), http.MethodPost, "/orders/"+o.ID+"/fulfill", f.orgID, url.Values{
		"tracking_url": {"javascript:alert(1)"},
		"notify_buyer": {"1"},
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	props := decodeProps(t, rec)
	if props["component"] != "Orders/Show" {
		t.Fatalf("component %#v", props["component"])
	}
	errs, _ := props["errors"].(map[string]any)
	if errs["tracking_url"] == nil {
		t.Fatalf("errors %#v", props["errors"])
	}
}

func TestRespuestasDeAccion_Stale(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	rec := actionForm(actionsRouter(f, orgctx.RoleOwner), http.MethodPost, "/orders/"+o.ID+"/cancel", f.orgID, url.Values{
		"expected_status": {order.StatusPendingPayment},
	})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d", rec.Code)
	}
	got, _ := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if got.Status != order.StatusPaid {
		t.Fatalf("status %s", got.Status)
	}
}

func TestRespuestasDeAccion_YaNoSePuede(t *testing.T) {
	f := newFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	f.markPaid(t, o.ID)
	ctx, sc := f.actorCtx()
	f.withAudit()
	if _, err := f.svc.Fulfill(ctx, sc, o.ID, order.FulfillInput{}); err != nil {
		t.Fatal(err)
	}
	rec := actionForm(actionsRouter(f, orgctx.RoleOwner), http.MethodPost, "/orders/"+o.ID+"/fulfill", f.orgID, url.Values{})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestCuerpoComoFormularioYJSON(t *testing.T) {
	f := newFixture(t)
	o1, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	o2, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-blanca", 1, "delivery", 15980))
	if err != nil {
		t.Fatal(err)
	}
	h := actionsRouter(f, orgctx.RoleOwner)
	recForm := actionForm(h, http.MethodPost, "/orders/"+o1.ID+"/cancel", f.orgID, url.Values{
		"expected_status": {order.StatusPendingPayment},
		"notify_buyer":    {"0"},
	})
	recJSON := actionJSON(h, http.MethodPost, "/orders/"+o2.ID+"/cancel", f.orgID, map[string]any{
		"expected_status": order.StatusPendingPayment,
		"notify_buyer":    false,
	})
	if recForm.Code != http.StatusSeeOther || recJSON.Code != http.StatusSeeOther {
		t.Fatalf("form %d json %d", recForm.Code, recJSON.Code)
	}
	g1, _ := f.svc.GetByID(context.Background(), f.orgID, o1.ID)
	g2, _ := f.svc.GetByID(context.Background(), f.orgID, o2.ID)
	if g1.Status != order.StatusCancelled || g2.Status != order.StatusCancelled {
		t.Fatalf("statuses %s %s", g1.Status, g2.Status)
	}
}

func TestCanPorCombinacion(t *testing.T) {
	f := newFixture(t)
	f.configureStore(t, true, "3990", true)
	cases := []struct {
		name           string
		status         string
		fulfillment    string
		method         string
		role           string
		wantCancel     bool
		wantFulfill    bool
		wantEditTrack  bool
	}{
		{"pagado despacho sin entregar admin", order.StatusPaid, order.FulfillmentUnfulfilled, "delivery", orgctx.RoleAdmin, true, true, false},
		{"despachado admin", order.StatusPaid, order.FulfillmentFulfilled, "delivery", orgctx.RoleAdmin, false, false, true},
		{"pagado pickup admin", order.StatusPaid, order.FulfillmentUnfulfilled, "pickup", orgctx.RoleAdmin, true, true, false},
		{"pagado member", order.StatusPaid, order.FulfillmentUnfulfilled, "delivery", orgctx.RoleMember, false, false, false},
		{"cancelado admin", order.StatusCancelled, order.FulfillmentUnfulfilled, "delivery", orgctx.RoleAdmin, false, false, false},
		{"pendiente admin", order.StatusPendingPayment, order.FulfillmentUnfulfilled, "delivery", orgctx.RoleAdmin, true, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var o order.Order
			var err error
			if tc.method == "pickup" {
				o, _, err = f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "pickup", 25980))
			} else {
				o, _, err = f.svc.Create(context.Background(), f.principal(true), input("polera-negra", 2, "delivery", 29970))
			}
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			if tc.status == order.StatusPaid || tc.status == order.StatusCancelled {
				f.markPaid(t, o.ID)
			}
			if tc.fulfillment == order.FulfillmentFulfilled {
				if _, err := f.db.Exec(`UPDATE orders SET fulfillment_status = 'fulfilled', fulfilled_at = $1 WHERE id = $2`, now, o.ID); err != nil {
					t.Fatal(err)
				}
			}
			if tc.status == order.StatusCancelled {
				if _, err := f.db.Exec(`UPDATE orders SET status = 'cancelled', cancelled_at = $1 WHERE id = $2`, now, o.ID); err != nil {
					t.Fatal(err)
				}
			}
			rec := serve(ordersRouter(f, tc.role, nil), http.MethodGet, "/orders/"+o.ID, f.orgID)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d %s", rec.Code, rec.Body.String())
			}
			props := decodeProps(t, rec)
			can := props["order"].(map[string]any)["can"].(map[string]any)
			if can["cancel"] != tc.wantCancel || can["fulfill"] != tc.wantFulfill || can["editTracking"] != tc.wantEditTrack {
				t.Fatalf("can %#v want cancel=%v fulfill=%v edit=%v", can, tc.wantCancel, tc.wantFulfill, tc.wantEditTrack)
			}
		})
	}
}

func TestAislamiento_PedidoDeOtraOrganizacion_CancelHTTP(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	other, _, err := b.svc.Create(context.Background(), b.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	rec := actionForm(actionsRouter(a, orgctx.RoleOwner), http.MethodPost, "/orders/"+other.ID+"/cancel", a.orgID, url.Values{
		"expected_status": {order.StatusPendingPayment},
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}
