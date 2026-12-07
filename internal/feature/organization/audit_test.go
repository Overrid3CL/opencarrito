package organization

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/google/uuid"
)

// auditFixture arma un servicio real (con BD) con el registro de auditoría activo y un
// contexto de request de un owner de la organización.
type auditFixture struct {
	svc   *Service
	rec   *audit.Recorder
	db    *sql.DB
	org   Organization
	owner string
	ctx   context.Context
}

func newAuditFixture(t *testing.T) auditFixture {
	t.Helper()
	repo, db, _ := setupOrgRepo(t)
	svc := NewService(repo, config.Config{}, mail.NewNoopMailer())
	rec := audit.NewRecorder(db)
	svc.SetAudit(rec)
	bg := context.Background()
	org, ownerID := makeOrg(t, repo, db, bg)
	if _, err := repo.AddMember(bg, uuid.NewString(), org.ID, ownerID, "owner"); err != nil {
		t.Fatal(err)
	}
	ctx := orgctx.WithOrgMember(bg, orgctx.OrgMember{OrgID: org.ID, UserID: ownerID, Role: "owner"})
	ctx = authctx.WithUser(ctx, authctx.User{ID: ownerID, Email: ownerID + "@test.local"})
	ctx = audit.WithIP(ctx, "10.1.1.1")
	return auditFixture{svc: svc, rec: rec, db: db, org: org, owner: ownerID, ctx: ctx}
}

func (f auditFixture) events(t *testing.T, action string) []audit.Row {
	t.Helper()
	rows, _, err := f.rec.List(context.Background(), audit.Filter{OrgID: f.org.ID, Action: action})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func (f auditFixture) expectOne(t *testing.T, action string) audit.Row {
	t.Helper()
	rows := f.events(t, action)
	if len(rows) != 1 {
		t.Fatalf("%s: expected exactly 1 event, got %d", action, len(rows))
	}
	r := rows[0]
	if r.ActorID != f.owner || r.IP != "10.1.1.1" || r.OrgID != f.org.ID {
		t.Fatalf("%s: actor/ip/org not taken from context: %+v", action, r)
	}
	return r
}

func TestAudit_InvitationsAndMembers(t *testing.T) {
	f := newAuditFixture(t)
	bg := context.Background()

	inv, err := f.svc.InviteMember(f.ctx, f.org.ID, "nuevo@acme.cl", "member", f.owner)
	if err != nil {
		t.Fatal(err)
	}
	ev := f.expectOne(t, audit.ActionMemberInvited)
	if ev.EntityID != inv.ID || ev.Metadata["email"] != "nuevo@acme.cl" || ev.Metadata["role"] != "member" {
		t.Fatalf("invite event: %+v", ev)
	}
	for k := range ev.Metadata {
		if k == "token" || k == "token_hash" {
			t.Fatal("invitation token leaked into metadata")
		}
	}

	if err := f.svc.RevokeInvitation(f.ctx, inv.ID, f.org.ID); err != nil {
		t.Fatal(err)
	}
	f.expectOne(t, audit.ActionInvitationRevoked)

	// Aceptar: el aceptante aún no tiene organización activa; el actor es él.
	invitee := seedUser(t, f.db)
	email := invitee + "@test.local"
	if _, err := f.svc.InviteMember(f.ctx, f.org.ID, email, "admin", f.owner); err != nil {
		t.Fatal(err)
	}
	// Recupera el token crudo no es posible; crea la invitación directamente.
	raw, hash, _ := newToken()
	if _, err := f.svc.repo.CreateInvitation(bg, uuid.NewString(), f.org.ID, email, "admin", f.owner, hash, nowPlus()); err != nil {
		t.Fatal(err)
	}
	accCtx := authctx.WithUser(bg, authctx.User{ID: invitee, Email: email})
	if _, err := f.svc.AcceptInvitation(accCtx, raw, invitee, email); err != nil {
		t.Fatal(err)
	}
	acc := f.events(t, audit.ActionInvitationAccepted)
	if len(acc) != 1 || acc[0].ActorID != invitee || acc[0].ActorLabel != email || acc[0].OrgID != f.org.ID {
		t.Fatalf("accept event: %+v", acc)
	}

	if err := f.svc.UpdateMemberRole(f.ctx, f.org.ID, "owner", invitee, "member"); err != nil {
		t.Fatal(err)
	}
	role := f.expectOne(t, audit.ActionMemberRoleChanged)
	if role.EntityID != invitee || role.Metadata["from"] != "admin" || role.Metadata["to"] != "member" {
		t.Fatalf("role event: %+v", role)
	}

	if err := f.svc.RemoveMember(f.ctx, f.org.ID, "owner", invitee); err != nil {
		t.Fatal(err)
	}
	rm := f.expectOne(t, audit.ActionMemberRemoved)
	if rm.EntityID != invitee || rm.Metadata["email"] != email {
		t.Fatalf("remove event: %+v", rm)
	}
}

func TestAudit_FailedOperationLeavesNoEvent(t *testing.T) {
	f := newAuditFixture(t)
	if err := f.svc.RemoveMember(f.ctx, f.org.ID, "owner", uuid.NewString()); err == nil {
		t.Fatal("expected error removing unknown member")
	}
	if err := f.svc.UpdateMemberRole(f.ctx, f.org.ID, "owner", uuid.NewString(), "member"); err == nil {
		t.Fatal("expected error changing role of unknown member")
	}
	if rows := f.events(t, ""); len(rows) != 0 {
		t.Fatalf("failed operations must not be audited, got %d events", len(rows))
	}
}

func TestAudit_OrganizationSettings(t *testing.T) {
	f := newAuditFixture(t)

	// Sin cambios reales: no hay evento.
	if _, err := f.svc.UpdateOrg(f.ctx, f.org.ID, OrgUpdate{Name: f.org.Name}); err != nil {
		t.Fatal(err)
	}
	if len(f.events(t, audit.ActionOrganizationUpdated)) != 0 {
		t.Fatal("an update without changes must not be audited")
	}

	if _, err := f.svc.UpdateOrg(f.ctx, f.org.ID, OrgUpdate{Name: f.org.Name, LegalName: "Legal SpA", City: "Santiago"}); err != nil {
		t.Fatal(err)
	}
	ev := f.expectOne(t, audit.ActionOrganizationUpdated)
	fields, _ := ev.Metadata["fields"].([]any)
	if len(fields) != 2 || fields[0] != "legal_name" || fields[1] != "city" {
		t.Fatalf("changed fields must be names only: %v", ev.Metadata)
	}
	if _, leaked := ev.Metadata["legal_name"]; leaked {
		t.Fatal("values must not be stored, only field names")
	}

	// Logo (sin store configurado el borrado igual se registra).
	if err := f.svc.DeleteOrgLogo(f.ctx, f.org.ID); err != nil {
		t.Fatal(err)
	}
	f.expectOne(t, audit.ActionOrganizationLogoRemoved)
}

func TestAudit_TaxRates(t *testing.T) {
	f := newAuditFixture(t)

	created, err := f.svc.UpsertTaxRate(f.ctx, f.org.ID, "", "IVA", 19, false)
	if err != nil {
		t.Fatal(err)
	}
	ev := f.expectOne(t, audit.ActionTaxRateCreated)
	if ev.EntityID != created.ID || ev.Metadata["name"] != "IVA" {
		t.Fatalf("create event: %+v", ev)
	}

	if _, err := f.svc.UpsertTaxRate(f.ctx, f.org.ID, created.ID, "IVA 19%", 19, true); err != nil {
		t.Fatal(err)
	}
	f.expectOne(t, audit.ActionTaxRateUpdated)

	second, err := f.svc.UpsertTaxRate(f.ctx, f.org.ID, "", "Exento", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SetDefaultTaxRate(f.ctx, f.org.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	def := f.expectOne(t, audit.ActionTaxRateSetDefault)
	if def.EntityID != second.ID || def.Metadata["name"] != "Exento" {
		t.Fatalf("default event: %+v", def)
	}

	if err := f.svc.DeleteTaxRate(f.ctx, f.org.ID, created.ID); err != nil {
		t.Fatal(err)
	}
	del := f.expectOne(t, audit.ActionTaxRateDeleted)
	if del.EntityID != created.ID || del.Metadata["name"] != "IVA 19%" {
		t.Fatalf("delete event must keep the name of the deleted rate: %+v", del)
	}
}

func TestAudit_ImpersonatedActionRecordsSupportAdmin(t *testing.T) {
	f := newAuditFixture(t)
	ctx := authctx.WithImpersonation(f.ctx, authctx.Impersonation{ImpersonatorID: "platform-admin-1"})
	if _, err := f.svc.UpsertTaxRate(ctx, f.org.ID, "", "IVA", 19, false); err != nil {
		t.Fatal(err)
	}
	if ev := f.events(t, audit.ActionTaxRateCreated); len(ev) != 1 || ev[0].ImpersonatorID != "platform-admin-1" {
		t.Fatalf("impersonator missing: %+v", ev)
	}
}

func TestAudit_DeleteOrganizationOnlyLogsToApplicationLog(t *testing.T) {
	f := newAuditFixture(t)
	if err := f.svc.DeleteOrg(f.ctx, f.org.ID); err != nil {
		t.Fatal(err)
	}
	// audit_log cae en cascada con la organización: no puede quedar ninguna fila.
	var n int
	_ = f.db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE org_id = $1`, f.org.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("found %d audit rows for a deleted organization", n)
	}
}

func TestChangedOrgFields(t *testing.T) {
	before := Organization{Name: "Acme", City: "Santiago", Phone: "123"}
	got := changedOrgFields(before, OrgUpdate{Name: " Acme ", City: "Valparaíso", Phone: "123", Email: "a@b.cl"})
	if len(got) != 2 || got[0] != "city" || got[1] != "email" {
		t.Fatalf("changedOrgFields = %v", got)
	}
}

func nowPlus() time.Time { return time.Now().UTC().Add(time.Hour) }
