package webhook_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

func init() {
	_ = inertia.Init(config.Config{})
}

var whSecret = []byte("test-secret-test-secret-test-secret")

type whRoleResolver struct{ role string }

func (r whRoleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role}, nil
}

type settingsEnv struct {
	db     *sql.DB
	store  *webhook.Store
	orgID  string
	userID string
	h      http.Handler
	rec    *audit.Recorder
}

func newSettingsEnv(t *testing.T, role string) *settingsEnv {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	store := webhook.NewStore(db, box)
	rec := audit.NewRecorder(db)
	ob := outbox.NewService(db, outbox.NewRepository(db), nil)
	deliver := webhook.NewDeliverer(webhook.DelivererOptions{AllowPrivate: true})
	h := webhook.NewSettingsHandler(store, deliver, ob, config.Config{AppEnv: "development"}, rec)
	r := chi.NewRouter()
	r.Use(httpx.FormMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: userID, Email: userID + "@test.local"})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	webhook.RegisterSettingsRoutes(r, h, whRoleResolver{role: role}, whSecret, false)
	return &settingsEnv{db: db, store: store, orgID: orgID, userID: userID, h: r, rec: rec}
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
	orgcookie.Set(rec, orgID, whSecret, false)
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
	orgcookie.Set(rec, orgID, whSecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	return out
}

func TestHandler_UsuarioSinElPermiso(t *testing.T) {
	e := newSettingsEnv(t, "member")
	rec := settingsCall(e.h, http.MethodGet, "/settings/webhooks/", e.orgID, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d, quiero 403", rec.Code)
	}
}

func TestHandler_PrimeraVez(t *testing.T) {
	e := newSettingsEnv(t, "admin")
	rec := settingsCall(e.h, http.MethodPost, "/settings/webhooks/test", e.orgID, url.Values{
		"url": {"https://mi-tienda.cl/hooks/opencarrito"}, "enabled": {"true"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "whsec_") || !strings.Contains(body, "revealedSecret") {
		t.Fatalf("debe mostrar el secreto una vez: %s", body)
	}
	var page struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.URL != "/settings/webhooks" {
		t.Fatalf("url de Inertia = %q, quiero /settings/webhooks para que un reload no caiga en 405", page.URL)
	}
}

func TestHandler_Despues(t *testing.T) {
	e := newSettingsEnv(t, "admin")
	if _, _, err := e.store.Save(context.Background(), e.orgID, false, "https://mi-tienda.cl/hooks", true); err != nil {
		t.Fatal(err)
	}
	rec := settingsCall(e.h, http.MethodGet, "/settings/webhooks/", e.orgID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "whsec_") {
		t.Fatalf("el secreto no debe aparecer en las props: %s", rec.Body.String())
	}
}

func TestHandler_SinDestino(t *testing.T) {
	e := newSettingsEnv(t, "admin")
	rec := settingsCall(e.h, http.MethodPost, "/settings/webhooks/test/test", e.orgID, url.Values{})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Guarda primero") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestHandler_SecretoRegenerado(t *testing.T) {
	e := newSettingsEnv(t, "admin")
	if _, _, err := e.store.Save(context.Background(), e.orgID, false, "https://mi-tienda.cl/hooks", true); err != nil {
		t.Fatal(err)
	}
	rec := settingsCall(e.h, http.MethodPost, "/settings/webhooks/test/secret", e.orgID, url.Values{})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "whsec_") {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var meta string
	err := e.db.QueryRow(`
		SELECT metadata::text FROM audit_log
		WHERE org_id = $1 AND action = 'webhook.secret_rotated'`, e.orgID).Scan(&meta)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(meta, "test") {
		t.Fatalf("metadata = %s", meta)
	}
	if strings.Contains(meta, "whsec_") {
		t.Fatalf("auditoría con secreto: %s", meta)
	}
}

func TestHandler_ModoInvalido(t *testing.T) {
	e := newSettingsEnv(t, "admin")
	rec := settingsCall(e.h, http.MethodPost, "/settings/webhooks/staging", e.orgID, url.Values{
		"url": {"https://mi-tienda.cl/hooks"},
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestHandler_FormularioYJSON(t *testing.T) {
	e := newSettingsEnv(t, "owner")
	formRec := settingsCall(e.h, http.MethodPost, "/settings/webhooks/live", e.orgID, url.Values{
		"url": {"https://live.example/hook"}, "enabled": {"false"},
	})
	if formRec.Code != http.StatusOK {
		t.Fatalf("form %d %s", formRec.Code, formRec.Body.String())
	}
	jsonRec := settingsCallJSON(e.h, http.MethodPost, "/settings/webhooks/live", e.orgID, map[string]string{
		"url": "https://live.example/hook2", "enabled": "true",
	})
	if jsonRec.Code != http.StatusSeeOther {
		t.Fatalf("json %d %s", jsonRec.Code, jsonRec.Body.String())
	}
	ep, ok, err := e.store.Get(context.Background(), e.orgID, true)
	if err != nil || !ok || ep.URL != "https://live.example/hook2" || !ep.Enabled {
		t.Fatalf("ep %#v ok=%v err=%v", ep, ok, err)
	}
}

func TestHandler_SinEntregas(t *testing.T) {
	e := newSettingsEnv(t, "admin")
	rec := settingsCall(e.h, http.MethodGet, "/settings/webhooks/", e.orgID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var page struct {
		Props struct {
			Deliveries []any `json:"deliveries"`
		} `json:"props"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Props.Deliveries) != 0 {
		t.Fatalf("deliveries = %#v, quiero vacío", page.Props.Deliveries)
	}
}

func TestHandler_UnaEntregadaYUnaFallida(t *testing.T) {
	e := newSettingsEnv(t, "admin")
	now := "now()"
	for _, row := range []struct {
		id, status, err string
		attempts        int
	}{
		{"msg_sent_1", "sent", "", 1},
		{"msg_fail_1", "failed", "HTTP 500", 5},
	} {
		_, err := e.db.Exec(`
			INSERT INTO outbound_messages (
				id, org_id, channel, recipient, subject, body, data, status, attempts,
				next_attempt_at, last_error, idempotency_key, created_at, updated_at
			) VALUES ($1,$2,'webhook','https://example.com','order.paid','{"data":{"order":{"number":7}}}',
				'{"event_id":"evt_x","livemode":false}'::jsonb,$3,$4,`+now+`,$5,$6,`+now+`,`+now+`)`,
			row.id, e.orgID, row.status, row.attempts, row.err, "idem-"+row.id)
		if err != nil {
			t.Fatal(err)
		}
	}
	rec := settingsCall(e.h, http.MethodGet, "/settings/webhooks/", e.orgID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"statusLabel":"Entregado"`) || !strings.Contains(body, `"statusLabel":"Falló"`) {
		t.Fatalf("faltan etiquetas: %s", body)
	}
	if !strings.Contains(body, "HTTP 500") {
		t.Fatalf("falta el error HTTP 500: %s", body)
	}
}

func TestHandler_Reenvio(t *testing.T) {
	e := newSettingsEnv(t, "admin")
	id := "msg_retry_1"
	_, err := e.db.Exec(`
		INSERT INTO outbound_messages (
			id, org_id, channel, recipient, subject, body, data, status, attempts,
			next_attempt_at, last_error, idempotency_key, created_at, updated_at
		) VALUES ($1,$2,'webhook','https://example.com','order.paid','{}','{"event_id":"evt_r"}'::jsonb,
			'failed',5,now(),'HTTP 500','idem-retry',now(),now())`, id, e.orgID)
	if err != nil {
		t.Fatal(err)
	}
	rec := settingsCall(e.h, http.MethodPost, "/settings/webhooks/deliveries/"+id+"/retry", e.orgID, url.Values{})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var st string
	if err := e.db.QueryRow(`SELECT status FROM outbound_messages WHERE id = $1`, id).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "pending" {
		t.Fatalf("status = %s, quiero pending tras reenvío", st)
	}
}

func TestHandler_EntregaDeOtraOrganizacion(t *testing.T) {
	a := newSettingsEnv(t, "admin")
	orgB, _ := testdb.SeedOrg(t, a.db)
	id := "msg_b_only"
	_, err := a.db.Exec(`
		INSERT INTO outbound_messages (
			id, org_id, channel, recipient, subject, body, data, status, attempts,
			next_attempt_at, last_error, idempotency_key, created_at, updated_at
		) VALUES ($1,$2,'webhook','https://example.com','order.paid','{}','{}'::jsonb,
			'failed',5,now(),'HTTP 500','idem-b',now(),now())`, id, orgB)
	if err != nil {
		t.Fatal(err)
	}
	rec := settingsCall(a.h, http.MethodPost, "/settings/webhooks/deliveries/"+id+"/retry", a.orgID, url.Values{})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, quiero 404", rec.Code)
	}
	var st string
	if err := a.db.QueryRow(`SELECT status FROM outbound_messages WHERE id = $1`, id).Scan(&st); err != nil {
		t.Fatal(err)
	}
	if st != "failed" {
		t.Fatalf("la entrega de B cambió a %s", st)
	}
}
