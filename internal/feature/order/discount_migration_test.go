package order_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

func TestRestriccionDeTotales_DiscountMayorQueSubtotal(t *testing.T) {
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgID, _ := testdb.SeedOrg(t, db)
	now := time.Now().UTC()

	_, err := db.Exec(`
		INSERT INTO orders (
			id, org_id, livemode, number, token_hash, status, currency,
			subtotal, discount_total, shipping_total, total, tax_included,
			customer_email, customer_name, shipping_method, origin_host,
			created_at, updated_at, expires_at
		) VALUES (
			$1,$2,true,1,$3,'pending_payment','CLP',
			1000,1001,0,0,0,
			'a@example.com','A','pickup','',
			$4,$4,$5
		)`,
		uuid.NewString(), orgID, uuid.NewString(), now, now.Add(2*time.Hour),
	)
	if err == nil {
		t.Fatal("esperaba rechazo con discount_total > subtotal")
	}
}

func TestRestriccionDeTotales_TotalCero(t *testing.T) {
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgID, _ := testdb.SeedOrg(t, db)
	now := time.Now().UTC()

	_, err := db.Exec(`
		INSERT INTO orders (
			id, org_id, livemode, number, token_hash, status, currency,
			subtotal, discount_total, shipping_total, total, tax_included,
			customer_email, customer_name, shipping_method, origin_host,
			created_at, updated_at, expires_at
		) VALUES (
			$1,$2,true,1,$3,'pending_payment','CLP',
			1000,1000,0,0,0,
			'a@example.com','A','pickup','',
			$4,$4,$5
		)`,
		uuid.NewString(), orgID, uuid.NewString(), now, now.Add(2*time.Hour),
	)
	if err == nil {
		t.Fatal("esperaba rechazo con total 0")
	}
}

func TestPedidosAnteriores_DiscountTotalPorDefecto(t *testing.T) {
	// Escenario «Pedidos anteriores»: filas sin descuento explícito
	// quedan con discount_total 0 tras la migración (DEFAULT 0).
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgID, _ := testdb.SeedOrg(t, db)
	now := time.Now().UTC()
	id := uuid.NewString()

	_, err := db.Exec(`
		INSERT INTO orders (
			id, org_id, livemode, number, token_hash, status, currency,
			subtotal, shipping_total, total, tax_included,
			customer_email, customer_name, shipping_method, origin_host,
			created_at, updated_at, expires_at
		) VALUES (
			$1,$2,true,1,$3,'pending_payment','CLP',
			1000,0,1000,159,
			'a@example.com','A','pickup','',
			$4,$4,$5
		)`,
		id, orgID, uuid.NewString(), now, now.Add(2*time.Hour),
	)
	if err != nil {
		t.Fatalf("insert sin discount_total: %v", err)
	}
	var discount int64
	if err := db.QueryRow(`SELECT discount_total FROM orders WHERE id = $1`, id).Scan(&discount); err != nil {
		t.Fatal(err)
	}
	if discount != 0 {
		t.Fatalf("discount_total = %d, want 0", discount)
	}
}

func TestMigracion350_IdempotenteYUnaSolaRestriccion(t *testing.T) {
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	sqlBytes, err := os.ReadFile(migration350Path(t))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := db.Exec(string(sqlBytes)); err != nil {
			t.Fatalf("reaplicar 350 (%d): %v", i, err)
		}
	}
	var n int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM pg_constraint
		WHERE conrelid = 'orders'::regclass AND conname = 'orders_totals_check'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("restricciones orders_totals_check = %d, want 1", n)
	}
	var old int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM pg_constraint
		WHERE conrelid = 'orders'::regclass AND conname = 'orders_check'`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if old != 0 {
		t.Fatal("orders_check debería haberse eliminado")
	}
}

func migration350Path(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	return filepath.Join(filepath.Dir(file), "migrations", "350_order_discount.sql")
}
