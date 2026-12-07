package admin_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/admin"
	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

// fixture seeds two organizations, five users and their subscriptions under a
// unique tag so the tests can filter to exactly their own rows even when the
// shared test database contains other data.
type fixture struct {
	tag        string
	db         *sql.DB
	repo       *admin.PostgresRepository
	ownerID    string // owner of orgA, platform admin
	memberID   string
	lockedID   string
	orphanID   string // no organization
	orgA, orgB string
}

func setup(t *testing.T) fixture {
	t.Helper()
	db := testdb.OpenTest(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	tag := "adm" + strings.ReplaceAll(uuid.NewString(), "-", "")[:10]
	f := fixture{tag: tag, db: db, repo: admin.NewPostgresRepository(db)}
	now := time.Now().UTC()

	user := func(local, role string, verified bool, locked *time.Time) string {
		id := uuid.NewString()
		var ver any
		if verified {
			ver = now
		}
		if _, err := db.Exec(
			`INSERT INTO users (id, email, password_hash, role, display_name, email_verified_at, locked_until, created_at, workos_user_id)
			 VALUES ($1,$2,'',$3,$4,$5,$6,$7,NULL)`,
			id, local+"-"+tag+"@test.local", role, "Nombre "+local, ver, locked, now,
		); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		return id
	}
	lock := now.Add(time.Hour)
	f.ownerID = user("owner", "admin", true, nil)
	f.memberID = user("member", "user", true, nil)
	f.lockedID = user("locked", "user", false, &lock)
	f.orphanID = user("orphan", "user", true, nil)

	org := func(name string, creator string, modules string) string {
		id := uuid.NewString()
		if _, err := db.Exec(
			`INSERT INTO organizations (id, name, slug, created_by, created_at, updated_at, enabled_modules)
			 VALUES ($1,$2,$3,$4,$5,$5,$6::jsonb)`,
			id, name+" "+tag, strings.ToLower(name)+"-"+tag, creator, now, modules,
		); err != nil {
			t.Fatalf("seed org: %v", err)
		}
		return id
	}
	f.orgA = org("Alfa", f.ownerID, `["quotes","inventory"]`)
	f.orgB = org("Beta", f.ownerID, `[]`)

	member := func(orgID, userID, role string) {
		if _, err := db.Exec(
			`INSERT INTO organization_members (id, organization_id, user_id, role, created_at) VALUES ($1,$2,$3,$4,$5)`,
			uuid.NewString(), orgID, userID, role, now,
		); err != nil {
			t.Fatalf("seed member: %v", err)
		}
	}
	member(f.orgA, f.ownerID, "owner")
	member(f.orgA, f.memberID, "member")
	member(f.orgA, f.lockedID, "admin")
	member(f.orgB, f.memberID, "owner")

	// Subscription and 2FA features removed
	seen := now.Add(-2 * time.Hour)
	if _, err := db.Exec(
		`INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_seen_at) VALUES ($1,$2,$3,$4,$5,$5)`,
		uuid.NewString(), f.memberID, uuid.NewString(), now.Add(time.Hour), seen); err != nil {
		t.Fatalf("seed session: %v", err)
	}

	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM organizations WHERE id IN ($1,$2)`, f.orgA, f.orgB)
		_, _ = db.Exec(`DELETE FROM users WHERE email LIKE '%' || $1 || '@test.local'`, tag)
	})
	return f
}

func TestRepository_ListOrganizations_SearchAndPaginate(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	items, total, err := f.repo.ListOrganizations(ctx, admin.ListFilter{Query: f.tag, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("total=%d items=%d want 2/2", total, len(items))
	}
	byName := map[string]admin.OrgRow{}
	for _, o := range items {
		byName[o.Name] = o
	}
	a := byName["Alfa "+f.tag]
	if a.MemberCount != 3 {
		t.Fatalf("org A row: %+v", a)
	}
	if b := byName["Beta "+f.tag]; b.MemberCount != 1 {
		t.Fatalf("org B row: %+v", b)
	}

	// Pagination: one per page, total stays 2, pages differ.
	p1, total, _ := f.repo.ListOrganizations(ctx, admin.ListFilter{Query: f.tag, Page: 1, PageSize: 1})
	p2, _, _ := f.repo.ListOrganizations(ctx, admin.ListFilter{Query: f.tag, Page: 2, PageSize: 1})
	p3, _, _ := f.repo.ListOrganizations(ctx, admin.ListFilter{Query: f.tag, Page: 3, PageSize: 1})
	if total != 2 || len(p1) != 1 || len(p2) != 1 || p1[0].ID == p2[0].ID || len(p3) != 0 {
		t.Fatalf("pagination: total=%d p1=%d p2=%d p3=%d", total, len(p1), len(p2), len(p3))
	}

	// LIKE metacharacters are literal.
	_, total, _ = f.repo.ListOrganizations(ctx, admin.ListFilter{Query: "%", Page: 1, PageSize: 10})
	var literal int
	_ = f.db.QueryRow(`SELECT COUNT(*) FROM organizations WHERE name LIKE '%\%%' OR slug LIKE '%\%%'`).Scan(&literal)
	if total != literal {
		t.Fatalf("'%%' must be matched literally: total=%d literal=%d", total, literal)
	}
}

func TestRepository_ListUsers(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	items, total, err := f.repo.ListUsers(ctx, admin.ListFilter{Query: f.tag, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 4 || len(items) != 4 {
		t.Fatalf("total=%d items=%d want 4", total, len(items))
	}
	by := map[string]admin.UserRow{}
	for _, u := range items {
		by[u.ID] = u
	}
	m := by[f.memberID]
	if !m.EmailVerified || m.OrganizationCount != 2 || m.LastActivityAt == nil || m.Locked(time.Now()) {
		t.Fatalf("member row: %+v", m)
	}
	l := by[f.lockedID]
	if l.EmailVerified || !l.Locked(time.Now()) || l.OrganizationCount != 1 {
		t.Fatalf("locked row: %+v", l)
	}
	if o := by[f.orphanID]; o.OrganizationCount != 0 || o.LastActivityAt != nil {
		t.Fatalf("orphan row: %+v", o)
	}
	if by[f.ownerID].Role != "admin" {
		t.Fatalf("owner should be platform admin: %+v", by[f.ownerID])
	}

	// Search by display name too (case-insensitive).
	_, total, _ = f.repo.ListUsers(ctx, admin.ListFilter{Query: "NOMBRE LOCKED", Page: 1, PageSize: 10})
	if total < 1 {
		t.Fatalf("display name search found %d", total)
	}
	// Pagination.
	p, total, _ := f.repo.ListUsers(ctx, admin.ListFilter{Query: f.tag, Page: 2, PageSize: 3})
	if total != 4 || len(p) != 1 {
		t.Fatalf("page 2: total=%d len=%d", total, len(p))
	}
}

func TestRepository_GetOrganization(t *testing.T) {
	f := setup(t)
	d, err := f.repo.GetOrganization(context.Background(), f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if d.Org.Name != "Alfa "+f.tag || d.CreatedByEmail != "owner-"+f.tag+"@test.local" {
		t.Fatalf("detail: %+v", d)
	}
	if len(d.Members) != 3 || d.Members[0].Role != "owner" || d.Members[1].Role != "admin" || d.Members[2].Role != "member" {
		t.Fatalf("members should be ordered owner/admin/member: %+v", d.Members)
	}
	if d.Members[0].PlatformRole != "admin" || d.Members[2].PlatformRole != "user" {
		t.Fatalf("platform roles: %+v", d.Members)
	}
	if len(d.EnabledModules) != 2 || d.EnabledModules[0] != "quotes" {
		t.Fatalf("modules: %+v", d.EnabledModules)
	}

	if _, err := f.repo.GetOrganization(context.Background(), uuid.NewString()); !errors.Is(err, admin.ErrNotFound) {
		t.Fatalf("missing org: %v", err)
	}
}

func TestRepository_UnlockUser(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if err := f.repo.UnlockUser(ctx, f.lockedID); err != nil {
		t.Fatal(err)
	}
	var locked sql.NullTime
	_ = f.db.QueryRow(`SELECT locked_until FROM users WHERE id = $1`, f.lockedID).Scan(&locked)
	if locked.Valid {
		t.Fatalf("unlock should clear lock: locked=%v", locked)
	}
	if err := f.repo.UnlockUser(ctx, uuid.NewString()); !errors.Is(err, admin.ErrNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}

func TestRepository_IsPlatformAdminAndGetUser(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if ok, err := f.repo.IsPlatformAdmin(ctx, f.ownerID); err != nil || !ok {
		t.Fatalf("owner is admin: ok=%v err=%v", ok, err)
	}
	if ok, _ := f.repo.IsPlatformAdmin(ctx, f.memberID); ok {
		t.Fatal("member is not admin")
	}
	if ok, _ := f.repo.IsPlatformAdmin(ctx, uuid.NewString()); ok {
		t.Fatal("unknown user is not admin")
	}
	u, err := f.repo.GetUser(ctx, f.memberID)
	if err != nil || u.Role != "user" || u.Email != "member-"+f.tag+"@test.local" {
		t.Fatalf("GetUser: %+v %v", u, err)
	}
	if _, err := f.repo.GetUser(ctx, uuid.NewString()); !errors.Is(err, admin.ErrNotFound) {
		t.Fatalf("unknown: %v", err)
	}
}

func TestRepository_Overview(t *testing.T) {
	f := setup(t)
	ov, err := f.repo.Overview(context.Background(), time.Now().Add(-time.Hour), 5)
	if err != nil {
		t.Fatal(err)
	}
	if ov.Organizations < 2 || ov.Users < 4 || ov.LockedUsers < 1 || ov.NewOrganizations < 2 || ov.NewUsers < 4 {
		t.Fatalf("totals too low: %+v", ov)
	}
	if len(ov.RecentOrganizations) == 0 || len(ov.RecentOrganizations) > 5 || len(ov.RecentUsers) == 0 || len(ov.RecentUsers) > 5 {
		t.Fatalf("recent lists: %d orgs %d users", len(ov.RecentOrganizations), len(ov.RecentUsers))
	}
}

// Support sessions are persisted with the admin who opened them and are removed
// together with that admin (sessions.impersonator_id ... ON DELETE CASCADE).
func TestPostgresSessions_ImpersonationRoundTrip(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	sessions := auth.NewPostgresSessionRepository(f.db)
	expires := time.Now().UTC().Add(time.Hour)

	hash := uuid.NewString()
	rec, err := sessions.CreateImpersonation(ctx, f.memberID, f.ownerID, hash, "203.0.113.7", "ua", expires)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sessions.FindByTokenHash(ctx, hash)
	if err != nil || got.ID != rec.ID || got.UserID != f.memberID || got.ImpersonatorID != f.ownerID {
		t.Fatalf("find: %+v err=%v", got, err)
	}
	// Normal sessions have no impersonator.
	plain, _ := sessions.Create(ctx, f.memberID, uuid.NewString(), "", "", expires)
	if p, _ := sessions.FindByTokenHash(ctx, hashOf(t, f.db, plain.ID)); p.ImpersonatorID != "" {
		t.Fatalf("plain session must not carry an impersonator: %+v", p)
	}
	// Revoked sessions are not found.
	if err := sessions.Revoke(ctx, rec.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.FindByTokenHash(ctx, hash); err == nil {
		t.Fatal("revoked support session must not be found")
	}

	// Deleting the admin removes the support sessions they opened.
	h2 := uuid.NewString()
	if _, err := sessions.CreateImpersonation(ctx, f.memberID, f.ownerID, h2, "", "", expires); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`DELETE FROM organizations WHERE created_by = $1`, f.ownerID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`DELETE FROM users WHERE id = $1`, f.ownerID); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.FindByTokenHash(ctx, h2); err == nil {
		t.Fatal("support session must disappear with its admin")
	}
}

func hashOf(t *testing.T, db *sql.DB, sessionID string) string {
	t.Helper()
	var h string
	if err := db.QueryRow(`SELECT token_hash FROM sessions WHERE id = $1`, sessionID).Scan(&h); err != nil {
		t.Fatal(err)
	}
	return h
}

func orgNames(t *testing.T, f fixture, filter admin.ListFilter) []string {
	t.Helper()
	filter.Query, filter.Page, filter.PageSize = f.tag, 1, 10
	items, _, err := f.repo.ListOrganizations(context.Background(), filter)
	if err != nil {
		t.Fatalf("ListOrganizations(%+v): %v", filter, err)
	}
	out := make([]string, len(items))
	for i, o := range items {
		out[i] = strings.TrimSuffix(o.Name, " "+f.tag)
	}
	return out
}

func TestRepository_ListOrganizations_Sort(t *testing.T) {
	f := setup(t)
	cases := []struct {
		name   string
		filter admin.ListFilter
		want   []string
	}{
		{"nombre asc", admin.ListFilter{Sort: "name", SortDir: "asc"}, []string{"Alfa", "Beta"}},
		{"nombre desc", admin.ListFilter{Sort: "name", SortDir: "desc"}, []string{"Beta", "Alfa"}},
		{"miembros asc", admin.ListFilter{Sort: "members", SortDir: "asc"}, []string{"Beta", "Alfa"}},
		{"miembros desc", admin.ListFilter{Sort: "members", SortDir: "desc"}, []string{"Alfa", "Beta"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := orgNames(t, f, tc.filter)
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestRepository_ListOrganizations_SortNoPermitidaCaeAlDefecto(t *testing.T) {
	f := setup(t)
	want := orgNames(t, f, admin.ListFilter{})
	for _, bad := range []string{"slug", "o.name; DROP TABLE organizations", "1", "email"} {
		got := orgNames(t, f, admin.ListFilter{Sort: bad, SortDir: "asc"})
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("sort=%q: got %v want %v", bad, got, want)
		}
	}
}

func TestRepository_ListUsers_Sort(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	list := func(filter admin.ListFilter) []admin.UserRow {
		filter.Query, filter.Page, filter.PageSize = f.tag, 1, 10
		items, _, err := f.repo.ListUsers(ctx, filter)
		if err != nil {
			t.Fatalf("ListUsers(%+v): %v", filter, err)
		}
		return items
	}

	byOrgs := list(admin.ListFilter{Sort: "orgs", SortDir: "desc"})
	if len(byOrgs) != 4 || byOrgs[0].ID != f.memberID || byOrgs[len(byOrgs)-1].ID != f.orphanID {
		t.Fatalf("orgs desc: %+v", byOrgs)
	}
	byOrgsAsc := list(admin.ListFilter{Sort: "orgs", SortDir: "asc"})
	if byOrgsAsc[0].ID != f.orphanID {
		t.Fatalf("orgs asc first = %s, want orphan", byOrgsAsc[0].ID)
	}

	// Sin actividad (sin sesión) al final aunque se pida ascendente o descendente.
	for _, dir := range []string{"asc", "desc"} {
		items := list(admin.ListFilter{Sort: "activity", SortDir: dir})
		if items[0].ID != f.memberID {
			t.Fatalf("activity %s: primero debería ser quien tiene sesión, got %s", dir, items[0].ID)
		}
	}

	emails := list(admin.ListFilter{Sort: "email", SortDir: "asc"})
	for i := 1; i < len(emails); i++ {
		if strings.ToLower(emails[i-1].Email) > strings.ToLower(emails[i].Email) {
			t.Fatalf("email asc desordenado: %v", emails)
		}
	}

	// Columna no permitida (inyección): no falla y conserva el orden por defecto.
	want := list(admin.ListFilter{})
	got := list(admin.ListFilter{Sort: "password_hash; DROP TABLE users", SortDir: "asc"})
	for i := range want {
		if want[i].ID != got[i].ID {
			t.Fatalf("orden por defecto alterado: %v vs %v", got, want)
		}
	}
}
