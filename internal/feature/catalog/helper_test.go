package catalog_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

func init() { _ = inertia.Init(config.Config{}) }

func setupDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return db
}

func newService(db *sql.DB) *catalog.Service {
	return catalog.NewService(catalog.NewPostgresRepository(db))
}

func ownerScope(orgID, userID string) scope.Scope {
	return scope.Scope{OrgID: orgID, UserID: userID}
}

func ownerCtx(orgID, userID string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleOwner})
}

func product(id, name string, price int64) catalog.Product {
	return catalog.Product{ID: id, Name: name, Price: amount.Minor(price)}
}

type roleResolver struct {
	role  string
	perms map[string]struct{}
}

func (r roleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role, Perms: r.perms}, nil
}

var testSecret = []byte("test-secret-test-secret-test-secret")

func panelRouter(svc *catalog.Service, role, userID string, perms map[string]struct{}) http.Handler {
	h := catalog.NewHandler(svc)
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: userID})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	r.Use(appmw.RequireOrgMember(roleResolver{role: role, perms: perms}, testSecret, false))
	catalog.RegisterRoutes(r, h)
	return r
}

func panelGet(path, orgID string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, testSecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	return req
}
