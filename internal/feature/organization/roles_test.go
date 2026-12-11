package organization_test

// Tests del RBAC por organización (roles de sistema y personalizados). Requieren
// la BD de tests (se saltan si no está disponible). Cubren: siembra en todos los
// caminos de creación de organización, backfill, acceso real de una ruta según el
// rol, anti-escalada de privilegios, aislamiento entre organizaciones, borrado con
// miembros, límites y auditoría.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type rbacFixture struct {
	db      *sql.DB
	repo    organization.Repository
	roles   organization.RolesRepository
	svc     *organization.Service
	cg      *permission.CachedGrants
	ctx     context.Context
	orgID   string
	ownerID string
	adminID string
	memberA string
	memberB string
}

func rbacDB(t *testing.T) *sql.DB {
	t.Helper()
	cfg := config.DatabaseConfig{
		Host: isoEnv("DB_HOST", "127.0.0.1"), Port: isoEnv("DB_PORT", "5432"),
		Name: isoEnv("DB_DATABASE", "opencarrito_test"), User: isoEnv("DB_USERNAME", "postgres"),
		Password: isoEnv("DB_PASSWORD", ""), SSLMode: isoEnv("DB_SSLMODE", "disable"),
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Skipf("skipping rbac test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return db
}

func seedUser(t *testing.T, db *sql.DB) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := db.Exec(`INSERT INTO users (id, email, password_hash, role, created_at) VALUES ($1,$2,'','user',$3)`,
		id, id+"@test.local", time.Now().UTC()); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id = $1`, id) })
	return id
}

func newRBAC(t *testing.T) *rbacFixture {
	t.Helper()
	db := rbacDB(t)
	repo := organization.NewPostgresRepository(db)
	roles := repo.(organization.RolesRepository)
	cg := permission.NewCachedGrants(roles)
	svc := organization.NewService(repo, config.Config{Session: config.SessionConfig{Secret: isoSecret}}, mail.NewNoopMailer())
	svc.SetRoles(roles)
	svc.SetGrants(cg)
	svc.SetAudit(audit.NewRecorder(db))
	appmw.ConfigureGrants(cg)
	t.Cleanup(func() { appmw.ConfigureGrants(nil) })

	ctx := context.Background()
	orgID, ownerID := testdb.SeedOrg(t, db)
	f := &rbacFixture{db: db, repo: repo, roles: roles, svc: svc, cg: cg, ctx: ctx, orgID: orgID, ownerID: ownerID}
	f.addMember(t, ownerID, "owner")
	f.adminID, f.memberA, f.memberB = seedUser(t, db), seedUser(t, db), seedUser(t, db)
	f.addMember(t, f.adminID, "admin")
	f.addMember(t, f.memberA, "member")
	f.addMember(t, f.memberB, "member")
	return f
}

func (f *rbacFixture) addMember(t *testing.T, userID, role string) {
	t.Helper()
	if _, err := f.repo.AddMember(f.ctx, uuid.NewString(), f.orgID, userID, role); err != nil {
		t.Fatalf("add member %s: %v", role, err)
	}
}

// actor reproduce lo que hacen los middlewares: ResolveMember + grants.
func (f *rbacFixture) actor(t *testing.T, userID string) orgctx.OrgMember {
	t.Helper()
	m, err := f.repo.ResolveMember(f.ctx, userID, f.orgID)
	if err != nil {
		t.Fatalf("resolve member: %v", err)
	}
	set, err := f.cg.SetFor(f.ctx, m.RoleID, m.Role)
	if err != nil {
		t.Fatalf("resolve grants: %v", err)
	}
	m.Perms = set
	return m
}

func (f *rbacFixture) systemRole(t *testing.T, slug string) organization.Role {
	t.Helper()
	r, err := f.roles.GetRoleBySlug(f.ctx, f.orgID, slug)
	if err != nil || !r.IsSystem {
		t.Fatalf("system role %s: %+v err=%v", slug, r, err)
	}
	return r
}

func (f *rbacFixture) createRole(t *testing.T, actor orgctx.OrgMember, name, base string, perms ...string) organization.Role {
	t.Helper()
	r, err := f.svc.CreateRole(f.ctx, actor, organization.CreateRoleInput{Name: name, BaseRole: base, Permissions: perms})
	if err != nil {
		t.Fatalf("create role %q: %v", name, err)
	}
	return r
}

func assertErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}

// ── Siembra de roles de sistema en todos los caminos de creación ──────────────

func requireSystemRoles(t *testing.T, db *sql.DB, orgID string) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT slug, base_role, id FROM org_roles WHERE organization_id = $1 AND is_system`, orgID)
	if err != nil {
		t.Fatalf("query roles: %v", err)
	}
	defer rows.Close()
	ids := map[string]string{}
	for rows.Next() {
		var slug, base, id string
		if err := rows.Scan(&slug, &base, &id); err != nil {
			t.Fatal(err)
		}
		if slug != base {
			t.Fatalf("system role %s should lean on base %s, got %s", slug, slug, base)
		}
		ids[slug] = id
	}
	for _, want := range []string{"owner", "admin", "member"} {
		if ids[want] == "" {
			t.Fatalf("org %s is missing system role %q (have %v)", orgID, want, ids)
		}
	}
	return ids
}

func memberRoleID(t *testing.T, db *sql.DB, orgID, userID string) string {
	t.Helper()
	var id sql.NullString
	if err := db.QueryRow(`SELECT role_id FROM organization_members WHERE organization_id=$1 AND user_id=$2`,
		orgID, userID).Scan(&id); err != nil {
		t.Fatalf("member role_id: %v", err)
	}
	return id.String
}

func TestSystemRolesSeeded_RawInsertAndMembers(t *testing.T) {
	f := newRBAC(t)
	ids := requireSystemRoles(t, f.db, f.orgID)
	for userID, slug := range map[string]string{f.ownerID: "owner", f.adminID: "admin", f.memberA: "member"} {
		if got := memberRoleID(t, f.db, f.orgID, userID); got != ids[slug] {
			t.Fatalf("member of base %s should link to system role %s, got %s", slug, ids[slug], got)
		}
	}
	// Cambiar el string legacy reapunta role_id al rol de sistema del nuevo valor.
	if err := f.repo.UpdateMemberRole(f.ctx, f.orgID, f.memberA, "admin"); err != nil {
		t.Fatal(err)
	}
	if got := memberRoleID(t, f.db, f.orgID, f.memberA); got != ids["admin"] {
		t.Fatalf("legacy role update must relink role_id, got %s", got)
	}
}

func TestSystemRolesSeeded_ServiceCreateOrgAndDefaultOrg(t *testing.T) {
	f := newRBAC(t)
	creator := seedUser(t, f.db)
	org, err := f.svc.CreateOrgWithSlug(f.ctx, "RBAC Org", "rbac-"+uuid.NewString()[:8], "general", creator)
	if err != nil {
		t.Fatalf("create org: %v", err)
	}
	t.Cleanup(func() { _, _ = f.db.Exec(`DELETE FROM organizations WHERE id=$1`, org.ID) })
	ids := requireSystemRoles(t, f.db, org.ID)
	if got := memberRoleID(t, f.db, org.ID, creator); got != ids["owner"] {
		t.Fatalf("creator must hold the owner system role, got %s", got)
	}

	// Single-tenant: la organización por defecto y sus miembros posteriores.
	user := seedUser(t, f.db)
	def, err := f.svc.EnsureDefaultOrg(f.ctx, user)
	if err != nil {
		t.Fatalf("ensure default org: %v", err)
	}
	defIDs := requireSystemRoles(t, f.db, def.ID)
	late := seedUser(t, f.db)
	t.Cleanup(func() { _, _ = f.db.Exec(`DELETE FROM organization_members WHERE user_id IN ($1,$2)`, user, late) })
	if _, err := f.svc.EnsureDefaultOrg(f.ctx, late); err != nil {
		t.Fatal(err)
	}
	if got := memberRoleID(t, f.db, def.ID, late); got != defIDs["member"] && got != defIDs["owner"] {
		t.Fatalf("default org member must hold a system role, got %q", got)
	}
}

func TestBackfillMigration_LinksPreexistingOrganization(t *testing.T) {
	f := newRBAC(t)
	// Simula una organización de antes de la migración: sin roles ni role_id.
	if _, err := f.db.Exec(`UPDATE organization_members SET role_id = NULL WHERE organization_id = $1`, f.orgID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`UPDATE organization_invitations SET role_id = NULL WHERE organization_id = $1`, f.orgID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`DELETE FROM org_roles WHERE organization_id = $1`, f.orgID); err != nil {
		t.Fatal(err)
	}
	inv, err := f.repo.CreateInvitation(f.ctx, uuid.NewString(), f.orgID, "x@test.local", "admin", f.ownerID,
		"hash-"+uuid.NewString(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	var backfill string
	for _, m := range organization.Migrations(f.db) {
		if m.Version == "222" {
			backfill = m.SQL
		}
	}
	if backfill == "" {
		t.Fatal("migration 222 not found in organization.Migrations")
	}
	for i := 0; i < 2; i++ { // idempotente
		if err := execBackfill(f.db, backfill); err != nil {
			t.Fatalf("backfill run %d: %v", i+1, err)
		}
	}
	ids := requireSystemRoles(t, f.db, f.orgID)
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(1) FROM org_roles WHERE organization_id = $1`, f.orgID).Scan(&n); err != nil || n != 3 {
		t.Fatalf("backfill must be idempotent (3 roles), got %d err=%v", n, err)
	}
	for userID, slug := range map[string]string{f.ownerID: "owner", f.adminID: "admin", f.memberA: "member"} {
		if got := memberRoleID(t, f.db, f.orgID, userID); got != ids[slug] {
			t.Fatalf("backfill: %s should hold %s role, got %s", userID, slug, got)
		}
	}
	got, err := f.repo.ListPendingInvitations(f.ctx, f.orgID)
	if err != nil || len(got) != 1 || got[0].ID != inv.ID || got[0].RoleID != ids["admin"] {
		t.Fatalf("backfill must link pending invitations: %+v err=%v", got, err)
	}
}

// execBackfill corre la migración 222, que recorre todas las organizaciones de la
// base. Con `go test ./...` otros paquetes borran las suyas a la vez, y la migración
// puede chocar con la llave foránea (23503) de una organización ajena que desapareció
// a mitad de camino. Solo ese choque se reintenta; cualquier otro error falla el test.
func execBackfill(db *sql.DB, backfill string) error {
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		if _, err = db.Exec(backfill); err == nil || !strings.Contains(err.Error(), "23503") {
			return err
		}
	}
	return err
}

// ── Una ruta real concede y revoca acceso según el rol ────────────────────────

func TestCustomRole_GrantsAndRevokesRealRouteAccess(t *testing.T) {
	f := newRBAC(t)
	owner := f.actor(t, f.ownerID)

	secret := []byte(isoSecret)
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			uid := r.Header.Get("X-Test-User")
			next.ServeHTTP(w, r.WithContext(authctx.WithUser(r.Context(), authctx.User{ID: uid})))
		})
	})
	router.Use(appmw.OptionalActiveOrg(f.repo, secret, false))
	router.With(appmw.RequirePermission("store.manage")).Post("/settings/store", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	call := func(userID string) int {
		rec := httptest.NewRecorder()
		orgcookie.Set(rec, f.orgID, secret, false)
		req := httptest.NewRequest(http.MethodPost, "/settings/store", nil)
		for _, c := range rec.Result().Cookies() {
			req.AddCookie(c)
		}
		req.Header.Set("X-Test-User", userID)
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		return out.Code
	}

	if code := call(f.memberA); code != http.StatusForbidden {
		t.Fatalf("a plain member cannot manage store, got %d", code)
	}
	role := f.createRole(t, owner, "Editor de tienda", "member", "store.manage")
	assertErr(t, f.svc.AssignMemberRole(f.ctx, owner, f.memberA, role.ID), nil)
	if code := call(f.memberA); code != http.StatusNoContent {
		t.Fatalf("custom role with store.manage must allow the route, got %d", code)
	}
	if code := call(f.memberB); code != http.StatusForbidden {
		t.Fatalf("other members stay denied, got %d", code)
	}

	// Quitar el permiso invalida la caché: el siguiente request ya no pasa.
	if err := f.svc.SetRolePermissions(f.ctx, owner, role.ID, nil); err != nil {
		t.Fatal(err)
	}
	if code := call(f.memberA); code != http.StatusForbidden {
		t.Fatalf("after revoking store.manage the route must be denied immediately, got %d", code)
	}
	// Y devolverlo lo concede otra vez.
	if err := f.svc.SetRolePermissions(f.ctx, owner, role.ID, []string{"store.manage", "catalog.view"}); err != nil {
		t.Fatal(err)
	}
	if code := call(f.memberA); code != http.StatusNoContent {
		t.Fatalf("re-granting must allow again, got %d", code)
	}
	// El rol base sigue coherente con el string legacy.
	if m := f.actor(t, f.memberA); m.Role != "member" || m.RoleID != role.ID {
		t.Fatalf("base role must stay member with the custom role id, got %+v", m)
	}
}

// ── Anti-escalada ─────────────────────────────────────────────────────────────

func TestAntiEscalation_AdminCannotGrantWhatItLacks(t *testing.T) {
	f := newRBAC(t)
	admin := f.actor(t, f.adminID)

	// Las claves OwnerOnly no se guardan en roles personalizados, ni siquiera por un owner.
	_, err := f.svc.CreateRole(f.ctx, f.actor(t, f.ownerID), organization.CreateRoleInput{Name: "Borrador", Permissions: []string{"settings.delete_org"}})
	assertErr(t, err, organization.ErrOwnerOnlyPermission)
	// Claves inventadas.
	_, err = f.svc.CreateRole(f.ctx, admin, organization.CreateRoleInput{Name: "Raro", Permissions: []string{"no.existe"}})
	assertErr(t, err, organization.ErrUnknownPermission)
	// Copiar el rol owner descarta las claves OwnerOnly; el resto el admin ya lo tiene.
	owner := f.systemRole(t, "owner")
	cloned, err := f.svc.CreateRole(f.ctx, admin, organization.CreateRoleInput{Name: "Clon", CopyFromRoleID: owner.ID})
	if err != nil {
		t.Fatalf("copy owner: %v", err)
	}
	keys, err := f.roles.RoleGrants(f.ctx, cloned.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		if k == "settings.delete_org" {
			t.Fatal("copied role must not receive settings.delete_org")
		}
	}

	// Dentro de lo que sí tiene, crea.
	role := f.createRole(t, admin, "Soporte", "member", "store.manage")
	if got := f.actor(t, f.memberA); got.Role != "member" {
		t.Fatal("fixture drift")
	}
	// El admin no asigna el rol owner, no toca al owner ni a sí mismo.
	assertErr(t, f.svc.AssignMemberRole(f.ctx, admin, f.memberA, owner.ID), organization.ErrOwnerImmutable)
	assertErr(t, f.svc.AssignMemberRole(f.ctx, admin, f.ownerID, role.ID), organization.ErrForbiddenRole)
	assertErr(t, f.svc.AssignMemberRole(f.ctx, admin, f.adminID, role.ID), organization.ErrSelfTarget)
	// El owner de la fixture sigue siendo owner.
	if m := f.actor(t, f.ownerID); m.Role != "owner" {
		t.Fatalf("owner must be untouched: %+v", m)
	}
	// El rol owner nunca se edita.
	assertErr(t, f.svc.SetRolePermissions(f.ctx, f.actor(t, f.ownerID), owner.ID, []string{"store.manage"}), organization.ErrOwnerImmutable)
	_, err = f.svc.UpdateRole(f.ctx, f.actor(t, f.ownerID), organization.UpdateRoleInput{RoleID: owner.ID, Name: "Jefe"})
	assertErr(t, err, organization.ErrOwnerImmutable)
	assertErr(t, f.svc.DeleteRole(f.ctx, f.actor(t, f.ownerID), owner.ID, ""), organization.ErrOwnerImmutable)
	// Ni los roles de sistema.
	assertErr(t, f.svc.DeleteRole(f.ctx, f.actor(t, f.ownerID), f.systemRole(t, "admin").ID, ""), organization.ErrSystemRole)
	assertErr(t, f.svc.SetRolePermissions(f.ctx, f.actor(t, f.ownerID), f.systemRole(t, "member").ID, nil), organization.ErrSystemRole)
}

func TestAntiEscalation_CustomRoleHolderWithTeamManage(t *testing.T) {
	f := newRBAC(t)
	owner := f.actor(t, f.ownerID)
	// "RRHH" gestiona el equipo y edita clientes, pero es un rol base member.
	rrhh := f.createRole(t, owner, "RRHH", "member", "team.manage", "team.view", "settings.manage", "store.manage")
	if err := f.svc.AssignMemberRole(f.ctx, owner, f.memberA, rrhh.ID); err != nil {
		t.Fatal(err)
	}
	actor := f.actor(t, f.memberA)

	// Nadie edita ni borra el rol que él mismo tiene.
	assertErr(t, f.svc.SetRolePermissions(f.ctx, actor, rrhh.ID, []string{"team.manage", "store.manage", "payment.manage"}), organization.ErrOwnRole)
	_, err := f.svc.UpdateRole(f.ctx, actor, organization.UpdateRoleInput{RoleID: rrhh.ID, Name: "RRHH+"})
	assertErr(t, err, organization.ErrOwnRole)
	assertErr(t, f.svc.DeleteRole(f.ctx, actor, rrhh.ID, f.systemRole(t, "member").ID), organization.ErrOwnRole)
	// Ni su propia membresía.
	assertErr(t, f.svc.AssignMemberRole(f.ctx, actor, f.memberA, f.systemRole(t, "member").ID), organization.ErrSelfTarget)

	// No concede permisos que no tiene (payment.manage no está en su rol).
	_, err = f.svc.CreateRole(f.ctx, actor, organization.CreateRoleInput{Name: "Archivador", Permissions: []string{"payment.manage"}})
	assertErr(t, err, organization.ErrPrivilegeEscalation)
	// Un rol con base admin hereda jerarquía sobre admins: solo owner o admin lo crean.
	_, err = f.svc.CreateRole(f.ctx, actor, organization.CreateRoleInput{Name: "Pseudo admin", BaseRole: "admin", Permissions: []string{"store.manage"}})
	assertErr(t, err, organization.ErrForbiddenRole)
	// No asigna el rol de sistema admin (excede sus permisos y su jerarquía) ni toca a un admin.
	assertErr(t, f.svc.AssignMemberRole(f.ctx, actor, f.memberB, f.systemRole(t, "admin").ID), organization.ErrForbiddenRole)
	assertErr(t, f.svc.AssignMemberRole(f.ctx, actor, f.adminID, rrhh.ID), organization.ErrForbiddenRole)
	assertErr(t, f.svc.AssignMemberRole(f.ctx, actor, f.ownerID, rrhh.ID), organization.ErrForbiddenRole)
	// Tampoco edita un rol que contiene permisos que él no tiene.
	big := f.createRole(t, owner, "Contable", "member", "settings.manage", "store.manage", "payment.manage")
	assertErr(t, f.svc.SetRolePermissions(f.ctx, actor, big.ID, []string{"store.manage"}), organization.ErrPrivilegeEscalation)
	assertErr(t, f.svc.AssignMemberRole(f.ctx, actor, f.memberB, big.ID), organization.ErrPrivilegeEscalation)
	// Pero sí asigna un rol dentro de lo suyo.
	small := f.createRole(t, owner, "Lector", "member", "store.manage")
	if err := f.svc.AssignMemberRole(f.ctx, actor, f.memberB, small.ID); err != nil {
		t.Fatalf("assigning a role within its own permissions must work: %v", err)
	}
	// Sin team.manage nada de esto funciona.
	plain := f.actor(t, f.memberB)
	plain.Perms = permission.NewSet("store.manage")
	_, err = f.svc.CreateRole(f.ctx, plain, organization.CreateRoleInput{Name: "Nada"})
	assertErr(t, err, organization.ErrRolesForbidden)
}

func TestOwnerCanBeDemotedByAnotherOwner(t *testing.T) {
	f := newRBAC(t)
	owner := f.actor(t, f.ownerID)
	// Un segundo owner opera; el único owner restante no se puede degradar.
	second := seedUser(t, f.db)
	f.addMember(t, second, "owner")
	if err := f.svc.AssignMemberRole(f.ctx, f.actor(t, second), f.ownerID, f.systemRole(t, "member").ID); err != nil {
		t.Fatalf("with two owners one may be demoted: %v", err)
	}
	if m, err := f.repo.GetMember(f.ctx, f.orgID, f.ownerID); err != nil || m.Role != "member" {
		t.Fatalf("demoted owner must now be a member: %+v err=%v", m, err)
	}
	_ = owner
}

// ── Aislamiento entre organizaciones ─────────────────────────────────────────

func TestRolesAreIsolatedBetweenOrganizations(t *testing.T) {
	a := newRBAC(t)
	// Segunda organización con su propio owner y un rol personalizado.
	orgB, ownerB := testdb.SeedOrg(t, a.db)
	if _, err := a.repo.AddMember(a.ctx, uuid.NewString(), orgB, ownerB, "owner"); err != nil {
		t.Fatal(err)
	}
	ownerBMember, _ := a.repo.ResolveMember(a.ctx, ownerB, orgB)
	ownerBMember.Perms = permission.AllKnown()
	roleB, err := a.svc.CreateRole(a.ctx, ownerBMember, organization.CreateRoleInput{Name: "Rol de B", Permissions: []string{"store.manage"}})
	if err != nil {
		t.Fatal(err)
	}
	ownerA := a.actor(t, a.ownerID)

	// Ningún id de rol de B funciona desde A (se comporta como inexistente).
	_, err = a.svc.UpdateRole(a.ctx, ownerA, organization.UpdateRoleInput{RoleID: roleB.ID, Name: "hackeado"})
	assertErr(t, err, organization.ErrRoleNotFound)
	assertErr(t, a.svc.SetRolePermissions(a.ctx, ownerA, roleB.ID, nil), organization.ErrRoleNotFound)
	assertErr(t, a.svc.DeleteRole(a.ctx, ownerA, roleB.ID, ""), organization.ErrRoleNotFound)
	assertErr(t, a.svc.AssignMemberRole(a.ctx, ownerA, a.memberA, roleB.ID), organization.ErrRoleNotFound)
	_, err = a.svc.InviteMemberWithRole(a.ctx, ownerA, "z@test.local", roleB.ID)
	assertErr(t, err, organization.ErrRoleNotFound)
	_, err = a.svc.CreateRole(a.ctx, ownerA, organization.CreateRoleInput{Name: "Copia", CopyFromRoleID: roleB.ID})
	assertErr(t, err, organization.ErrRoleNotFound)
	if _, err := a.svc.RoleMatrix(a.ctx, a.orgID, roleB.ID); !errors.Is(err, organization.ErrRoleNotFound) {
		t.Fatalf("RoleMatrix must not read B's role: %v", err)
	}
	listA, err := a.svc.ListRoles(a.ctx, a.orgID)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range listA {
		if r.ID == roleB.ID || r.OrganizationID != a.orgID {
			t.Fatalf("A lists a role of another org: %+v", r)
		}
	}
	// Reasignar al borrar tampoco acepta destinos de otra organización.
	own := a.createRole(t, ownerA, "Temporal", "member", "store.manage")
	if err := a.svc.AssignMemberRole(a.ctx, ownerA, a.memberA, own.ID); err != nil {
		t.Fatal(err)
	}
	assertErr(t, a.svc.DeleteRole(a.ctx, ownerA, own.ID, roleB.ID), organization.ErrRoleNotFound)
	// La base de datos lo impide aunque el código fallara: FK compuesta.
	if _, err := a.db.Exec(`UPDATE organization_members SET role_id = $1 WHERE organization_id = $2 AND user_id = $3`,
		roleB.ID, a.orgID, a.memberB); err == nil {
		t.Fatal("DB must reject a member pointing to another organization's role")
	}
	if _, err := a.db.Exec(`INSERT INTO org_role_permissions (organization_id, role_id, permission_key) VALUES ($1,$2,'store.manage')`,
		a.orgID, roleB.ID); err == nil {
		t.Fatal("DB must reject grants whose role belongs to another organization")
	}
	// Los grants de B siguen intactos.
	if keys, err := a.roles.RoleGrants(a.ctx, roleB.ID); err != nil || len(keys) != 1 || keys[0] != "store.manage" {
		t.Fatalf("B grants changed: %v err=%v", keys, err)
	}
}

// ── Borrado de roles con miembros, límites y nombres ─────────────────────────

func TestDeleteRole_WithMembersNeedsReassignment(t *testing.T) {
	f := newRBAC(t)
	owner := f.actor(t, f.ownerID)
	role := f.createRole(t, owner, "Vendedor", "member", "store.manage")
	for _, u := range []string{f.memberA, f.memberB} {
		if err := f.svc.AssignMemberRole(f.ctx, owner, u, role.ID); err != nil {
			t.Fatal(err)
		}
	}
	inv, err := f.svc.InviteMemberWithRole(f.ctx, owner, "nuevo@test.local", role.ID)
	if err != nil {
		t.Fatalf("invite with custom role: %v", err)
	}
	if inv.RoleID != role.ID {
		t.Fatalf("invitation must carry the custom role id, got %q", inv.RoleID)
	}
	// Calienta la caché para comprobar que borrar el rol la invalida.
	_ = f.actor(t, f.memberA)

	assertErr(t, f.svc.DeleteRole(f.ctx, owner, role.ID, ""), organization.ErrRoleInUse)
	assertErr(t, f.svc.DeleteRole(f.ctx, owner, role.ID, role.ID), organization.ErrRoleInUse)
	assertErr(t, f.svc.DeleteRole(f.ctx, owner, role.ID, f.systemRole(t, "owner").ID), organization.ErrOwnerImmutable)
	if n, _ := f.roles.CountMembersByRole(f.ctx, f.orgID, role.ID); n != 2 {
		t.Fatalf("failed deletes must not move anyone, members=%d", n)
	}

	target := f.systemRole(t, "member")
	if err := f.svc.DeleteRole(f.ctx, owner, role.ID, target.ID); err != nil {
		t.Fatalf("delete with reassignment: %v", err)
	}
	if _, err := f.roles.GetRole(f.ctx, f.orgID, role.ID); !errors.Is(err, organization.ErrRoleNotFound) {
		t.Fatalf("role must be gone: %v", err)
	}
	for _, u := range []string{f.memberA, f.memberB} {
		m := f.actor(t, u)
		if m.RoleID != "" || m.Role != "member" || memberRoleID(t, f.db, f.orgID, u) != target.ID {
			t.Fatalf("member must land on the system member role: %+v", m)
		}
		if permission.MemberCan(m, "store.manage") {
			t.Fatal("deleted role's grants must not linger in the cache")
		}
	}
	pending, err := f.repo.ListPendingInvitations(f.ctx, f.orgID)
	if err != nil || len(pending) != 1 || pending[0].RoleID != target.ID {
		t.Fatalf("pending invitations must follow the reassignment: %+v err=%v", pending, err)
	}
}

func TestRoleLimitsAndNames(t *testing.T) {
	f := newRBAC(t)
	owner := f.actor(t, f.ownerID)
	_, err := f.svc.CreateRole(f.ctx, owner, organization.CreateRoleInput{Name: "   "})
	assertErr(t, err, organization.ErrRoleNameRequired)
	for _, name := range []string{"Owner", "ADMIN", "member"} {
		_, err = f.svc.CreateRole(f.ctx, owner, organization.CreateRoleInput{Name: name})
		assertErr(t, err, organization.ErrInvalidRoleSlug)
	}
	_, err = f.svc.CreateRole(f.ctx, owner, organization.CreateRoleInput{Name: "Jefe", BaseRole: "owner"})
	assertErr(t, err, organization.ErrOwnerImmutable)
	_, err = f.svc.CreateRole(f.ctx, owner, organization.CreateRoleInput{Name: "Jefe", BaseRole: "root"})
	assertErr(t, err, organization.ErrInvalidBaseRole)
	_, err = f.svc.CreateRole(f.ctx, owner, organization.CreateRoleInput{Name: "Ñandú Técnico!"})
	if err != nil {
		t.Fatalf("accented names must slugify: %v", err)
	}
	_, err = f.svc.CreateRole(f.ctx, owner, organization.CreateRoleInput{Name: "ñandu tecnico"})
	assertErr(t, err, organization.ErrRoleSlugTaken)

	for i := 1; i < organization.MaxCustomRoles; i++ {
		f.createRole(t, owner, "Rol "+strings.Repeat("x", i), "member")
	}
	_, err = f.svc.CreateRole(f.ctx, owner, organization.CreateRoleInput{Name: "Uno más"})
	assertErr(t, err, organization.ErrRoleLimitReached)
}

// ── Auditoría ─────────────────────────────────────────────────────────────────

func TestRoleMutationsAreAudited(t *testing.T) {
	f := newRBAC(t)
	ctx := authctx.WithUser(f.ctx, authctx.User{ID: f.ownerID, Email: "owner@test.local"})
	owner := f.actor(t, f.ownerID)
	role, err := f.svc.CreateRole(ctx, owner, organization.CreateRoleInput{Name: "Auditado", Permissions: []string{"store.manage"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.UpdateRole(ctx, owner, organization.UpdateRoleInput{RoleID: role.ID, Name: "Auditado 2"}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SetRolePermissions(ctx, owner, role.ID, []string{"catalog.view"}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.AssignMemberRole(ctx, owner, f.memberA, role.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.DeleteRole(ctx, owner, role.ID, f.systemRole(t, "member").ID); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{
		audit.ActionRoleCreated, audit.ActionRoleUpdated, audit.ActionRolePermissionsChanged,
		audit.ActionMemberRoleChanged, audit.ActionRoleDeleted,
	} {
		var n int
		if err := f.db.QueryRow(`SELECT COUNT(1) FROM audit_log WHERE org_id=$1 AND action=$2 AND actor_id=$3`,
			f.orgID, action, f.ownerID).Scan(&n); err != nil || n < 1 {
			t.Fatalf("audit_log must record %s (n=%d err=%v)", action, n, err)
		}
	}
	var granted string
	if err := f.db.QueryRow(`SELECT metadata->>'granted' FROM audit_log WHERE org_id=$1 AND action=$2`,
		f.orgID, audit.ActionRolePermissionsChanged).Scan(&granted); err != nil || !strings.Contains(granted, "catalog.view") {
		t.Fatalf("permissions_changed metadata must list what was granted: %q err=%v", granted, err)
	}
}

// ── Handler: el selector de miembros envía role_id ───────────────────────────

func TestUpdateSettingsMemberRole_AcceptsCustomRoleID(t *testing.T) {
	f := newRBAC(t)
	owner := f.actor(t, f.ownerID)
	role := f.createRole(t, owner, "Operador", "member", "store.manage")
	h := organization.NewHandler(f.svc, config.Config{Session: config.SessionConfig{Secret: isoSecret}}, organization.HandlerDeps{})

	post := func(form url.Values) int {
		req := httptest.NewRequest(http.MethodPost, "/settings/members/role", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := authctx.WithUser(req.Context(), authctx.User{ID: f.ownerID})
		ctx = orgctx.WithOrgMember(ctx, owner)
		rec := httptest.NewRecorder()
		h.UpdateSettingsMemberRole(rec, req.WithContext(ctx))
		return rec.Code
	}
	if code := post(url.Values{"user_id": {f.memberA}, "role_id": {role.ID}}); code != http.StatusSeeOther {
		t.Fatalf("status %d", code)
	}
	if got := f.actor(t, f.memberA); got.RoleID != role.ID {
		t.Fatalf("role_id form field must assign the custom role: %+v", got)
	}
	// El campo legacy `role` sigue funcionando y deja al miembro en el rol de sistema.
	if code := post(url.Values{"user_id": {f.memberA}, "role": {"admin"}}); code != http.StatusSeeOther {
		t.Fatalf("status %d", code)
	}
	if got := f.actor(t, f.memberA); got.Role != "admin" || got.RoleID != "" {
		t.Fatalf("legacy role field must assign the admin system role: %+v", got)
	}
}

// ── Invitaciones con rol personalizado ───────────────────────────────────────

func TestAcceptInvitation_AppliesCustomRoleOnlyToNewMembers(t *testing.T) {
	f := newRBAC(t)
	owner := f.actor(t, f.ownerID)
	role := f.createRole(t, owner, "Invitado VIP", "member", "store.manage")

	invite := func(email, raw string) {
		inv, err := f.svc.InviteMemberWithRole(f.ctx, owner, email, role.ID)
		if err != nil {
			t.Fatalf("invite: %v", err)
		}
		// Sustituye el hash aleatorio por uno conocido para poder aceptarla.
		sum := sha256.Sum256([]byte(raw))
		if _, err := f.db.Exec(`UPDATE organization_invitations SET token_hash = $1 WHERE id = $2`,
			hex.EncodeToString(sum[:]), inv.ID); err != nil {
			t.Fatal(err)
		}
	}

	newcomer := seedUser(t, f.db)
	invite(newcomer+"@test.local", "tok-new")
	if _, err := f.svc.AcceptInvitation(f.ctx, "tok-new", newcomer, newcomer+"@test.local"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if m := f.actor(t, newcomer); m.Role != "member" || m.RoleID != role.ID || !permission.MemberCan(m, "store.manage") {
		t.Fatalf("new member must get the invited custom role: %+v", m)
	}

	// Quien ya era miembro conserva su rol al aceptar otra invitación.
	invite(f.memberA+"@test.local", "tok-existing")
	if _, err := f.svc.AcceptInvitation(f.ctx, "tok-existing", f.memberA, f.memberA+"@test.local"); err != nil {
		t.Fatalf("accept existing: %v", err)
	}
	if m := f.actor(t, f.memberA); m.RoleID != "" {
		t.Fatalf("existing member must keep their role, got %+v", m)
	}
}

func TestInvitationCannotCarryOwnerRoleOrExceedInviter(t *testing.T) {
	f := newRBAC(t)
	admin := f.actor(t, f.adminID)
	_, err := f.svc.InviteMemberWithRole(f.ctx, admin, "o@test.local", f.systemRole(t, "owner").ID)
	assertErr(t, err, organization.ErrOwnerImmutable)
	big := f.createRole(t, f.actor(t, f.ownerID), "Facturador", "member", "payment.manage")
	f.createRole(t, admin, "Soporte2", "member", "store.manage")
	_, err = f.svc.InviteMemberWithRole(f.ctx, admin, "p@test.local", big.ID)
	if err != nil {
		t.Fatalf("admin holds payment.manage, so inviting with it is allowed: %v", err)
	}
	// Un rol que el invitador no cubre se rechaza.
	rrhh := f.createRole(t, f.actor(t, f.ownerID), "RRHH2", "member", "team.manage")
	if err := f.svc.AssignMemberRole(f.ctx, f.actor(t, f.ownerID), f.memberA, rrhh.ID); err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.InviteMemberWithRole(f.ctx, f.actor(t, f.memberA), "q@test.local", big.ID)
	assertErr(t, err, organization.ErrPrivilegeEscalation)
}
