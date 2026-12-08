package payment_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment/gateway/fake"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

const (
	appBase    = "http://localhost:8080"
	returnURL  = "http://localhost:4321/gracias"
	returnRef  = "http://localhost:4321/gracias?ref=1"
	merchantOK = "http://localhost:4321/gracias?ref=1&opencarrito_order="
)

type fix struct {
	db      *sql.DB
	orders  *order.Service
	stores  *store.Service
	pay     *payment.Service
	pub     *payment.PublicHandler
	gw      *fake.Gateway
	reg     *payment.Registry
	orgID   string
	userID  string
	testKey string
	liveKey string
	cfg     config.Config
}

func newFix(t *testing.T) *fix {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	stores := store.NewService(store.NewPostgresRepository(db))
	catalogs := catalog.NewService(catalog.NewPostgresRepository(db))
	orders := order.NewService(order.NewPostgresRepository(db), stores, catalogs)
	cfg := config.Config{AppEnv: "development", Auth: config.AuthConfig{AppBaseURL: appBase}}
	gw := fake.New(appBase)
	reg := payment.NewRegistry()
	if err := reg.Register(payment.Registration{Gateway: gw, Config: gw}); err != nil {
		t.Fatal(err)
	}
	svc := payment.NewService(payment.NewPostgresRepository(db), orders, stores, reg, cfg)
	f := &fix{
		db: db, orders: orders, stores: stores, pay: svc, pub: payment.NewPublicHandler(svc),
		gw: gw, reg: reg, orgID: orgID, userID: userID, cfg: cfg,
	}
	f.configure(t)
	f.sync(t)
	ctx, _ := f.owner()
	testKey, liveKey, err := stores.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	f.testKey, f.liveKey = testKey, liveKey
	return f
}

func (f *fix) owner() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: f.userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: f.orgID, UserID: f.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: f.orgID, UserID: f.userID}
}

func (f *fix) configure(t *testing.T) {
	t.Helper()
	ctx, sc := f.owner()
	if _, err := f.stores.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	if _, err := f.stores.Update(ctx, sc, store.UpdateInput{
		PublicName: "Poleras Ñuñoa", DeliveryEnabled: true, ShippingFlatCost: "3990", PickupEnabled: false,
	}); err != nil {
		t.Fatal(err)
	}
}

func (f *fix) sync(t *testing.T) {
	t.Helper()
	_, sc := f.owner()
	max := 5
	products := []catalog.Product{
		{ID: "polera-negra", Name: "Polera negra", Price: 12990, MaxQuantity: &max},
		{ID: "polera-blanca", Name: "Polera blanca", Price: 11990},
	}
	if _, err := f.catalogsSync(sc, products); err != nil {
		t.Fatal(err)
	}
}

func (f *fix) catalogsSync(sc scope.Scope, products []catalog.Product) (catalog.SyncResult, error) {
	cat := catalog.NewService(catalog.NewPostgresRepository(f.db))
	return cat.Sync(context.Background(), sc, products)
}

func (f *fix) principal(live bool) publicapi.Principal {
	return publicapi.Principal{OrgID: f.orgID, Livemode: live}
}

func (f *fix) placeOrder(t *testing.T, live bool) (order.Order, string) {
	t.Helper()
	in := order.CreateInput{
		Items:          []pricing.Line{{ProductID: "polera-negra", Quantity: 2}},
		Customer:       order.Customer{Email: "ana@example.com", Name: "Ana Rojas"},
		ShippingMethod: "delivery",
		Address:        &order.Address{Line1: "Av. Siempre Viva 742", Comuna: "Ñuñoa", Region: "RM"},
		ExpectedTotal:  29970,
	}
	o, token, err := f.orders.Create(context.Background(), f.principal(live), in)
	if err != nil {
		t.Fatal(err)
	}
	return o, token
}

func (f *fix) start(t *testing.T, token string, live bool, in payment.StartInput) (payment.Payment, bool) {
	t.Helper()
	p, created, err := f.pay.Start(context.Background(), f.principal(live), token, in)
	if err != nil {
		t.Fatal(err)
	}
	return p, created
}

func (f *fix) router() http.Handler {
	orders := order.NewPublicHandler(f.orders)
	orders.SetPaymentStatusSource(f.pay)
	api := publicapi.New(f.stores, config.Config{
		Auth:                       f.cfg.Auth,
		PublicAPIRateLimitPerMin:   1000,
		PublicOrderRateLimitPerMin: 1000,
	})
	api.Gateways = f.reg
	api.Routes.Config = api.ServeConfig
	api.Routes.CreateOrder = orders.Create
	api.Routes.GetOrder = orders.Get
	api.Routes.CreatePayment = f.pub.Start
	api.Routes.PaymentReturn = f.pub.Return
	api.Routes.GatewayHook = f.pub.Hook
	r := chi.NewRouter()
	publicapi.Mount(r, api, nil)
	f.gw.Mount(r)
	return r
}

func do(h http.Handler, method, path, key, body, content string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if key != "" {
		req.Header.Set(publicapi.KeyHeader, key)
	}
	if content != "" {
		req.Header.Set("Content-Type", content)
	} else if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code   string            `json:"code"`
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v %s", err, rec.Body.String())
	}
	return body.Error.Code
}

func errorFields(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var body struct {
		Error struct {
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Error.Fields
}

func (f *fix) paymentStatus(t *testing.T, id string) (status, reason string) {
	t.Helper()
	err := f.db.QueryRow(`SELECT status, failure_reason FROM payments WHERE id = $1`, id).Scan(&status, &reason)
	if err != nil {
		t.Fatal(err)
	}
	return status, reason
}

func (f *fix) orderState(t *testing.T, id string) (status string, paidAt sql.NullTime, review bool, reason string) {
	t.Helper()
	err := f.db.QueryRow(`SELECT status, paid_at, needs_review, review_reason FROM orders WHERE id = $1`, id).Scan(&status, &paidAt, &review, &reason)
	if err != nil {
		t.Fatal(err)
	}
	return status, paidAt, review, reason
}

func (f *fix) countPayments(t *testing.T, orderID string) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM payments WHERE order_id = $1`, orderID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

type storedEvent struct {
	Source, Kind, From, To, Provider, Detail string
}

func (f *fix) events(t *testing.T, paymentID string) []storedEvent {
	t.Helper()
	rows, err := f.db.Query(`
		SELECT source, kind, from_status, to_status, provider_status, detail::text
		FROM payment_events WHERE payment_id = $1 ORDER BY created_at, id`, paymentID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []storedEvent
	for rows.Next() {
		var e storedEvent
		if err := rows.Scan(&e.Source, &e.Kind, &e.From, &e.To, &e.Provider, &e.Detail); err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func (f *fix) onlyThisDue(t *testing.T, id string) {
	t.Helper()
	if _, err := f.db.Exec(`
		UPDATE payments SET last_checked_at = $1
		WHERE id <> $2 AND status IN ('created', 'pending')`, time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), id); err != nil {
		t.Fatal(err)
	}
}

func payBody(gateway, ret string, total int64) string {
	raw, _ := json.Marshal(map[string]any{"gateway": gateway, "return_url": ret})
	_ = total
	return string(raw)
}

func orderBody() string {
	return `{"items":[{"id":"polera-negra","quantity":2}],"customer":{"email":"ana@example.com","name":"Ana Rojas"},"shipping":{"method":"delivery","address":{"line1":"Av. Siempre Viva 742","comuna":"Ñuñoa","region":"RM"}},"expected_total":29970}`
}

// echoGateway devuelve en el detalle lo que el test le pide, incluidas credenciales.
type echoGateway struct {
	id     string
	creds  map[string]string
	detail map[string]any
	state  payment.ProviderState
}

func (g echoGateway) ID() string    { return g.id }
func (g echoGateway) Label() string { return g.id }
func (g echoGateway) Create(context.Context, payment.GatewayConfig, payment.CreateInput) (payment.CreateResult, error) {
	return payment.CreateResult{ProviderRef: "echo-ref", RedirectURL: "http://localhost/echo"}, nil
}
func (g echoGateway) Fetch(context.Context, payment.GatewayConfig, string) (payment.ProviderState, error) {
	st := g.state
	st.Detail = g.detail
	return st, nil
}
func (g echoGateway) GatewayConfig(context.Context, string, bool) (payment.GatewayConfig, bool, error) {
	return payment.GatewayConfig{Credentials: g.creds}, true, nil
}
