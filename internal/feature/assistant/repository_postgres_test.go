package assistant

import (
	"context"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

// No se puede usar migrateall.Catalog aquí (importa assistant: ciclo); se aplican
// solo las migraciones de las que depende assistant_usages.
func openRepo(t *testing.T) (*PostgresRepository, func(orgID, userID string) context.Context, string, string, string, string) {
	t.Helper()
	db := testdb.OpenTest(t)
	all := append(auth.Migrations(), organization.Migrations(db)...)
	all = append(all, audit.Migrations()...)
	all = append(all, Migrations()...)
	if err := database.RunMigrations(db, all); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgA, userA := testdb.SeedOrg(t, db)
	orgB, userB := testdb.SeedOrg(t, db)
	ctxFn := func(orgID, userID string) context.Context {
		ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
		return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleAdmin})
	}
	return NewPostgresRepository(db), ctxFn, orgA, userA, orgB, userB
}

func TestPostgresRepository_InsertAndCountIsolatedByOrg(t *testing.T) {
	repo, ctxFor, orgA, userA, orgB, userB := openRepo(t)
	ctxA, ctxB := ctxFor(orgA, userA), ctxFor(orgB, userB)
	now := time.Date(2026, time.March, 15, 12, 0, 0, 0, time.UTC)
	from, to := periodBounds(now)

	for i := 0; i < 3; i++ {
		if err := repo.InsertUsage(ctxA, UsageRecord{UseCase: "client_summary", InputTokens: 10, OutputTokens: 5, CreatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.InsertUsage(ctxB, UsageRecord{UseCase: "client_summary", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}

	if n, err := repo.CountUsage(ctxA, from, to); err != nil || n != 3 {
		t.Fatalf("org A count = %d err=%v, want 3", n, err)
	}
	if n, err := repo.CountUsage(ctxB, from, to); err != nil || n != 1 {
		t.Fatalf("org B count = %d err=%v, want 1", n, err)
	}
}

func TestPostgresRepository_IgnoresForgedOrgInRecordAndFiltersPeriod(t *testing.T) {
	repo, ctxFor, orgA, userA, orgB, userB := openRepo(t)
	ctxA, ctxB := ctxFor(orgA, userA), ctxFor(orgB, userB)
	now := time.Date(2026, time.March, 15, 12, 0, 0, 0, time.UTC)
	from, to := periodBounds(now)

	// OrgID/UserID del registro se ignoran: manda el contexto.
	if err := repo.InsertUsage(ctxA, UsageRecord{OrgID: orgB, UserID: userB, UseCase: "x", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	// Un uso del mes anterior no cuenta en el período.
	if err := repo.InsertUsage(ctxA, UsageRecord{UseCase: "x", CreatedAt: now.AddDate(0, -1, 0)}); err != nil {
		t.Fatal(err)
	}
	if n, _ := repo.CountUsage(ctxB, from, to); n != 0 {
		t.Fatalf("org B must not see org A usage, got %d", n)
	}
	if n, _ := repo.CountUsage(ctxA, from, to); n != 1 {
		t.Fatalf("org A current month = %d, want 1", n)
	}
	if n, _ := repo.CountUsage(ctxA, from.AddDate(0, -1, 0), to); n != 2 {
		t.Fatalf("two-month window = %d, want 2", n)
	}
}

func TestPostgresRepository_RequiresScope(t *testing.T) {
	repo, _, _, _, _, _ := openRepo(t)
	if err := repo.InsertUsage(context.Background(), UsageRecord{UseCase: "x"}); err == nil {
		t.Error("insert without scope must fail")
	}
	if _, err := repo.CountUsage(context.Background(), time.Now(), time.Now()); err == nil {
		t.Error("count without scope must fail")
	}
}

func TestPostgresRepository_ServiceEndToEnd(t *testing.T) {
	repo, ctxFor, orgA, userA, orgB, userB := openRepo(t)
	svc := NewService(repo, ServiceOptions{LLM: NewFakeLLM(), Caps: FixedCap(1)})
	svc.RegisterSource(&stubSource{uc: UseCaseClientSummary, c: Context{Sections: []Section{{Heading: "H", Lines: []string{"l"}}}}})

	if _, err := svc.Generate(ctxFor(orgA, userA), UseCaseClientSummary, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Generate(ctxFor(orgA, userA), UseCaseClientSummary, "c1"); err != ErrCapReached {
		t.Fatalf("org A second use: %v", err)
	}
	if _, err := svc.Generate(ctxFor(orgB, userB), UseCaseClientSummary, "c1"); err != nil {
		t.Fatalf("org B must keep its own cap: %v", err)
	}
	st, err := svc.Status(ctxFor(orgA, userA))
	if err != nil || st.Used != 1 || st.Limit != 1 || !st.Enabled {
		t.Fatalf("status=%+v err=%v", st, err)
	}
}
