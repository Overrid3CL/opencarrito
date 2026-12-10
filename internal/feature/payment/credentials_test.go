package payment_test

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment/gateway/flow"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func openPayDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	return db
}

func testBox(t *testing.T) *secretbox.Box {
	t.Helper()
	box, err := secretbox.New(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return box
}

type credFields struct{}

func (credFields) CredentialFields() []payment.CredentialField {
	return []payment.CredentialField{
		{Key: "api_key", Label: "API Key", Hint: true},
		{Key: "secret_key", Label: "Secret Key", Secret: true},
	}
}

type plainGate struct{ credFields }

func (plainGate) ID() string    { return "flow" }
func (plainGate) Label() string { return "Flow" }
func (plainGate) Create(context.Context, payment.GatewayConfig, payment.CreateInput) (payment.CreateResult, error) {
	return payment.CreateResult{}, nil
}
func (plainGate) Fetch(context.Context, payment.GatewayConfig, string) (payment.ProviderState, error) {
	return payment.ProviderState{}, nil
}

type readyGate struct {
	plainGate
	ready bool
}

func (g readyGate) LiveReady() bool { return g.ready }

func registerStore(t *testing.T, db *sql.DB, box *secretbox.Box, gw payment.Gateway) *payment.CredentialStore {
	t.Helper()
	store := payment.NewCredentialStore(db, box)
	reg := payment.NewRegistry()
	if err := reg.Register(payment.Registration{Gateway: gw, Config: store.StoredConfig(gw.ID())}); err != nil {
		t.Fatal(err)
	}
	store.SetRegistry(reg)
	return store
}

func TestGuardarCredenciales(t *testing.T) {
	db := openPayDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	store := registerStore(t, db, testBox(t), plainGate{})
	sc := scope.Scope{OrgID: orgID, UserID: userID}
	ctx := context.Background()
	liveKey := "live-api-key-9z9z"
	liveSecret := "live-secret-value-qq11"
	if err := store.Save(ctx, sc, "flow", true, map[string]string{
		"api_key": liveKey, "secret_key": liveSecret,
	}, ""); err != nil {
		t.Fatal(err)
	}
	publicID := "public-api-key-1a2b"
	privateID := "super-secret-value-zz99"
	if err := store.Save(ctx, sc, "flow", false, map[string]string{
		"api_key": publicID, "secret_key": privateID,
	}, privateID); err != nil {
		t.Fatal(err)
	}
	var enc []byte
	var hint string
	var enabled bool
	err := db.QueryRow(`
		SELECT credentials_enc, hint, enabled
		FROM gateway_configs
		WHERE org_id = $1 AND gateway = 'flow' AND livemode = false`, orgID).Scan(&enc, &hint, &enabled)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(enc, []byte(publicID)) || bytes.Contains(enc, []byte(privateID)) {
		t.Fatal("credentials_enc contiene un valor en claro")
	}
	if hint != "••••1a2b" {
		t.Fatalf("pista = %q", hint)
	}
	if enabled {
		t.Fatal("guardar cambió enabled")
	}
	got, _, ok, err := store.Load(ctx, orgID, "flow", true)
	if err != nil || !ok || got["api_key"] != liveKey || got["secret_key"] != liveSecret {
		t.Fatalf("el modo real cambió: %+v ok=%v err=%v", got, ok, err)
	}
}

func TestFilaCopiadaAOtraTienda(t *testing.T) {
	db := openPayDB(t)
	orgA, userA := testdb.SeedOrg(t, db)
	orgB, _ := testdb.SeedOrg(t, db)
	store := registerStore(t, db, testBox(t), plainGate{})
	ctx := context.Background()
	if err := store.Save(ctx, scope.Scope{OrgID: orgA, UserID: userA}, "flow", false, map[string]string{
		"api_key": "api-de-a-1111", "secret_key": "secreto-de-a",
	}, ""); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(`
		INSERT INTO gateway_configs (org_id, gateway, livemode, enabled, credentials_enc, hint, created_at, updated_at)
		SELECT $1, gateway, livemode, enabled, credentials_enc, hint, created_at, updated_at
		FROM gateway_configs
		WHERE org_id = $2 AND gateway = 'flow' AND livemode = false`, orgB, orgA)
	if err != nil {
		t.Fatal(err)
	}
	creds, _, ok, err := store.Load(ctx, orgB, "flow", false)
	if err == nil || ok || len(creds) != 0 {
		t.Fatalf("copiar la fila no falló: creds=%v ok=%v err=%v", creds, ok, err)
	}
}

func TestHabilitarSinCredenciales(t *testing.T) {
	db := openPayDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	store := registerStore(t, db, testBox(t), plainGate{})
	sc := scope.Scope{OrgID: orgID, UserID: userID}
	err := store.SetEnabled(context.Background(), sc, "flow", false, true)
	if err == nil || err.Error() == "" {
		t.Fatal("habilitar sin credenciales no falló")
	}
	if err != payment.ErrCredentialsMissing {
		t.Fatalf("err = %v", err)
	}
	_, enabled, ok, loadErr := store.Load(context.Background(), orgID, "flow", false)
	if loadErr != nil || ok || enabled {
		t.Fatalf("quedó habilitada: enabled=%v ok=%v err=%v", enabled, ok, loadErr)
	}
}

func TestDesarrolloSinClaveMaestra(t *testing.T) {
	db := openPayDB(t)
	orgID, userID := testdb.SeedOrg(t, db)
	box, err := secretbox.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	store := registerStore(t, db, box, plainGate{})
	err = store.Save(context.Background(), scope.Scope{OrgID: orgID, UserID: userID}, "flow", false, map[string]string{
		"api_key": "api-sin-clave", "secret_key": "secreto-sin-clave",
	}, "")
	if err != payment.ErrSecretsKeyMissing {
		t.Fatalf("err = %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM gateway_configs WHERE org_id = $1`, orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("se guardaron %d filas", n)
	}
}

func TestLiveAvailable(t *testing.T) {
	if !payment.LiveAvailable(plainGate{}) {
		t.Fatal("una pasarela sin LiveGate debe poder habilitarse en modo real")
	}
	if !payment.LiveAvailable(readyGate{ready: true}) {
		t.Fatal("LiveReady true debe poder habilitarse")
	}
	if payment.LiveAvailable(readyGate{ready: false}) {
		t.Fatal("LiveReady false no debe poder habilitarse en modo real")
	}
	if payment.ErrLiveNotVerified == nil {
		t.Fatal("falta ErrLiveNotVerified")
	}
}

func TestCredencialesDeOtraTienda(t *testing.T) {
	db := openPayDB(t)
	orgA, userA := testdb.SeedOrg(t, db)
	orgB, userB := testdb.SeedOrg(t, db)
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		seen = append(seen, r.PostForm.Get("apiKey"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"url":"https://sandbox.flow.cl/pay","token":"tok","flowOrder":1}`))
	}))
	t.Cleanup(srv.Close)
	gw := flow.New(flow.Options{BaseURLTest: srv.URL, HTTPClient: srv.Client()})
	store := registerStore(t, db, testBox(t), gw)
	ctx := context.Background()
	save := func(orgID, userID, apiKey, secret string) {
		t.Helper()
		sc := scope.Scope{OrgID: orgID, UserID: userID}
		err := store.Save(ctx, sc, flow.ID, false, map[string]string{
			"api_key": apiKey, "secret_key": secret,
		}, "")
		if err != nil {
			t.Fatal(err)
		}
		if err := store.SetEnabled(ctx, sc, flow.ID, false, true); err != nil {
			t.Fatal(err)
		}
	}
	const keyA, keyB = "api-tienda-a-1111", "api-tienda-b-2222"
	save(orgA, userA, keyA, "secreto-tienda-a")
	save(orgB, userB, keyB, "secreto-tienda-b")
	charge := func(orgID string) {
		t.Helper()
		cfg, enabled, err := store.StoredConfig(flow.ID).GatewayConfig(ctx, orgID, false)
		if err != nil || !enabled {
			t.Fatalf("config %s enabled=%v err=%v", orgID, enabled, err)
		}
		if _, err := gw.Create(ctx, cfg, payment.CreateInput{
			PaymentID: "pay-" + orgID, Amount: 29970, Currency: "CLP",
			Subject: "Pedido", CustomerEmail: "ana@example.com",
			ReturnURL: "https://tienda.example/volver", NotifyURL: "https://tienda.example/aviso",
		}); err != nil {
			t.Fatal(err)
		}
	}
	charge(orgA)
	charge(orgB)
	if len(seen) != 2 || seen[0] != keyA || seen[1] != keyB {
		t.Fatalf("cobros = %v", seen)
	}
	if seen[0] == keyB || seen[1] == keyA {
		t.Fatal("un cobro usó las credenciales de la otra tienda")
	}
}
