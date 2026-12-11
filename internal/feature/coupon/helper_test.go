package coupon_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

type env struct {
	db     *sql.DB
	svc    *coupon.Service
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
	svc := coupon.NewService(coupon.NewPostgresRepository(db))
	svc.SetAudit(audit.NewRecorder(db))
	// order.Service es dueño de los usos; no necesita tienda ni catálogo para contarlos.
	svc.SetUsage(order.NewService(order.NewPostgresRepository(db), nil, nil))
	return env{db: db, svc: svc, orgID: orgID, userID: userID}
}

func (e env) ctx() (context.Context, scope.Scope) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: e.userID, Email: "ana@example.com"})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: e.orgID, UserID: e.userID, Role: orgctx.RoleOwner})
	return ctx, scope.Scope{OrgID: e.orgID, UserID: e.userID}
}

func (e env) create(t *testing.T, in coupon.Input) coupon.Coupon {
	t.Helper()
	ctx, sc := e.ctx()
	c, err := e.svc.Create(ctx, sc, in)
	if err != nil {
		t.Fatalf("crear cupón: %v", err)
	}
	return c
}

func percentInput(code string, value int64) coupon.Input {
	return coupon.Input{Code: code, Kind: coupon.KindPercent, Value: value}
}

// seedUse inserta un pedido mínimo del cupón, para contar usos sin pasar por el servicio de pedidos.
func (e env) seedUse(t *testing.T, couponID string, live bool, status string, expiresAt time.Time) {
	t.Helper()
	id := uuid.NewString()
	var number int64
	if err := e.db.QueryRow(`SELECT COALESCE(MAX(number), 0) + 1 FROM orders WHERE org_id = $1 AND livemode = $2`, e.orgID, live).Scan(&number); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	_, err := e.db.Exec(`
		INSERT INTO orders (id, org_id, livemode, number, token_hash, status, subtotal, discount_total,
			shipping_total, total, tax_included, customer_email, customer_name, shipping_method,
			created_at, updated_at, expires_at, coupon_id, coupon_code)
		VALUES ($1,$2,$3,$4,$5,$6,1000,100,0,900,144,'a@b.cl','Ana','pickup',$7,$7,$8,$9,'X')`,
		id, e.orgID, live, number, id, status, now, expiresAt.UTC(), couponID)
	if err != nil {
		t.Fatalf("seedUse: %v", err)
	}
}
