package store_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

func init() {
	_ = inertia.Init(config.Config{})
}

func setupDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return db
}

func seedNamedOrg(t *testing.T, db *sql.DB, name string) (orgID, userID string) {
	t.Helper()
	orgID, userID = testdb.SeedOrg(t, db)
	if _, err := db.Exec(`UPDATE organizations SET name = $2 WHERE id = $1`, orgID, name); err != nil {
		t.Fatalf("rename org: %v", err)
	}
	return orgID, userID
}

func ownerCtx(orgID, userID string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID, Email: userID + "@test.local"})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleOwner})
}

func ownerScope(orgID, userID string) scope.Scope {
	return scope.Scope{OrgID: orgID, UserID: userID}
}

func newService(db *sql.DB) *store.Service {
	svc := store.NewService(store.NewPostgresRepository(db))
	svc.SetAudit(nil)
	return svc
}

var testSecret = []byte("test-secret-test-secret-test-secret")

type roleResolver struct{ role string }

func (r roleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role}, nil
}

func settingsRouter(svc *store.Service, role, userID string) http.Handler {
	h := store.NewHandler(svc, config.Config{Auth: config.AuthConfig{AppBaseURL: "http://localhost:8080"}})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: userID, Email: userID + "@test.local"})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	store.RegisterSettingsRoutes(r, h, roleResolver{role: role}, testSecret, false)
	return r
}

func settingsReq(method, path, orgID string, form url.Values) *http.Request {
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, testSecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	return req
}
