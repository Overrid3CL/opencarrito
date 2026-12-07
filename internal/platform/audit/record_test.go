package audit_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

// ── Resolución desde el contexto (sin base de datos) ─────────────────────────

func baseCtx() context.Context {
	ctx := context.Background()
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "org-1", UserID: "u-1", Role: "admin"})
	ctx = authctx.WithUser(ctx, authctx.User{ID: "u-1", Email: "ana@acme.cl"})
	return audit.WithIP(ctx, "203.0.113.9")
}

func TestResolve_TakesOrgActorAndIPFromContext(t *testing.T) {
	row, err := audit.Resolve(baseCtx(), audit.Entry{Action: audit.ActionClientCreated, EntityType: "client", EntityID: "c-1"})
	if err != nil {
		t.Fatal(err)
	}
	if row.OrgID != "org-1" || row.ActorType != audit.ActorUser || row.ActorID != "u-1" ||
		row.ActorLabel != "ana@acme.cl" || row.IP != "203.0.113.9" || row.ImpersonatorID != "" {
		t.Fatalf("unexpected row: %+v", row)
	}
	if row.OccurredAt.IsZero() || row.OccurredAt.Location() != time.UTC {
		t.Fatalf("occurred_at must be set in UTC: %v", row.OccurredAt)
	}
}

func TestResolve_ImpersonationRecordsSupportAdmin(t *testing.T) {
	ctx := authctx.WithImpersonation(baseCtx(), authctx.Impersonation{ImpersonatorID: "admin-9", ExpiresAt: time.Now().Add(time.Hour)})
	row, err := audit.Resolve(ctx, audit.Entry{Action: audit.ActionMemberRemoved})
	if err != nil {
		t.Fatal(err)
	}
	if row.ImpersonatorID != "admin-9" || row.ActorID != "u-1" {
		t.Fatalf("impersonator must be recorded next to the impersonated user: %+v", row)
	}
}

func TestResolve_ExplicitOverridesWin(t *testing.T) {
	row, err := audit.Resolve(baseCtx(), audit.Entry{
		OrgID: "org-2", IP: "198.51.100.1", Action: audit.ActionInvitationAccepted,
		Actor: &audit.Actor{Type: audit.ActorUser, ID: "u-2", Label: "bea@acme.cl"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if row.OrgID != "org-2" || row.IP != "198.51.100.1" || row.ActorID != "u-2" || row.ActorLabel != "bea@acme.cl" {
		t.Fatalf("overrides ignored: %+v", row)
	}
}

func TestResolve_APIKeyActorWithoutUser(t *testing.T) {
	ctx := orgctx.WithOrgMember(context.Background(), orgctx.OrgMember{OrgID: "org-1"})
	ctx = audit.WithActor(ctx, audit.Actor{Type: audit.ActorAPIKey, ID: "key-1", Label: "Integración ERP"})
	// Una impersonación no se mezcla con actores que no son usuarios.
	ctx = authctx.WithImpersonation(ctx, authctx.Impersonation{ImpersonatorID: "admin-9"})
	row, err := audit.Resolve(ctx, audit.Entry{Action: audit.ActionClientCreated})
	if err != nil {
		t.Fatal(err)
	}
	if row.ActorType != audit.ActorAPIKey || row.ActorID != "key-1" || row.ActorLabel != "Integración ERP" || row.ImpersonatorID != "" {
		t.Fatalf("api key actor not resolved: %+v", row)
	}
}

func TestResolve_SystemActorWhenNoUser(t *testing.T) {
	ctx := orgctx.WithOrgMember(context.Background(), orgctx.OrgMember{OrgID: "org-1"})
	row, err := audit.Resolve(ctx, audit.Entry{Action: audit.ActionClientUpdated})
	if err != nil {
		t.Fatal(err)
	}
	if row.ActorType != audit.ActorSystem || row.ActorID != "" {
		t.Fatalf("expected system actor: %+v", row)
	}
}

func TestResolve_RejectsMissingOrgOrAction(t *testing.T) {
	if _, err := audit.Resolve(context.Background(), audit.Entry{Action: "x.y"}); !errors.Is(err, audit.ErrNoOrg) {
		t.Fatalf("expected ErrNoOrg, got %v", err)
	}
	if _, err := audit.Resolve(baseCtx(), audit.Entry{}); err == nil {
		t.Fatal("empty action must be rejected")
	}
}

func TestSanitizeMetadata_DropsSensitiveKeys(t *testing.T) {
	got := audit.SanitizeMetadata(map[string]any{
		"name":        "Acme",
		"password":    "x",
		"Reset_Token": "y",
		"api_key":     "z",
		"token_hash":  "h",
		"nested":      map[string]any{"client_secret": "s", "ok": 1},
		"list":        []any{map[string]any{"otp": "1", "keep": true}},
		"fields":      []string{"name"},
	})
	for _, k := range []string{"password", "Reset_Token", "api_key", "token_hash"} {
		if _, ok := got[k]; ok {
			t.Errorf("sensitive key %q was kept", k)
		}
	}
	nested := got["nested"].(map[string]any)
	if _, ok := nested["client_secret"]; ok || nested["ok"] != 1 {
		t.Errorf("nested not sanitized: %v", nested)
	}
	item := got["list"].([]any)[0].(map[string]any)
	if _, ok := item["otp"]; ok || item["keep"] != true {
		t.Errorf("list item not sanitized: %v", item)
	}
	if got["name"] != "Acme" {
		t.Errorf("regular keys must be kept")
	}
}

func TestAllActions_AreUniqueAndWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range audit.AllActions() {
		if seen[a] || !strings.Contains(a, ".") {
			t.Errorf("bad or duplicated action %q", a)
		}
		seen[a] = true
	}
}

func TestNilRecorderIsNoop(t *testing.T) {
	var r *audit.Recorder
	r.Record(baseCtx(), audit.Entry{Action: audit.ActionClientCreated})
	if err := r.RecordTx(baseCtx(), nil, audit.Entry{Action: audit.ActionClientCreated}); err != nil {
		t.Fatal(err)
	}
	if jobs := audit.CleanupJobs(r, 30); jobs != nil {
		t.Fatal("nil recorder must not register jobs")
	}
}

func TestCleanupJobs_OnlyWhenRetentionPositive(t *testing.T) {
	r := audit.NewRecorder(nil)
	if audit.CleanupJobs(r, 0) != nil || audit.CleanupJobs(r, -5) != nil {
		t.Fatal("retention <= 0 must keep everything (no job)")
	}
	jobs := audit.CleanupJobs(r, 90)
	if len(jobs) != 1 || jobs[0].Name == "" || jobs[0].RunRows == nil || jobs[0].Interval <= 0 {
		t.Fatalf("unexpected jobs: %+v", jobs)
	}
}

// ── Base de datos ────────────────────────────────────────────────────────────

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testdb.OpenTest(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return db
}

func ctxFor(orgID, userID, email string) context.Context {
	ctx := orgctx.WithOrgMember(context.Background(), orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: "admin"})
	ctx = authctx.WithUser(ctx, authctx.User{ID: userID, Email: email})
	return audit.WithIP(ctx, "10.0.0.7")
}

func TestRecord_PersistsAndLists(t *testing.T) {
	db := openDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	rec := audit.NewRecorder(db)
	ctx := ctxFor(orgID, userID, "ana@acme.cl")

	rec.Record(ctx, audit.Entry{Action: audit.ActionClientCreated, EntityType: audit.EntityClient, EntityID: "c-1",
		Metadata: map[string]any{"name": "Acme", "password": "nope"}})

	rows, total, err := rec.List(context.Background(), audit.Filter{OrgID: orgID})
	if err != nil || total != 1 || len(rows) != 1 {
		t.Fatalf("list: total=%d rows=%d err=%v", total, len(rows), err)
	}
	r := rows[0]
	if r.Action != audit.ActionClientCreated || r.ActorID != userID || r.ActorLabel != "ana@acme.cl" ||
		r.IP != "10.0.0.7" || r.EntityID != "c-1" || r.Metadata["name"] != "Acme" {
		t.Fatalf("unexpected row: %+v", r)
	}
	if _, leaked := r.Metadata["password"]; leaked {
		t.Fatal("sensitive metadata was persisted")
	}
}

func TestRecord_ActorEmailIsFrozenAfterUserDeletion(t *testing.T) {
	db := openDB(t)
	orgID, _ := testdb.SeedOrg(t, db)
	// Usuario aparte, que se borrará: el evento debe sobrevivir con su email.
	extra := "gone-" + orgID[:8]
	if _, err := db.Exec(`INSERT INTO users (id, email, password_hash, role, created_at, workos_user_id) VALUES ($1,$2,'','user',$3,NULL)`,
		extra, extra+"@test.local", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	rec := audit.NewRecorder(db)
	rec.Record(ctxFor(orgID, extra, extra+"@test.local"), audit.Entry{Action: audit.ActionMemberRemoved})
	if _, err := db.Exec(`DELETE FROM users WHERE id = $1`, extra); err != nil {
		t.Fatal(err)
	}
	rows, _, err := rec.List(context.Background(), audit.Filter{OrgID: orgID})
	if err != nil || len(rows) != 1 || rows[0].ActorLabel != extra+"@test.local" {
		t.Fatalf("event must survive user deletion: rows=%+v err=%v", rows, err)
	}
}

func TestRecord_ImpersonationPersisted(t *testing.T) {
	db := openDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	rec := audit.NewRecorder(db)
	ctx := authctx.WithImpersonation(ctxFor(orgID, userID, "ana@acme.cl"), authctx.Impersonation{ImpersonatorID: "admin-1"})
	rec.Record(ctx, audit.Entry{Action: audit.ActionOrganizationUpdated})
	rows, _, _ := rec.List(context.Background(), audit.Filter{OrgID: orgID})
	if len(rows) != 1 || rows[0].ImpersonatorID != "admin-1" {
		t.Fatalf("impersonator not persisted: %+v", rows)
	}
}

func TestRecord_FailureDoesNotBreakCaller(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	db := openDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	// Organización inexistente: viola la FK. Record no debe paniquear ni propagar.
	audit.NewRecorder(db).Record(ctxFor("00000000-0000-0000-0000-000000000000", userID, "a@b.c"),
		audit.Entry{Action: audit.ActionClientCreated})
	if !strings.Contains(buf.String(), "audit: record failed") {
		t.Fatalf("failure must be logged, got: %q", buf.String())
	}
	// Sin organización en el contexto: se descarta con aviso.
	buf.Reset()
	audit.NewRecorder(db).Record(context.Background(), audit.Entry{Action: audit.ActionClientCreated})
	if !strings.Contains(buf.String(), "audit: event dropped") {
		t.Fatalf("dropped event must be logged, got: %q", buf.String())
	}
	// Base cerrada.
	closed, err := sql.Open("pgx", "postgres://postgres@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err == nil {
		_ = closed.Close()
		audit.NewRecorder(closed).Record(ctxFor(orgID, userID, "a@b.c"), audit.Entry{Action: audit.ActionClientCreated})
	}
}

func TestRecordTx_ReturnsErrorAndRollsBackWithCaller(t *testing.T) {
	db := openDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	rec := audit.NewRecorder(db)
	ctx := ctxFor(orgID, userID, "ana@acme.cl")

	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := rec.RecordTx(ctx, tx, audit.Entry{Action: audit.ActionClientCreated}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, total, _ := rec.List(ctx, audit.Filter{OrgID: orgID}); total != 0 {
		t.Fatalf("rolled back event must not persist, total=%d", total)
	}

	// Un error de registro sí se devuelve en la variante transaccional.
	tx2, _ := db.Begin()
	defer func() { _ = tx2.Rollback() }()
	if err := rec.RecordTx(context.Background(), tx2, audit.Entry{Action: audit.ActionClientCreated}); !errors.Is(err, audit.ErrNoOrg) {
		t.Fatalf("expected ErrNoOrg, got %v", err)
	}
}

func seedEvents(t *testing.T, db *sql.DB, orgID string, specs []struct {
	action, actor string
	at            time.Time
}) {
	t.Helper()
	for _, s := range specs {
		_, err := db.Exec(`INSERT INTO audit_log (id, org_id, actor_type, actor_id, actor_label, action, occurred_at)
			VALUES (gen_random_uuid()::text, $1, 'user', $2, $2 || '@acme.cl', $3, $4)`, orgID, s.actor, s.action, s.at.UTC())
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestList_FiltersPaginationAndActors(t *testing.T) {
	db := openDB(t)
	orgID, _ := testdb.SeedOrg(t, db)
	rec := audit.NewRecorder(db)
	day := func(d int) time.Time { return time.Date(2026, 3, d, 12, 0, 0, 0, time.UTC) }
	seedEvents(t, db, orgID, []struct {
		action, actor string
		at            time.Time
	}{
		{audit.ActionClientCreated, "ana", day(1)},
		{audit.ActionClientUpdated, "ana", day(2)},
		{audit.ActionMemberInvited, "bea", day(3)},
		{audit.ActionClientCreated, "bea", day(4)},
		{audit.ActionMemberRemoved, "ana", day(5)},
	})
	ctx := context.Background()

	_, total, _ := rec.List(ctx, audit.Filter{OrgID: orgID})
	if total != 5 {
		t.Fatalf("total = %d", total)
	}
	rows, total, _ := rec.List(ctx, audit.Filter{OrgID: orgID, Action: audit.ActionClientCreated})
	if total != 2 || len(rows) != 2 {
		t.Fatalf("action filter: total=%d rows=%d", total, len(rows))
	}
	rows, total, _ = rec.List(ctx, audit.Filter{OrgID: orgID, ActorID: "bea"})
	if total != 2 || rows[0].Action != audit.ActionClientCreated { // más reciente primero
		t.Fatalf("actor filter: total=%d rows=%+v", total, rows)
	}
	// Rango: From inclusivo, To exclusivo.
	rows, total, _ = rec.List(ctx, audit.Filter{OrgID: orgID, From: day(2), To: day(4)})
	if total != 2 || rows[0].ActorID != "bea" || rows[1].Action != audit.ActionClientUpdated {
		t.Fatalf("range filter: total=%d rows=%+v", total, rows)
	}
	// Filtros combinados.
	_, total, _ = rec.List(ctx, audit.Filter{OrgID: orgID, ActorID: "ana", Action: audit.ActionClientCreated, From: day(1), To: day(5)})
	if total != 1 {
		t.Fatalf("combined filter total = %d", total)
	}
	// Paginación estable: página 2 de tamaño 2.
	rows, total, _ = rec.List(ctx, audit.Filter{OrgID: orgID, Page: 2, PageSize: 2})
	if total != 5 || len(rows) != 2 || rows[0].Action != audit.ActionMemberInvited {
		t.Fatalf("page 2: total=%d rows=%+v", total, rows)
	}
	rows, _, _ = rec.List(ctx, audit.Filter{OrgID: orgID, Page: 3, PageSize: 2})
	if len(rows) != 1 {
		t.Fatalf("last page rows = %d", len(rows))
	}
	// Exportación con tope.
	ex, err := rec.Export(ctx, audit.Filter{OrgID: orgID}, 3)
	if err != nil || len(ex) != 3 {
		t.Fatalf("export limit: %d err=%v", len(ex), err)
	}
	// Actores distintos.
	actors, err := rec.ListActors(ctx, orgID)
	if err != nil || len(actors) != 2 {
		t.Fatalf("actors = %+v err=%v", actors, err)
	}
	if _, _, err := rec.List(ctx, audit.Filter{}); !errors.Is(err, audit.ErrNoOrg) {
		t.Fatal("a listing without organization must be rejected")
	}
}

func TestCleanup_DeletesOnlyOlderThanCutoff(t *testing.T) {
	db := openDB(t)
	orgID, _ := testdb.SeedOrg(t, db)
	rec := audit.NewRecorder(db)
	now := time.Now().UTC()
	seedEvents(t, db, orgID, []struct {
		action, actor string
		at            time.Time
	}{
		{audit.ActionClientCreated, "ana", now.AddDate(0, 0, -400)},
		{audit.ActionClientCreated, "ana", now.AddDate(0, 0, -100)},
		{audit.ActionClientCreated, "ana", now.AddDate(0, 0, -1)},
	})
	n, err := rec.Cleanup(context.Background(), now.AddDate(0, 0, -90))
	if err != nil {
		t.Fatal(err)
	}
	if n < 2 {
		t.Fatalf("deleted = %d, want >= 2", n)
	}
	_, total, _ := rec.List(context.Background(), audit.Filter{OrgID: orgID})
	if total != 1 {
		t.Fatalf("remaining = %d, want 1", total)
	}
	// El job usa la misma lógica.
	jobs := audit.CleanupJobs(rec, 30)
	if _, err := jobs[0].RunRows(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestAuditLog_CascadesWithOrganization(t *testing.T) {
	db := openDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	rec := audit.NewRecorder(db)
	rec.Record(ctxFor(orgID, userID, "a@b.c"), audit.Entry{Action: audit.ActionClientCreated})
	if _, err := db.Exec(`DELETE FROM organizations WHERE id = $1`, orgID); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE org_id = $1`, orgID).Scan(&n)
	if n != 0 {
		t.Fatalf("audit_log rows must cascade with the organization, found %d", n)
	}
}

// El middleware de API keys deja al creador como usuario y a la key en authctx.APIKey:
// el actor registrado debe ser la credencial, no el creador.
func TestResolve_APIKeyFromAuthctxWinsOverCreatorUser(t *testing.T) {
	ctx := baseCtx() // usuario u-1 (el creador de la key)
	ctx = authctx.WithAPIKey(ctx, authctx.APIKey{ID: "key-7", Name: "Integración ERP", Prefix: "emb_live_ab"})
	row, err := audit.Resolve(ctx, audit.Entry{Action: audit.ActionClientCreated})
	if err != nil {
		t.Fatal(err)
	}
	if row.ActorType != audit.ActorAPIKey || row.ActorID != "key-7" || row.ActorLabel != "Integración ERP" {
		t.Fatalf("actor must be the API key: %+v", row)
	}
}
