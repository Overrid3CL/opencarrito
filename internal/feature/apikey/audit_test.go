package apikey

import (
	"context"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

// Crear y revocar una key dejan su evento en audit_log, sin la clave ni su hash.
func TestAudit_CreateAndRevokeAreRecorded(t *testing.T) {
	db := testdb.OpenTest(t)
	all := append(auth.Migrations(), organization.Migrations(db)...)
	all = append(all, audit.Migrations()...)
	if err := database.RunMigrations(db, all); err != nil {
		t.Fatal(err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	rec := audit.NewRecorder(db)

	svc, _, _ := newTestService()
	svc.SetAudit(rec)
	ctx := ctxFor(orgID, userID, "owner")

	created, err := svc.Create(ctx, CreateInput{Name: "Integración ERP", Scope: ScopeReadWrite})
	if err != nil {
		t.Fatal(err)
	}
	rows, _, _ := rec.List(context.Background(), audit.Filter{OrgID: orgID, Action: audit.ActionAPIKeyCreated})
	if len(rows) != 1 || rows[0].EntityID != created.Key.ID || rows[0].ActorID != userID || rows[0].Metadata["name"] != "Integración ERP" {
		t.Fatalf("created event: %+v", rows)
	}
	for k, v := range rows[0].Metadata {
		if s, ok := v.(string); ok && (strings.Contains(s, created.Plaintext) || s == HashKey(created.Plaintext)) {
			t.Fatalf("metadata %q leaks the key", k)
		}
	}

	if err := svc.Revoke(ctx, created.Key.ID); err != nil {
		t.Fatal(err)
	}
	rows, _, _ = rec.List(context.Background(), audit.Filter{OrgID: orgID, Action: audit.ActionAPIKeyRevoked})
	if len(rows) != 1 || rows[0].EntityID != created.Key.ID || rows[0].Metadata["name"] != "Integración ERP" {
		t.Fatalf("revoked event: %+v", rows)
	}
}
