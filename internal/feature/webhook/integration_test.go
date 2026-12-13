package webhook_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment/gateway/fake"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

type capturedReq struct {
	ID, TS, Sig string
	Body        []byte
}

func TestIntegracion_PagoAprobadoEntregaFirmada(t *testing.T) {
	var mu sync.Mutex
	var got capturedReq
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		hits++
		body, _ := io.ReadAll(r.Body)
		got = capturedReq{
			ID: r.Header.Get("webhook-id"), TS: r.Header.Get("webhook-timestamp"),
			Sig: r.Header.Get("webhook-signature"), Body: append([]byte{}, body...),
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	e := newIntegrationEnv(t)
	plain := e.enableWebhook(t, srv.URL)
	secret, err := webhook.ParseSecret(plain)
	if err != nil {
		t.Fatal(err)
	}

	token := e.payApproved(t)
	o, err := e.orders.GetByToken(context.Background(), e.orgID, false, token)
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != order.StatusPaid {
		t.Fatalf("status = %s", o.Status)
	}

	e.dispatch(t)
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Fatalf("hits = %d", hits)
	}
	var env map[string]any
	if err := json.Unmarshal(got.Body, &env); err != nil {
		t.Fatal(err)
	}
	if env["id"] != got.ID || env["type"] != "order.paid" {
		t.Fatalf("cuerpo %#v cabecera id=%q", env, got.ID)
	}
	tsUnix, err := strconv.ParseInt(got.TS, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	ts := time.Unix(tsUnix, 0).UTC()
	if !webhook.Verify(secret, got.ID, ts, got.Body, got.Sig) {
		t.Fatal("la firma no verifica con el secreto mostrado al crear el destino")
	}
}

func TestIntegracion_ErrorDelServidorYSeAgotanLosIntentos(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	e := newIntegrationEnv(t)
	_ = e.enableWebhook(t, srv.URL)
	token := e.payApproved(t)
	o, _ := e.orders.GetByToken(context.Background(), e.orgID, false, token)

	worker := outbox.NewWorker(e.repo, e.reg, outbox.WorkerOptions{
		BatchSize: 10, MaxAttempts: 2, BaseBackoff: time.Millisecond, StaleAfter: time.Minute,
	})
	for i := 0; i < 3; i++ {
		_, _ = worker.RunOnce(context.Background())
		_, _ = e.db.Exec(`UPDATE outbound_messages SET next_attempt_at = $1 WHERE org_id = $2 AND status = 'pending'`,
			time.Now().UTC().Add(-time.Second), e.orgID)
	}
	var st, last string
	err := e.db.QueryRow(`
		SELECT status, last_error FROM outbound_messages
		WHERE org_id = $1 AND channel = 'webhook' AND reference_id = $2`, e.orgID, o.ID,
	).Scan(&st, &last)
	if err != nil {
		t.Fatal(err)
	}
	if st != string(outbox.StatusDead) {
		t.Fatalf("status = %s", st)
	}
	if !strings.Contains(last, "HTTP 500") {
		t.Fatalf("last_error = %q", last)
	}
	if hits < 2 {
		t.Fatalf("hits = %d", hits)
	}
}

func TestIntegracion_ReintentoMantieneWebhookID(t *testing.T) {
	var mu sync.Mutex
	var ids []string
	var bodies []string
	phase := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		body, _ := io.ReadAll(r.Body)
		ids = append(ids, r.Header.Get("webhook-id"))
		bodies = append(bodies, string(body))
		if phase == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	e := newIntegrationEnv(t)
	_ = e.enableWebhook(t, srv.URL)
	token := e.payApproved(t)
	o, _ := e.orders.GetByToken(context.Background(), e.orgID, false, token)

	worker := outbox.NewWorker(e.repo, e.reg, outbox.WorkerOptions{
		BatchSize: 10, MaxAttempts: 5, BaseBackoff: time.Millisecond, StaleAfter: time.Minute,
	})
	_, _ = worker.RunOnce(context.Background())
	mu.Lock()
	phase = 1
	mu.Unlock()
	_, _ = e.db.Exec(`UPDATE outbound_messages SET next_attempt_at = $1 WHERE org_id = $2 AND status = 'pending'`,
		time.Now().UTC().Add(-time.Second), e.orgID)
	_, _ = worker.RunOnce(context.Background())

	mu.Lock()
	defer mu.Unlock()
	if len(ids) < 2 || ids[0] != ids[1] || bodies[0] != bodies[1] {
		t.Fatalf("ids=%v bodies iguales=%v", ids, len(bodies) > 1 && bodies[0] == bodies[1])
	}
	var st string
	_ = e.db.QueryRow(`SELECT status FROM outbound_messages WHERE reference_id = $1 AND channel = 'webhook'`, o.ID).Scan(&st)
	if st != string(outbox.StatusSent) {
		t.Fatalf("status = %s", st)
	}
}

type integEnv struct {
	db     *sql.DB
	orders *order.Service
	stores *store.Service
	pay    *payment.Service
	feat   *webhook.Feature
	repo   *outbox.Repository
	reg    *outbox.Registry
	orgID  string
	userID string
	gw     *fake.Gateway
}

func newIntegrationEnv(t *testing.T) *integEnv {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		AppEnv: "development", SecretsKey: key,
		Auth: config.AuthConfig{AppBaseURL: "http://localhost:8080"},
	}
	feat, err := webhook.Build(db, cfg, webhook.Options{})
	if err != nil {
		t.Fatal(err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	stores := store.NewService(store.NewPostgresRepository(db))
	catalogs := catalog.NewService(catalog.NewPostgresRepository(db))
	orders := order.NewService(order.NewPostgresRepository(db), stores, catalogs)
	gw := fake.New("http://localhost:8080")
	payReg := payment.NewRegistry()
	if err := payReg.Register(payment.Registration{Gateway: gw, Config: gw}); err != nil {
		t.Fatal(err)
	}
	pay := payment.NewService(payment.NewPostgresRepository(db), orders, stores, payReg, cfg)
	pay.OnPaid(feat.PaidHook(orders))

	obReg := outbox.NewRegistry()
	_ = obReg.Register("webhook", feat.Sender)
	repo := outbox.NewRepository(db)

	e := &integEnv{
		db: db, orders: orders, stores: stores, pay: pay, feat: feat,
		repo: repo, reg: obReg, orgID: orgID, userID: userID, gw: gw,
	}
	e.configure(t)
	return e
}

func (e *integEnv) owner() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: e.userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: e.orgID, UserID: e.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: e.orgID, UserID: e.userID}
}

func (e *integEnv) configure(t *testing.T) {
	t.Helper()
	ctx, sc := e.owner()
	if _, err := e.stores.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	if _, err := e.stores.Update(ctx, sc, store.UpdateInput{
		PublicName: "Tienda", DeliveryEnabled: true, ShippingFlatCost: "3990", PickupEnabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	max := 5
	if _, err := catalog.NewService(catalog.NewPostgresRepository(e.db)).Sync(context.Background(), sc, []catalog.Product{
		{ID: "polera-negra", Name: "Polera negra", Price: 9995, MaxQuantity: &max},
	}); err != nil {
		t.Fatal(err)
	}
}

func (e *integEnv) enableWebhook(t *testing.T, rawURL string) string {
	t.Helper()
	plain, _, err := e.feat.Store.Save(context.Background(), e.orgID, false, rawURL, true)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

func (e *integEnv) payApproved(t *testing.T) string {
	t.Helper()
	return e.payApprovedWith(t, nil)
}

// payApprovedWith crea el pedido (con datos de factura si invoice no es nil) y lo paga.
func (e *integEnv) payApprovedWith(t *testing.T, invoice *order.Invoice) string {
	t.Helper()
	o, token, err := e.orders.Create(context.Background(), publicapi.Principal{OrgID: e.orgID, Livemode: false}, order.CreateInput{
		Items:          []pricing.Line{{ProductID: "polera-negra", Quantity: 2}},
		Customer:       order.Customer{Email: "ana@example.com", Name: "Ana"},
		ShippingMethod: "delivery",
		Address:        &order.Address{Line1: "Calle 1", Comuna: "Providencia", Region: "RM"},
		ExpectedTotal:  23980,
		Invoice:        invoice,
	})
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := e.pay.Start(context.Background(), publicapi.Principal{OrgID: e.orgID, Livemode: false}, token, payment.StartInput{
		Gateway: "fake", ReturnURL: "http://localhost:4321/gracias",
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := url.Parse(p.RedirectURL)
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	e.gw.Mount(r)
	form := url.Values{"result": {"approve"}}
	req := httptest.NewRequest(http.MethodPost, page.Path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("aprobar %d %s", rec.Code, rec.Body.String())
	}
	if err := e.pay.Reconcile(context.Background(), p.ID, payment.SourceReturn); err != nil {
		t.Fatal(err)
	}
	_ = o
	return token
}

func (e *integEnv) dispatch(t *testing.T) {
	t.Helper()
	worker := outbox.NewWorker(e.repo, e.reg, outbox.WorkerOptions{
		BatchSize: 10, MaxAttempts: 5, BaseBackoff: time.Millisecond, StaleAfter: time.Minute,
	})
	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
}
