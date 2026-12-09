package ordermail_test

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

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/ordermail"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment/gateway/fake"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/Overrid3CL/opencarrito/internal/platform/server"
	"github.com/Overrid3CL/opencarrito/internal/platform/testutil"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

const returnURL = "http://localhost:4321/gracias"

type env struct {
	db      *sql.DB
	orders  *order.Service
	stores  *store.Service
	pay     *payment.Service
	mails   *ordermail.Service
	gw      *fake.Gateway
	orgID   string
	userID  string
	testKey string
	router  http.Handler
}

func newEnv(t *testing.T, notify string) *env {
	t.Helper()
	if err := inertia.Init(config.Config{}); err != nil {
		t.Fatal(err)
	}
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	stores := store.NewService(store.NewPostgresRepository(db))
	catalogs := catalog.NewService(catalog.NewPostgresRepository(db))
	orders := order.NewService(order.NewPostgresRepository(db), stores, catalogs)
	cfg := testConfig()
	gw := fake.New(appBase)
	reg := payment.NewRegistry()
	if err := reg.Register(payment.Registration{Gateway: gw, Config: gw}); err != nil {
		t.Fatal(err)
	}
	pay := payment.NewService(payment.NewPostgresRepository(db), orders, stores, reg, cfg)
	mails := ordermail.New(stores, orders, appBase)
	pay.OnPaid(mails.PaidHook)

	e := &env{
		db: db, orders: orders, stores: stores, pay: pay, mails: mails, gw: gw,
		orgID: orgID, userID: userID,
	}
	e.configure(t, notify)
	e.sync(t)
	ctx, _ := e.owner()
	testKey, _, err := stores.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	e.testKey = testKey
	e.router = e.fullRouter(t, cfg, reg)
	return e
}

func testConfig() config.Config {
	return config.Config{
		AppEnv:                     "development",
		RateLimitPerMin:            1000,
		PublicAPIRateLimitPerMin:   1000,
		PublicOrderRateLimitPerMin: 1000,
		Auth:                       config.AuthConfig{AppBaseURL: appBase},
		Session: config.SessionConfig{
			CSRFSecret: testutil.TestCSRFSecret(),
			Secret:     "test-session-secret-key-32bytes!!",
			TTL:        time.Hour,
		},
		WorkOS: config.WorkOSConfig{
			APIKey: "sk_test", ClientID: "client_test", RedirectURI: appBase + "/auth/callback",
		},
	}
}

func (e *env) fullRouter(t *testing.T, cfg config.Config, reg *payment.Registry) http.Handler {
	t.Helper()
	authFeature, err := auth.New(e.db, auth.Options{Config: cfg, Mailer: mail.NewNoopMailer()})
	if err != nil {
		t.Fatal(err)
	}
	orders := order.NewPublicHandler(e.orders)
	orders.SetPaymentStatusSource(e.pay)
	api := publicapi.New(e.stores, cfg)
	api.Gateways = reg
	api.Routes.Config = api.ServeConfig
	api.Routes.CreateOrder = orders.Create
	api.Routes.GetOrder = orders.Get
	pub := payment.NewPublicHandler(e.pay)
	api.Routes.CreatePayment = pub.Start
	api.Routes.PaymentReturn = pub.Return
	api.Routes.GatewayHook = pub.Hook
	return server.New(cfg, e.db, server.Features{
		Auth:      authFeature,
		PublicAPI: api,
		Payment:   &payment.Feature{Service: e.pay, Public: pub, Fake: e.gw},
	})
}

func (e *env) owner() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: e.userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: e.orgID, UserID: e.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: e.orgID, UserID: e.userID}
}

func (e *env) configure(t *testing.T, notify string) {
	t.Helper()
	ctx, sc := e.owner()
	if _, err := e.stores.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	if _, err := e.stores.Update(ctx, sc, store.UpdateInput{
		PublicName:         "Poleras Ñuñoa",
		NotificationEmail:  notify,
		DeliveryEnabled:    true,
		ShippingFlatCost:   "3990",
		PickupEnabled:      true,
		PickupInstructions: "Lunes a viernes de 10 a 18",
	}); err != nil {
		t.Fatal(err)
	}
}

func (e *env) sync(t *testing.T) {
	t.Helper()
	_, sc := e.owner()
	max := 5
	_, err := catalog.NewService(catalog.NewPostgresRepository(e.db)).Sync(context.Background(), sc, []catalog.Product{
		{ID: "polera-negra", Name: "Polera negra", Price: 12990, MaxQuantity: &max},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (e *env) place(t *testing.T) order.Order {
	t.Helper()
	o, _, err := e.orders.Create(context.Background(), publicapi.Principal{OrgID: e.orgID, Livemode: false}, order.CreateInput{
		Items:          []pricing.Line{{ProductID: "polera-negra", Quantity: 2}},
		Customer:       order.Customer{Email: "ana@example.com", Name: "Ana Rojas", Phone: "+56912345678"},
		ShippingMethod: "delivery",
		Address:        &order.Address{Line1: "Av. Siempre Viva 742", Comuna: "Ñuñoa", Region: "RM"},
		ExpectedTotal:  29970,
	})
	if err != nil {
		t.Fatal(err)
	}
	o.Items = nil
	return o
}

func (e *env) count(t *testing.T, orderID string) int {
	t.Helper()
	var n int
	err := e.db.QueryRow(`SELECT COUNT(*) FROM outbound_messages WHERE org_id = $1 AND reference_id = $2`, e.orgID, orderID).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *env) keys(t *testing.T, orderID string) []string {
	t.Helper()
	rows, err := e.db.Query(`
		SELECT idempotency_key FROM outbound_messages
		WHERE org_id = $1 AND reference_type = 'order' AND reference_id = $2
		ORDER BY idempotency_key`, e.orgID, orderID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			t.Fatal(err)
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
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

func orderJSON(email string) string {
	raw, err := json.Marshal(map[string]any{
		"items":    []any{map[string]any{"id": "polera-negra", "quantity": 2}},
		"customer": map[string]any{"email": email, "name": "Ana Rojas", "phone": "+56912345678"},
		"shipping": map[string]any{
			"method":  "delivery",
			"address": map[string]any{"line1": "Av. Siempre Viva 742", "comuna": "Ñuñoa", "region": "RM"},
		},
		"expected_total": 29970,
	})
	if err != nil {
		panic(err)
	}
	return string(raw)
}
