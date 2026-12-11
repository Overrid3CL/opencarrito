package order_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

func maxPtr(n int) *int { return &n }

type fixture struct {
	db       *sql.DB
	svc      *order.Service
	stores   *store.Service
	catalogs *catalog.Service
	coupons  *coupon.Service
	orgID    string
	userID   string
	testKey  string
	liveKey  string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	stores := store.NewService(store.NewPostgresRepository(db))
	catalogs := catalog.NewService(catalog.NewPostgresRepository(db))
	coupons := coupon.NewService(coupon.NewPostgresRepository(db))
	svc := order.NewService(order.NewPostgresRepository(db), stores, catalogs)
	svc.SetCoupons(coupons)
	coupons.SetUsage(svc)
	f := fixture{db: db, svc: svc, stores: stores, catalogs: catalogs, coupons: coupons, orgID: orgID, userID: userID}
	f.configureStore(t, true, "3990", false)
	f.sync(t, negra(), blanca())
	ctx, _ := f.owner()
	testKey, liveKey, err := stores.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	f.testKey = testKey
	f.liveKey = liveKey
	return f
}

func (f fixture) owner() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: f.userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: f.orgID, UserID: f.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: f.orgID, UserID: f.userID}
}

func (f fixture) configureStore(t *testing.T, delivery bool, cost string, pickup bool) {
	t.Helper()
	ctx, sc := f.owner()
	if _, err := f.stores.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	if _, err := f.stores.Update(ctx, sc, store.UpdateInput{
		PublicName: "Poleras Ñuñoa", DeliveryEnabled: delivery, ShippingFlatCost: cost, PickupEnabled: pickup,
	}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) sync(t *testing.T, products ...catalog.Product) {
	t.Helper()
	_, sc := f.owner()
	if _, err := f.catalogs.Sync(context.Background(), sc, products); err != nil {
		t.Fatal(err)
	}
}

func negra() catalog.Product {
	return catalog.Product{ID: "polera-negra", Name: "Polera negra", Price: 12990, MaxQuantity: maxPtr(5)}
}

func blanca() catalog.Product {
	return catalog.Product{ID: "polera-blanca", Name: "Polera blanca", Price: 11990}
}

func (f fixture) principal(live bool) publicapi.Principal {
	return publicapi.Principal{OrgID: f.orgID, Livemode: live, OriginHost: "polerasnunoa.cl"}
}

func input(id string, qty int, method string, total int64) order.CreateInput {
	in := order.CreateInput{
		Items:          []pricing.Line{{ProductID: id, Quantity: qty}},
		Customer:       order.Customer{Email: "ana@example.com", Name: "Ana Rojas", Phone: "+56912345678"},
		ShippingMethod: method,
		ExpectedTotal:  amount.Minor(total),
	}
	if method == "delivery" {
		in.Address = &order.Address{Line1: "Av. Siempre Viva 742", Line2: "Depto 12", Comuna: "Ñuñoa", Region: "RM"}
	}
	return in
}

func (f fixture) router(orderPerMin int) http.Handler {
	return f.routerWithLimits(orderPerMin, 1000)
}

func (f fixture) routerWithLimits(orderPerMin, quotePerMin int) http.Handler {
	h := order.NewPublicHandler(f.svc)
	api := publicapi.New(f.stores, config.Config{
		PublicAPIRateLimitPerMin:   1000,
		PublicOrderRateLimitPerMin: orderPerMin,
		PublicQuoteRateLimitPerMin: quotePerMin,
	})
	api.Routes.CreateQuote = h.Quote
	api.Routes.CreateOrder = h.Create
	api.Routes.GetOrder = h.Get
	r := chi.NewRouter()
	publicapi.Mount(r, api, nil)
	return r
}

func do(h http.Handler, method, path, key, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if key != "" {
		req.Header.Set(publicapi.KeyHeader, key)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

func cloneMap(in map[string]any) map[string]any {
	raw, err := json.Marshal(in)
	if err != nil {
		panic(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(err)
	}
	return out
}

func hasItemCode(t *testing.T, rec *httptest.ResponseRecorder, id, code string) bool {
	t.Helper()
	var got struct {
		Error struct {
			Items []struct {
				ID   string `json:"id"`
				Code string `json:"code"`
			} `json:"items"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, it := range got.Error.Items {
		if it.ID == id && it.Code == code {
			return true
		}
	}
	return false
}

const orderBody = `{
  "items": [{"id": "polera-negra", "quantity": 2}],
  "customer": {"email": "ana@example.com", "name": "Ana Rojas", "phone": "+56912345678"},
  "shipping": {"method": "delivery", "address": {"line1": "Av. Siempre Viva 742", "line2": "Depto 12", "comuna": "Ñuñoa", "region": "RM"}},
  "expected_total": 29970
}`
