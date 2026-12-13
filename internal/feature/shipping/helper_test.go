package shipping_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func init() { _ = inertia.Init(config.Config{}) }

type env struct {
	db     *sql.DB
	svc    *shipping.Service
	stores *store.Service
	orgID  string
	userID string
}

func newEnv(t *testing.T) env {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	stores := store.NewService(store.NewPostgresRepository(db))
	svc := shipping.NewService(shipping.NewPostgresRepository(db), stores)
	svc.SetAudit(audit.NewRecorder(db))
	e := env{db: db, svc: svc, stores: stores, orgID: orgID, userID: userID}
	ctx, sc := e.ctx()
	if _, err := stores.Ensure(ctx, sc); err != nil {
		t.Fatalf("tienda: %v", err)
	}
	return e
}

func (e env) ctxWithRole(role string) (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: e.userID, Email: "ana@example.com"})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: e.orgID, UserID: e.userID, Role: role})
	return ctx, scope.Scope{OrgID: e.orgID, UserID: e.userID}
}

func (e env) ctx() (context.Context, scope.Scope) { return e.ctxWithRole(orgctx.RoleOwner) }

func rates(pairs ...string) []shipping.RateInput {
	var out []shipping.RateInput
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, shipping.RateInput{MaxWeightGrams: pairs[i], Price: pairs[i+1]})
	}
	return out
}

func input(name string, regions, comunas []string, r ...string) shipping.Input {
	return shipping.Input{Name: name, Regions: regions, Comunas: comunas, Rates: rates(r...)}
}

func (e env) create(t *testing.T, in shipping.Input) shipping.Zone {
	t.Helper()
	ctx, sc := e.ctx()
	z, err := e.svc.Create(ctx, sc, in)
	if err != nil {
		t.Fatalf("crear zona %q: %v", in.Name, err)
	}
	return z
}

func (e env) auditActions(t *testing.T) []string {
	t.Helper()
	rows, err := e.db.Query(`SELECT action FROM audit_log WHERE org_id = $1 ORDER BY occurred_at, id`, e.orgID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}
