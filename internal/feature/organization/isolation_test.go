package organization_test

// Tests de aislamiento entre tenants para el feature organization (impuestos,
// miembros, invitaciones, logo). Patrón: dos organizaciones A y B; un owner de A
// intenta operar sobre ids de B y debe recibir "no encontrado" sin alterar nada.
// Requieren la BD de tests (se saltan si no está disponible).

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const isoSecret = "isolation-test-secret"

func isoCfg() config.Config {
	return config.Config{Session: config.SessionConfig{Secret: isoSecret}}
}

func init() {
	_ = inertia.Init(isoCfg())
}

func isoEnv(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fb
}

// tenant agrupa los datos de una organización sembrada para el test.
type tenant struct {
	orgID, ownerID string
	taxRate        organization.TaxRate
	memberID       string // usuario con rol "member" en la org
	invitation     organization.Invitation
}

type isoFixture struct {
	db   *sql.DB
	repo organization.Repository
	ctx  context.Context
	a, b tenant
}

func newTenant(t *testing.T, db *sql.DB, repo organization.Repository, ctx context.Context, name string) tenant {
	t.Helper()
	orgID, ownerID := testdb.SeedOrg(t, db)
	if _, err := repo.AddMember(ctx, uuid.NewString(), orgID, ownerID, "owner"); err != nil {
		t.Fatalf("add owner: %v", err)
	}
	// Segundo usuario (rol member).
	memberID := uuid.NewString()
	if _, err := db.Exec(`INSERT INTO users (id, email, password_hash, role, created_at) VALUES ($1,$2,'','user',$3)`,
		memberID, memberID+"@test.local", time.Now().UTC()); err != nil {
		t.Fatalf("seed member user: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id = $1`, memberID) })
	if _, err := repo.AddMember(ctx, uuid.NewString(), orgID, memberID, "member"); err != nil {
		t.Fatalf("add member: %v", err)
	}
	tr, err := repo.CreateTaxRate(ctx, organization.TaxRate{OrgID: orgID, Name: "IVA " + name, Percent: 19, IsDefault: true})
	if err != nil {
		t.Fatalf("create tax rate: %v", err)
	}
	inv, err := repo.CreateInvitation(ctx, uuid.NewString(), orgID, "invitado-"+name+"@test.local", "member", ownerID,
		"hash-"+uuid.NewString(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("create invitation: %v", err)
	}
	return tenant{orgID: orgID, ownerID: ownerID, taxRate: tr, memberID: memberID, invitation: inv}
}

func setupIso(t *testing.T) isoFixture {
	t.Helper()
	cfg := config.DatabaseConfig{
		Host: isoEnv("DB_HOST", "127.0.0.1"), Port: isoEnv("DB_PORT", "5432"),
		Name: isoEnv("DB_DATABASE", "opencarrito_test"), User: isoEnv("DB_USERNAME", "postgres"),
		Password: isoEnv("DB_PASSWORD", ""), SSLMode: isoEnv("DB_SSLMODE", "disable"),
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Skipf("skipping org isolation test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	repo := organization.NewPostgresRepository(db)
	ctx := context.Background()
	return isoFixture{
		db: db, repo: repo, ctx: ctx,
		a: newTenant(t, db, repo, ctx, "A"),
		b: newTenant(t, db, repo, ctx, "B"),
	}
}

// assertBUntouched verifica que nada de la org B cambió.
func (f isoFixture) assertBUntouched(t *testing.T) {
	t.Helper()
	tr, err := f.repo.GetTaxRate(f.ctx, f.b.orgID, f.b.taxRate.ID)
	if err != nil {
		t.Fatalf("B tax rate must still exist: %v", err)
	}
	if tr.Name != f.b.taxRate.Name || tr.Percent != f.b.taxRate.Percent || !tr.IsDefault {
		t.Fatalf("B tax rate was modified: %+v", tr)
	}
	m, err := f.repo.GetMember(f.ctx, f.b.orgID, f.b.memberID)
	if err != nil || m.Role != "member" {
		t.Fatalf("B member must be untouched: %+v err=%v", m, err)
	}
	if _, err := f.repo.GetMember(f.ctx, f.b.orgID, f.b.ownerID); err != nil {
		t.Fatalf("B owner must still be a member: %v", err)
	}
	invs, err := f.repo.ListPendingInvitations(f.ctx, f.b.orgID)
	if err != nil || len(invs) != 1 || invs[0].ID != f.b.invitation.ID {
		t.Fatalf("B invitation must still be pending: %+v err=%v", invs, err)
	}
	// La tasa por defecto de A tampoco cambió por intentos sobre B.
	if d, err := f.repo.GetDefaultTaxRate(f.ctx, f.a.orgID); err != nil || d.ID != f.a.taxRate.ID || !d.IsDefault {
		t.Fatalf("A default tax rate must be untouched: %+v err=%v", d, err)
	}
}

// ── Nivel repositorio ────────────────────────────────────────────────────────

func TestIsolation_Repo_TaxRates(t *testing.T) {
	f := setupIso(t)
	bID := f.b.taxRate.ID

	if _, err := f.repo.GetTaxRate(f.ctx, f.a.orgID, bID); !errors.Is(err, organization.ErrNotFound) {
		t.Fatalf("GetTaxRate(A, B id): want ErrNotFound, got %v", err)
	}
	list, err := f.repo.ListTaxRates(f.ctx, f.a.orgID)
	if err != nil {
		t.Fatalf("ListTaxRates: %v", err)
	}
	for _, tr := range list {
		if tr.OrgID != f.a.orgID {
			t.Fatalf("A listed a tax rate of org %s", tr.OrgID)
		}
	}
	upd := f.b.taxRate
	upd.OrgID, upd.Name, upd.Percent, upd.IsDefault = f.a.orgID, "Hackeado", 99, true
	if _, err := f.repo.UpdateTaxRate(f.ctx, upd); !errors.Is(err, organization.ErrNotFound) {
		t.Fatalf("UpdateTaxRate(A, B id): want ErrNotFound, got %v", err)
	}
	if err := f.repo.DeleteTaxRate(f.ctx, f.a.orgID, bID); !errors.Is(err, organization.ErrNotFound) {
		t.Fatalf("DeleteTaxRate(A, B id): want ErrNotFound, got %v", err)
	}
	if err := f.repo.SetDefaultTaxRate(f.ctx, f.a.orgID, bID); !errors.Is(err, organization.ErrNotFound) {
		t.Fatalf("SetDefaultTaxRate(A, B id): want ErrNotFound, got %v", err)
	}
	f.assertBUntouched(t)
}

func TestIsolation_Repo_Members(t *testing.T) {
	f := setupIso(t)

	if _, err := f.repo.GetMember(f.ctx, f.a.orgID, f.b.memberID); !errors.Is(err, organization.ErrNotFound) {
		t.Fatalf("GetMember(A, B user): want ErrNotFound, got %v", err)
	}
	if err := f.repo.UpdateMemberRole(f.ctx, f.a.orgID, f.b.memberID, "admin"); !errors.Is(err, organization.ErrNotFound) {
		t.Fatalf("UpdateMemberRole(A, B user): want ErrNotFound, got %v", err)
	}
	if err := f.repo.RemoveMember(f.ctx, f.a.orgID, f.b.memberID); !errors.Is(err, organization.ErrNotFound) {
		t.Fatalf("RemoveMember(A, B user): want ErrNotFound, got %v", err)
	}
	members, err := f.repo.ListMembers(f.ctx, f.a.orgID)
	if err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	for _, m := range members {
		if m.OrganizationID != f.a.orgID || m.UserID == f.b.memberID || m.UserID == f.b.ownerID {
			t.Fatalf("A listed a member of B: %+v", m)
		}
	}
	// Un usuario de A no es miembro de B: la resolución de membresía lo niega.
	if _, err := f.repo.ResolveMember(f.ctx, f.a.ownerID, f.b.orgID); err == nil {
		t.Fatal("ResolveMember(A owner, org B) must fail")
	}
	f.assertBUntouched(t)
}

func TestIsolation_Repo_Invitations(t *testing.T) {
	f := setupIso(t)

	if err := f.repo.RevokeInvitation(f.ctx, f.b.invitation.ID, f.a.orgID); !errors.Is(err, organization.ErrNotFound) {
		t.Fatalf("RevokeInvitation(B id, A org): want ErrNotFound, got %v", err)
	}
	invs, err := f.repo.ListPendingInvitations(f.ctx, f.a.orgID)
	if err != nil {
		t.Fatalf("ListPendingInvitations: %v", err)
	}
	for _, inv := range invs {
		if inv.OrganizationID != f.a.orgID {
			t.Fatalf("A listed an invitation of B: %+v", inv)
		}
	}
	f.assertBUntouched(t)
}

func TestIsolation_Logo_KeyOfAnotherOrgIsRejected(t *testing.T) {
	store := organization.NewOrgLogoStore(nil)
	foreignKey := storage.OrgObjectKey("org-b", "org-logos", uuid.NewString())
	if _, err := store.Open(context.Background(), "org-a", foreignKey); !errors.Is(err, organization.ErrInvalidOrgLogo) {
		t.Fatalf("Open with B's key as A: want ErrInvalidOrgLogo, got %v", err)
	}
	if err := store.Remove(context.Background(), "org-a", foreignKey); err == nil {
		t.Fatal("Remove with B's key as A must fail")
	}
}

// ── Nivel handler: owner de A con la cookie de org A ─────────────────────────

func settingsHandlerAs(f isoFixture, orgID, userID string) http.Handler {
	cfg := isoCfg()
	svc := organization.NewService(f.repo, cfg, mail.NewNoopMailer())
	h := organization.NewHandler(svc, cfg, organization.HandlerDeps{})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: userID})
			rec := httptest.NewRecorder()
			orgcookie.Set(rec, orgID, []byte(isoSecret), false)
			for _, c := range rec.Result().Cookies() {
				req.AddCookie(c)
			}
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	organization.RegisterSettingsRoutes(r, h, f.repo, []byte(isoSecret), false)
	r.Post("/orgs/switch", h.SwitchActiveOrg)
	return r
}

func post(h http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestIsolation_Handler_SettingsMutationsOnForeignIDs(t *testing.T) {
	f := setupIso(t)
	h := settingsHandlerAs(f, f.a.orgID, f.a.ownerID) // owner de A

	post(h, "/settings/taxes", url.Values{"id": {f.b.taxRate.ID}, "name": {"Hackeado"}, "percent": {"99"}, "is_default": {"true"}})
	post(h, "/settings/taxes/delete", url.Values{"id": {f.b.taxRate.ID}})
	post(h, "/settings/members/role", url.Values{"user_id": {f.b.memberID}, "role": {"admin"}})
	post(h, "/settings/members/remove", url.Values{"user_id": {f.b.memberID}})
	post(h, "/settings/members/remove", url.Values{"user_id": {f.b.ownerID}})
	post(h, "/settings/members/revoke", url.Values{"id": {f.b.invitation.ID}})

	f.assertBUntouched(t)
}

func TestIsolation_Handler_OwnerOfAIsNotMemberOfB(t *testing.T) {
	f := setupIso(t)
	// Cookie válida y firmada de la org B en la sesión de un usuario que NO es miembro de B
	// (p. ej. cookie vieja tras ser removido): el middleware debe negar el acceso.
	h := settingsHandlerAs(f, f.b.orgID, f.a.ownerID)

	for _, path := range []string{"/settings/general", "/settings/taxes", "/settings/members"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusFound {
			t.Errorf("GET %s with foreign org cookie: want redirect, got %d", path, rec.Code)
		}
		if strings.Contains(rec.Body.String(), f.b.taxRate.Name) || strings.Contains(rec.Body.String(), f.b.invitation.Email) {
			t.Errorf("GET %s leaked data of org B", path)
		}
	}
	f.assertBUntouched(t)
}

func TestIsolation_Handler_SwitchToForeignOrgDenied(t *testing.T) {
	f := setupIso(t)
	h := settingsHandlerAs(f, f.a.orgID, f.a.ownerID)

	rec := post(h, "/orgs/switch", url.Values{"org_id": {f.b.orgID}})
	for _, c := range rec.Result().Cookies() {
		if c.Name == orgcookie.CookieName && c.Value != "" {
			t.Fatalf("switching to a foreign org must not issue an org cookie, got %q", c.Value)
		}
	}
}
