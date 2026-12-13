package publicapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

type apiErrorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) apiErrorBody {
	t.Helper()
	var body apiErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v body %s", err, rec.Body.String())
	}
	return body
}

func mount(t *testing.T, svc *store.Service, cfg config.Config, routes Routes) http.Handler {
	t.Helper()
	f := New(svc, cfg)
	f.Routes = routes
	if f.Routes.Config == nil && svc != nil {
		f.Routes.Config = f.ServeConfig
	}
	if f.Routes.Comunas == nil {
		f.Routes.Comunas = ServeComunas
	}
	r := chi.NewRouter()
	Mount(r, f, nil)
	return r
}

func do(h http.Handler, method, path, key, origin string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	if key != "" {
		req.Header.Set(KeyHeader, key)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type readyStore struct {
	db               *sql.DB
	svc              *store.Service
	orgID, userID    string
	testKey, liveKey string
}

func openReadyStore(t *testing.T, name string) readyStore {
	t.Helper()
	db := testdb.Open(t)
	// No se puede usar migrateall.Catalog aquí: order importa publicapi y
	// migrateall importa order, así que este paquete de tests entraría en ciclo.
	migrations := append(auth.Migrations(), organization.Migrations(db)...)
	migrations = append(migrations, store.Migrations()...)
	if err := database.RunMigrations(db, migrations); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	if _, err := db.Exec(`UPDATE organizations SET name = $2 WHERE id = $1`, orgID, name); err != nil {
		t.Fatal(err)
	}
	svc := store.NewService(store.NewPostgresRepository(db))
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleOwner})
	sc := scope.Scope{OrgID: orgID, UserID: userID}
	if _, err := svc.Ensure(ctx, sc); err != nil {
		t.Fatal(err)
	}
	testKey, liveKey, err := svc.ActiveKeys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	return readyStore{db: db, svc: svc, orgID: orgID, userID: userID, testKey: testKey, liveKey: liveKey}
}

func (s readyStore) ctx() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: s.userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: s.orgID, UserID: s.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: s.orgID, UserID: s.userID}
}
