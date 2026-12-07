package publiclink_test

// Integration tests against PostgreSQL (skipped when the test database is not
// available), including the cross-tenant isolation checks required for every
// feature with organization data (pattern: internal/feature/client/isolation_test.go).

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	plink "github.com/Overrid3CL/opencarrito/internal/platform/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

// docResolver: resources "res-<org>" belong to <org>.
type docResolver struct{}

func (docResolver) Type() string { return "doc" }

func (docResolver) Lookup(_ context.Context, sc scope.Scope, id string) (string, error) {
	if id != "res-"+sc.OrgID {
		return "", publiclink.ErrNotFound
	}
	return "Documento", nil
}

func (docResolver) Render(_ context.Context, l publiclink.Link) (publiclink.Page, error) {
	if l.ResourceID != "res-"+l.OrgID {
		return publiclink.Page{}, publiclink.ErrResourceUnavailable
	}
	return publiclink.Page{Component: "PublicLink/Doc", Props: map[string]any{"id": l.ResourceID}}, nil
}

type env struct {
	db         *sql.DB
	repo       *publiclink.PostgresRepository
	svc        *publiclink.Service
	rec        *audit.Recorder
	orgA, orgB string
	userA      string
	userB      string
}

func ctxFor(orgID, userID, role string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: role})
}

func setup(t *testing.T) env {
	t.Helper()
	db := testdb.OpenTest(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgA, userA := testdb.SeedOrg(t, db)
	orgB, userB := testdb.SeedOrg(t, db)
	repo := publiclink.NewPostgresRepository(db)
	rec := audit.NewRecorder(db)
	svc := publiclink.NewService(repo, publiclink.Options{BaseURL: "https://app.test", MaxDays: 30, Audit: rec})
	svc.MustRegisterResolver(docResolver{})
	return env{db: db, repo: repo, svc: svc, rec: rec, orgA: orgA, orgB: orgB, userA: userA, userB: userB}
}

func TestPostgres_TheRawTokenIsNeverPersisted(t *testing.T) {
	e := setup(t)
	c, err := e.svc.Create(ctxFor(e.orgA, e.userA, "owner"),
		publiclink.CreateInput{ResourceType: "doc", ResourceID: "res-" + e.orgA, Duration: "7d"})
	if err != nil {
		t.Fatal(err)
	}
	var stored string
	if err := e.db.QueryRow(`SELECT token_hash FROM public_links WHERE id = $1`, c.Link.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != plink.Hash(c.Token) || stored == c.Token {
		t.Fatalf("stored value %q is not the hash of the token", stored)
	}
	// No column of the row holds the token (searches the whole row as text).
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM public_links l WHERE l::text LIKE '%' || $1 || '%'`, c.Token).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("the raw token appears in public_links")
	}
	// ...nor in the audit trail.
	rows, _, _ := e.rec.List(context.Background(), audit.Filter{OrgID: e.orgA, Action: audit.ActionPublicLinkCreated})
	if len(rows) != 1 {
		t.Fatalf("audit rows = %d", len(rows))
	}
	for k, v := range rows[0].Metadata {
		if s, ok := v.(string); ok && (strings.Contains(s, c.Token) || s == stored) {
			t.Fatalf("audit metadata %q leaks the credential", k)
		}
	}
}

func TestPostgres_ResolveLifecycle(t *testing.T) {
	e := setup(t)
	ctx := ctxFor(e.orgA, e.userA, "admin")
	c, err := e.svc.Create(ctx, publiclink.CreateInput{ResourceType: "doc", ResourceID: "res-" + e.orgA, Duration: "1d"})
	if err != nil {
		t.Fatal(err)
	}
	page, err := e.svc.Resolve(context.Background(), c.Token)
	if err != nil || page.Props["id"] != "res-"+e.orgA {
		t.Fatalf("resolve: %+v %v", page, err)
	}
	if meta, _ := page.Props["publicLink"].(map[string]any); meta["organizationName"] == "" {
		t.Fatalf("missing organization name: %v", page.Props)
	}
	links, err := e.svc.ListForResource(ctx, "doc", "res-"+e.orgA)
	if err != nil || len(links) != 1 || links[0].UseCount != 1 || links[0].LastUsedAt == nil {
		t.Fatalf("usage not recorded: %+v %v", links, err)
	}

	if err := e.svc.Revoke(ctx, c.Link.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Revoke(ctx, c.Link.ID); err != nil {
		t.Fatalf("second revoke: %v", err)
	}
	if _, err := e.svc.Resolve(context.Background(), c.Token); err != publiclink.ErrUnavailable {
		t.Fatalf("revoked: %v", err)
	}

	// Expiry: move the clock past the 1-day lifetime on a fresh link.
	c2, _ := e.svc.Create(ctx, publiclink.CreateInput{ResourceType: "doc", ResourceID: "res-" + e.orgA, Duration: "1d"})
	e.svc.SetClock(func() time.Time { return time.Now().Add(25 * time.Hour) })
	if _, err := e.svc.Resolve(context.Background(), c2.Token); err != publiclink.ErrUnavailable {
		t.Fatalf("expired: %v", err)
	}

	// Revoking twice is audited once.
	rows, _, _ := e.rec.List(context.Background(), audit.Filter{OrgID: e.orgA, Action: audit.ActionPublicLinkRevoked})
	if len(rows) != 1 || rows[0].EntityID != c.Link.ID || rows[0].ActorID != e.userA {
		t.Fatalf("revoke audit rows: %+v", rows)
	}
}

func TestPostgres_IsolationBetweenOrganizations(t *testing.T) {
	e := setup(t)
	ctxA := ctxFor(e.orgA, e.userA, "owner")
	ctxB := ctxFor(e.orgB, e.userB, "owner")
	resA, resB := "res-"+e.orgA, "res-"+e.orgB

	linkA, err := e.svc.Create(ctxA, publiclink.CreateInput{ResourceType: "doc", ResourceID: resA, Duration: "7d"})
	if err != nil {
		t.Fatal(err)
	}
	linkB, err := e.svc.Create(ctxB, publiclink.CreateInput{ResourceType: "doc", ResourceID: resB, Duration: "7d"})
	if err != nil {
		t.Fatal(err)
	}

	// A cannot create a link to B's resource (answers like a missing one).
	if _, err := e.svc.Create(ctxA, publiclink.CreateInput{ResourceType: "doc", ResourceID: resB, Duration: "7d"}); !errors.Is(err, publiclink.ErrNotFound) {
		t.Fatalf("A creating a link to B's resource: %v", err)
	}
	// A cannot list B's links, even naming B's resource id.
	if links, err := e.svc.ListForResource(ctxA, "doc", resB); err != nil || len(links) != 0 {
		t.Fatalf("A listing B's links: %v %v", links, err)
	}
	// A cannot revoke B's link, and B's link keeps working.
	if err := e.svc.Revoke(ctxA, linkB.Link.ID); !errors.Is(err, publiclink.ErrNotFound) {
		t.Fatalf("A revoking B's link: %v", err)
	}
	if _, err := e.svc.Resolve(context.Background(), linkB.Token); err != nil {
		t.Fatalf("B's link must be untouched: %v", err)
	}
	var revoked sql.NullTime
	_ = e.db.QueryRow(`SELECT revoked_at FROM public_links WHERE id = $1`, linkB.Link.ID).Scan(&revoked)
	if revoked.Valid {
		t.Fatal("B's link was revoked by A")
	}
	// Each link resolves to its own organization's resource only.
	pa, _ := e.svc.Resolve(context.Background(), linkA.Token)
	pb, _ := e.svc.Resolve(context.Background(), linkB.Token)
	if pa.Props["id"] != resA || pb.Props["id"] != resB {
		t.Fatalf("cross-org resolution: %v / %v", pa.Props["id"], pb.Props["id"])
	}
	// Repository level: the scope is the filter, not the id alone.
	if _, _, err := e.repo.Revoke(context.Background(), scope.Scope{OrgID: e.orgA}, linkB.Link.ID, time.Now()); !errors.Is(err, publiclink.ErrNotFound) {
		t.Fatalf("repo revoke across orgs: %v", err)
	}
}

func TestPostgres_CleanupRemovesOnlyOldDeadLinks(t *testing.T) {
	e := setup(t)
	now := time.Now().UTC()
	insert := func(id string, expires time.Time, revoked *time.Time) {
		t.Helper()
		if _, err := e.db.Exec(`INSERT INTO public_links (id, org_id, resource_type, resource_id, token_hash, created_at, expires_at, revoked_at)
			VALUES ($1,$2,'doc','x',$3,$4,$5,$6)`, id, e.orgA, id+"-hash", now.Add(-200*24*time.Hour), expires, revoked); err != nil {
			t.Fatal(err)
		}
	}
	old := now.Add(-60 * 24 * time.Hour)
	recent := now.Add(-2 * 24 * time.Hour)
	insert("pl-live", now.Add(24*time.Hour), nil)
	insert("pl-expired-old", old, nil)
	insert("pl-expired-recent", recent, nil)
	insert("pl-revoked-old", now.Add(24*time.Hour), &old)
	insert("pl-revoked-recent", now.Add(24*time.Hour), &recent)

	n, err := publiclink.RunCleanup(context.Background(), e.db, now)
	if err != nil {
		t.Fatal(err)
	}
	if n < 2 {
		t.Fatalf("deleted %d, want at least the 2 old dead links", n)
	}
	exists := func(id string) bool {
		var c int
		_ = e.db.QueryRow(`SELECT COUNT(*) FROM public_links WHERE id = $1`, id).Scan(&c)
		return c == 1
	}
	for id, want := range map[string]bool{
		"pl-live": true, "pl-expired-recent": true, "pl-revoked-recent": true,
		"pl-expired-old": false, "pl-revoked-old": false,
	} {
		if exists(id) != want {
			t.Errorf("%s: exists=%v want %v", id, exists(id), want)
		}
	}
	if jobs := publiclink.CleanupJobs(e.db); len(jobs) != 1 || jobs[0].Name != "publiclink.cleanup" {
		t.Fatalf("jobs = %+v", jobs)
	}
}

func TestPostgres_OrganizationDeletionCascades(t *testing.T) {
	e := setup(t)
	orgC, userC := testdb.SeedOrg(t, e.db)
	if _, err := e.svc.Create(ctxFor(orgC, userC, "owner"),
		publiclink.CreateInput{ResourceType: "doc", ResourceID: "res-" + orgC, Duration: "1d"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`DELETE FROM organizations WHERE id = $1`, orgC); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = e.db.QueryRow(`SELECT COUNT(*) FROM public_links WHERE org_id = $1`, orgC).Scan(&n)
	if n != 0 {
		t.Fatalf("%d links survived their organization", n)
	}
}
