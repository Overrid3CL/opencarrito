package webhook_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func newEndpointEnv(t *testing.T) (*webhook.Store, *sql.DB, string) {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	orgID, _ := testdb.SeedOrg(t, db)
	return webhook.NewStore(db, box), db, orgID
}

func TestStore_Regenerar(t *testing.T) {
	store, _, orgID := newEndpointEnv(t)
	ctx := context.Background()
	first, created, err := store.Save(ctx, orgID, false, "https://a.example/hook", true)
	if err != nil || !created || first == "" {
		t.Fatalf("save: created=%v secret=%q err=%v", created, first, err)
	}
	oldRaw, err := webhook.ParseSecret(first)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.RotateSecret(ctx, orgID, false)
	if err != nil {
		t.Fatal(err)
	}
	if second == "" || second == first {
		t.Fatalf("nuevo secreto inválido: %q", second)
	}
	ep, ok, err := store.Get(ctx, orgID, false)
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	newRaw, err := webhook.ParseSecret(second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ep.Secret, newRaw) {
		t.Fatal("Get no devolvió el secreto nuevo")
	}
	body := []byte(`{"ok":true}`)
	id := "evt_test"
	sigNew := webhook.Sign(newRaw, id, vectorTimestamp, body)
	if webhook.Verify(oldRaw, id, vectorTimestamp, body, sigNew) {
		t.Fatal("el secreto anterior no debió verificar la firma nueva")
	}
	if !webhook.Verify(newRaw, id, vectorTimestamp, body, sigNew) {
		t.Fatal("la firma con el secreto nuevo debe verificar")
	}
}

func TestStore_EnLaBaseDeDatos(t *testing.T) {
	store, db, orgID := newEndpointEnv(t)
	ctx := context.Background()
	plain, _, err := store.Save(ctx, orgID, false, "https://a.example/hook", true)
	if err != nil {
		t.Fatal(err)
	}
	secretBytes, err := webhook.ParseSecret(plain)
	if err != nil {
		t.Fatal(err)
	}
	var enc []byte
	if err := db.QueryRow(`SELECT secret_enc FROM webhook_endpoints WHERE org_id = $1 AND livemode = false`, orgID).Scan(&enc); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(enc, []byte(plain)) || bytes.Contains(enc, secretBytes) {
		t.Fatal("el secreto aparece en claro en secret_enc")
	}
}

func TestStore_AislamientoPorOrganizacion(t *testing.T) {
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	store := webhook.NewStore(db, box)
	orgA, _ := testdb.SeedOrg(t, db)
	orgB, _ := testdb.SeedOrg(t, db)
	ctx := context.Background()
	if _, _, err := store.Save(ctx, orgA, false, "https://a.example/hook", true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Save(ctx, orgB, false, "https://b.example/hook", true); err != nil {
		t.Fatal(err)
	}
	a, ok, err := store.Get(ctx, orgA, false)
	if err != nil || !ok || a.URL != "https://a.example/hook" {
		t.Fatalf("A: %#v ok=%v err=%v", a, ok, err)
	}
	b, ok, err := store.Get(ctx, orgB, false)
	if err != nil || !ok || b.URL != "https://b.example/hook" {
		t.Fatalf("B: %#v ok=%v err=%v", b, ok, err)
	}
	if err := store.SetEnabled(ctx, orgA, false, false); err != nil {
		t.Fatal(err)
	}
	a2, _, _ := store.Get(ctx, orgA, false)
	b2, _, _ := store.Get(ctx, orgB, false)
	if a2.Enabled || !b2.Enabled {
		t.Fatalf("aislamiento roto: A.enabled=%v B.enabled=%v", a2.Enabled, b2.Enabled)
	}
}
