package payment_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment/gateway/flow"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

func init() {
	_ = inertia.Init(config.Config{})
}

var paySecret = []byte("test-secret-test-secret-test-secret")

type payRoleResolver struct{ role string }

func (r payRoleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role}, nil
}

type settingsFix struct {
	db     *sql.DB
	store  *payment.CredentialStore
	reg    *payment.Registry
	orgID  string
	userID string
	h      http.Handler
}

func newSettings(t *testing.T, role string, gw payment.Gateway, withKey bool) *settingsFix {
	t.Helper()
	db := openPayDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	var box *secretbox.Box
	var err error
	if withKey {
		box, err = secretbox.New(bytes.Repeat([]byte{9}, 32))
	} else {
		box, err = secretbox.New(nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	store := payment.NewCredentialStore(db, box)
	store.SetAudit(audit.NewRecorder(db))
	reg := payment.NewRegistry()
	if err := reg.Register(payment.Registration{Gateway: gw, Config: store.StoredConfig(gw.ID())}); err != nil {
		t.Fatal(err)
	}
	store.SetRegistry(reg)
	h := payment.NewSettingsHandler(store, reg, config.Config{})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: userID, Email: userID + "@test.local"})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	payment.RegisterSettingsRoutes(r, h, payRoleResolver{role: role}, paySecret, false)
	return &settingsFix{db: db, store: store, reg: reg, orgID: orgID, userID: userID, h: r}
}

func settingsCall(h http.Handler, method, path, orgID string, form url.Values) *httptest.ResponseRecorder {
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, paySecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	return out
}

func settingsCallJSON(h http.Handler, method, path, orgID string, body map[string]string) *httptest.ResponseRecorder {
	raw, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, paySecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	return out
}

type blockedGate struct{ plainGate }

func (blockedGate) ID() string      { return "demo" }
func (blockedGate) Label() string   { return "Demo" }
func (blockedGate) LiveReady() bool { return false }

func credForm() url.Values {
	return url.Values{"api_key": {"public-api-key-1a2b"}, "secret_key": {"super-secret-value-zz99"}}
}

func TestPaginaDePagos(t *testing.T) {
	f := newSettings(t, "owner", plainGate{}, true)
	sc := scope.Scope{OrgID: f.orgID, UserID: f.userID}
	if err := f.store.Save(context.Background(), sc, "flow", false, map[string]string{
		"api_key": "public-api-key-1a2b", "secret_key": "super-secret-value-zz99",
	}, ""); err != nil {
		t.Fatal(err)
	}
	rec := settingsCall(f.h, http.MethodGet, "/settings/payments/", f.orgID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, "super-secret-value-zz99") || strings.Contains(body, "public-api-key-1a2b") {
		t.Fatalf("las props contienen una credencial: %s", body)
	}
	if !strings.Contains(body, "••••1a2b") || !strings.Contains(body, `"configured":true`) && !strings.Contains(body, `"configured": true`) {
		t.Fatalf("la página no muestra configurado ni la pista: %s", body)
	}
}

func TestGuardarCredencialesComoJSON(t *testing.T) {
	f := newSettings(t, "owner", plainGate{}, true)
	rec := settingsCallJSON(f.h, http.MethodPost, "/settings/payments/flow/test/credentials", f.orgID, map[string]string{
		"api_key": "public-api-key-1a2b", "secret_key": "super-secret-value-zz99",
	})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("guardar %d %s", rec.Code, rec.Body.String())
	}
	creds, _, ok, err := f.store.Load(context.Background(), f.orgID, "flow", false)
	if err != nil || !ok {
		t.Fatalf("load ok=%v err=%v", ok, err)
	}
	if creds["api_key"] != "public-api-key-1a2b" || creds["secret_key"] != "super-secret-value-zz99" {
		t.Fatalf("creds %#v", creds)
	}
}

func TestAuditoria(t *testing.T) {
	f := newSettings(t, "admin", plainGate{}, true)
	rec := settingsCall(f.h, http.MethodPost, "/settings/payments/flow/test/credentials", f.orgID, credForm())
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("guardar %d %s", rec.Code, rec.Body.String())
	}
	var action, meta string
	err := f.db.QueryRow(`
		SELECT action, metadata::text FROM audit_log
		WHERE org_id = $1 AND action = 'payment.credentials_updated'`, f.orgID).Scan(&action, &meta)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(meta, `"gateway":"flow"`) && !strings.Contains(meta, `"gateway": "flow"`) {
		t.Fatalf("metadata = %s", meta)
	}
	if !strings.Contains(meta, "test") {
		t.Fatalf("falta el modo: %s", meta)
	}
	if strings.Contains(meta, "super-secret-value-zz99") || strings.Contains(meta, "public-api-key-1a2b") {
		t.Fatalf("la auditoría tiene un valor: %s", meta)
	}
}

func TestMiembroSinPermiso(t *testing.T) {
	f := newSettings(t, "member", plainGate{}, true)
	rec := settingsCall(f.h, http.MethodGet, "/settings/payments/", f.orgID, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d, quiero 403", rec.Code)
	}
}

func TestHabilitarSinCredencialesEnElPanel(t *testing.T) {
	f := newSettings(t, "owner", plainGate{}, true)
	rec := settingsCall(f.h, http.MethodPost, "/settings/payments/flow/test/enable", f.orgID, url.Values{})
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Faltan credenciales.") {
		t.Fatalf("respuesta %d %s", rec.Code, rec.Body.String())
	}
	_, enabled, ok, err := f.store.Load(context.Background(), f.orgID, "flow", false)
	if err != nil || ok || enabled {
		t.Fatalf("enabled=%v ok=%v err=%v", enabled, ok, err)
	}
}

func TestDesarrolloSinClaveMaestraEnElPanel(t *testing.T) {
	f := newSettings(t, "owner", plainGate{}, false)
	rec := settingsCall(f.h, http.MethodPost, "/settings/payments/flow/test/credentials", f.orgID, credForm())
	body := rec.Body.String()
	if !strings.Contains(body, "OPENCARRITO_SECRETS_KEY") {
		t.Fatalf("respuesta %d %s", rec.Code, body)
	}
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM gateway_configs WHERE org_id = $1`, f.orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("se guardaron %d filas", n)
	}
}

func TestPasarelaNoVerificadaEnModoReal(t *testing.T) {
	f := newSettings(t, "owner", blockedGate{}, true)
	if err := f.store.Save(context.Background(), scope.Scope{OrgID: f.orgID, UserID: f.userID}, "demo", true, map[string]string{
		"api_key": "live-api-key-9z9z", "secret_key": "live-secret-value-qq11",
	}, ""); err != nil {
		t.Fatal(err)
	}
	rec := settingsCall(f.h, http.MethodPost, "/settings/payments/demo/live/enable", f.orgID, url.Values{})
	if !strings.Contains(rec.Body.String(), "todavía no está verificada para cobros reales") {
		t.Fatalf("respuesta %d %s", rec.Code, rec.Body.String())
	}
	_, enabled, _, err := f.store.Load(context.Background(), f.orgID, "demo", true)
	if err != nil || enabled {
		t.Fatalf("enabled=%v err=%v", enabled, err)
	}
}

func TestPasarelaNoVerificadaEnModoDePrueba(t *testing.T) {
	f := newSettings(t, "owner", blockedGate{}, true)
	rec := settingsCall(f.h, http.MethodPost, "/settings/payments/demo/test/credentials", f.orgID, credForm())
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("guardar %d %s", rec.Code, rec.Body.String())
	}
	rec = settingsCall(f.h, http.MethodPost, "/settings/payments/demo/test/enable", f.orgID, url.Values{})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("habilitar %d %s", rec.Code, rec.Body.String())
	}
	_, enabled, ok, err := f.store.Load(context.Background(), f.orgID, "demo", false)
	if err != nil || !ok || !enabled {
		t.Fatalf("enabled=%v ok=%v err=%v", enabled, ok, err)
	}
}

func TestAvisoEnElPanel(t *testing.T) {
	f := newSettings(t, "owner", blockedGate{}, true)
	rec := settingsCall(f.h, http.MethodGet, "/settings/payments/", f.orgID, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"liveAvailable":false`) && !strings.Contains(rec.Body.String(), `"liveAvailable": false`) {
		t.Fatalf("respuesta %d %s", rec.Code, rec.Body.String())
	}
}

func TestHabilitarFlowEnModoReal(t *testing.T) {
	f := newSettings(t, "owner", flow.New(flow.Options{}), true)
	if err := f.store.Save(context.Background(), scope.Scope{OrgID: f.orgID, UserID: f.userID}, flow.ID, true, map[string]string{
		"api_key": "live-api-key-9z9z", "secret_key": "live-secret-value-qq11",
	}, ""); err != nil {
		t.Fatal(err)
	}
	rec := settingsCall(f.h, http.MethodPost, "/settings/payments/flow/live/enable", f.orgID, url.Values{})
	if !strings.Contains(rec.Body.String(), "todavía no está verificada para cobros reales") {
		t.Fatalf("respuesta %d %s", rec.Code, rec.Body.String())
	}
	_, enabled, _, err := f.store.Load(context.Background(), f.orgID, flow.ID, true)
	if err != nil || enabled {
		t.Fatalf("enabled=%v err=%v", enabled, err)
	}
	body := configBody(t, f, true)
	if strings.Contains(body, `"id":"flow"`) || strings.Contains(body, `"id": "flow"`) {
		t.Fatalf("la clave real incluye flow: %s", body)
	}
}

func TestFlowEnModoDePrueba(t *testing.T) {
	f := newSettings(t, "owner", flow.New(flow.Options{}), true)
	rec := settingsCall(f.h, http.MethodPost, "/settings/payments/flow/test/credentials", f.orgID, credForm())
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("guardar %d %s", rec.Code, rec.Body.String())
	}
	rec = settingsCall(f.h, http.MethodPost, "/settings/payments/flow/test/enable", f.orgID, url.Values{})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("habilitar %d %s", rec.Code, rec.Body.String())
	}
	_, enabled, ok, err := f.store.Load(context.Background(), f.orgID, flow.ID, false)
	if err != nil || !ok || !enabled {
		t.Fatalf("enabled=%v ok=%v err=%v", enabled, ok, err)
	}
}

func TestHabilitarConCredenciales(t *testing.T) {
	f := newSettings(t, "owner", flow.New(flow.Options{}), true)
	rec := settingsCall(f.h, http.MethodPost, "/settings/payments/flow/test/credentials", f.orgID, credForm())
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("guardar %d %s", rec.Code, rec.Body.String())
	}
	rec = settingsCall(f.h, http.MethodPost, "/settings/payments/flow/test/enable", f.orgID, url.Values{})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("habilitar %d %s", rec.Code, rec.Body.String())
	}
	testBody := configBody(t, f, false)
	if !strings.Contains(testBody, `"id":"flow"`) && !strings.Contains(testBody, `"id": "flow"`) {
		t.Fatalf("la clave de prueba no incluye flow: %s", testBody)
	}
	if !strings.Contains(testBody, `"label":"Flow"`) && !strings.Contains(testBody, `"label": "Flow"`) {
		t.Fatalf("falta la etiqueta: %s", testBody)
	}
	liveBody := configBody(t, f, true)
	if strings.Contains(liveBody, `"id":"flow"`) || strings.Contains(liveBody, `"id": "flow"`) {
		t.Fatalf("la clave real incluye flow: %s", liveBody)
	}
}

func configBody(t *testing.T, f *settingsFix, live bool) string {
	t.Helper()
	stores := store.NewService(store.NewPostgresRepository(f.db))
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: f.userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: f.orgID, UserID: f.userID, Role: orgctx.RoleOwner})
	if _, err := stores.Ensure(ctx, scope.Scope{OrgID: f.orgID, UserID: f.userID}); err != nil {
		t.Fatal(err)
	}
	testKey, liveKey, err := stores.ActiveKeys(ctx, f.orgID)
	if err != nil {
		t.Fatal(err)
	}
	api := publicapi.New(stores, config.Config{PublicAPIRateLimitPerMin: 1000})
	api.Gateways = f.reg
	api.Routes.Config = api.ServeConfig
	r := chi.NewRouter()
	publicapi.Mount(r, api, nil)
	key := testKey
	if live {
		key = liveKey
	}
	rec := do(r, http.MethodGet, publicapi.Prefix+"/config", key, "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("config %d %s", rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}
