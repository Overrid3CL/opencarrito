package client_test

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

func auditEvents(t *testing.T, rec *audit.Recorder, orgID, action string) []audit.Row {
	t.Helper()
	rows, _, err := rec.List(context.Background(), audit.Filter{OrgID: orgID, Action: action})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// Crear, editar, archivar y restaurar dejan cada uno su evento en audit_log, solo en la
// organización del actor.
func TestAudit_ClientLifecycleIsRecordedPerOrganization(t *testing.T) {
	f := setupTwoOrgs(t)
	rec := audit.NewRecorder(f.db)
	svc := client.NewService(f.repo, client.ServiceOptions{AuditLog: rec})
	ctxA := audit.WithIP(ctxFor(context.Background(), f.a, "owner"), "192.0.2.10")

	created, err := svc.Create(ctxA, bundleFor(f.bClient))
	if err != nil {
		t.Fatal(err)
	}
	id := created.Client.ID
	ev := auditEvents(t, rec, f.a.OrgID, audit.ActionClientCreated)
	if len(ev) != 1 || ev[0].EntityID != id || ev[0].EntityType != audit.EntityClient ||
		ev[0].ActorID != f.a.UserID || ev[0].IP != "192.0.2.10" || ev[0].Metadata["name"] != created.Client.Name {
		t.Fatalf("created event: %+v", ev)
	}

	upd := bundleFor(created)
	upd.Name = "Nombre nuevo"
	if _, err := svc.Update(ctxA, id, upd); err != nil {
		t.Fatal(err)
	}
	ev = auditEvents(t, rec, f.a.OrgID, audit.ActionClientUpdated)
	if len(ev) != 1 {
		t.Fatalf("updated events: %+v", ev)
	}
	fields, _ := ev[0].Metadata["fields"].([]any)
	foundName := false
	for _, fl := range fields {
		if fl == "name" {
			foundName = true
		}
	}
	if !foundName {
		t.Fatalf("updated event must list the changed field names: %v", ev[0].Metadata)
	}

	if err := svc.Archive(ctxA, id); err != nil {
		t.Fatal(err)
	}
	if got := auditEvents(t, rec, f.a.OrgID, audit.ActionClientArchived); len(got) != 1 || got[0].EntityID != id {
		t.Fatalf("archived events: %+v", got)
	}
	if err := svc.Restore(ctxA, id); err != nil {
		t.Fatal(err)
	}
	if got := auditEvents(t, rec, f.a.OrgID, audit.ActionClientRestored); len(got) != 1 {
		t.Fatalf("restored events: %+v", got)
	}

	// Nada de lo anterior es visible desde la organización B.
	if all := auditEvents(t, rec, f.b.OrgID, ""); len(all) != 0 {
		t.Fatalf("org B must not see org A's events: %+v", all)
	}
}

// Una escritura por API key (sin usuario autenticado) conserva a la credencial como actor.
func TestAudit_ClientCreatedByAPIKeyActor(t *testing.T) {
	f := setupTwoOrgs(t)
	rec := audit.NewRecorder(f.db)
	svc := client.NewService(f.repo, client.ServiceOptions{AuditLog: rec})

	ctx := ctxFor(context.Background(), f.a, "owner")
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: f.a.OrgID, UserID: f.a.UserID})
	ctx = audit.WithActor(ctx, audit.Actor{Type: audit.ActorAPIKey, ID: "key-1", Label: "Integración ERP"})
	if _, err := svc.Create(ctx, bundleFor(f.bClient)); err != nil {
		t.Fatal(err)
	}
	ev := auditEvents(t, rec, f.a.OrgID, audit.ActionClientCreated)
	if len(ev) != 1 || ev[0].ActorType != audit.ActorAPIKey || ev[0].ActorID != "key-1" || ev[0].ActorLabel != "Integración ERP" {
		t.Fatalf("api key actor not recorded: %+v", ev)
	}
}

// Un cliente rechazado por validación no deja evento.
func TestAudit_FailedClientCreateLeavesNoEvent(t *testing.T) {
	f := setupTwoOrgs(t)
	rec := audit.NewRecorder(f.db)
	svc := client.NewService(f.repo, client.ServiceOptions{AuditLog: rec})
	ctxA := ctxFor(context.Background(), f.a, "owner")

	if _, err := svc.Create(ctxA, client.BundleInput{}); err == nil {
		t.Fatal("expected validation error")
	}
	if all := auditEvents(t, rec, f.a.OrgID, ""); len(all) != 0 {
		t.Fatalf("no event expected, got %+v", all)
	}
}
