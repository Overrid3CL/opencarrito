package order_test

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
)

func TestPreciosSalenDelCatalogo_PedidoValido(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	f.svc.SetClock(func() time.Time { return now })
	got, token, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	if got.Number != 1 || got.Status != order.StatusPendingPayment {
		t.Fatalf("pedido %+v", got)
	}
	if got.Totals.Subtotal != 25980 || got.Totals.ShippingTotal != 3990 || got.Totals.Total != 29970 || got.Totals.TaxIncluded != 4785 {
		t.Fatalf("totales %+v", got.Totals)
	}
	if len(got.Items) != 1 || got.Items[0].Name != "Polera negra" || got.Items[0].UnitPrice != 12990 || got.Items[0].Quantity != 2 || got.Items[0].Total != 25980 {
		t.Fatalf("línea %+v", got.Items)
	}
	if !got.ExpiresAt.Equal(now.Add(order.TTL)) {
		t.Fatalf("vence %s", got.ExpiresAt)
	}
	if _, ok := order.HashToken(token); !ok || len(token) != 43 {
		t.Fatalf("token %q", token)
	}
	var hash string
	var rowText string
	if err := f.db.QueryRow(`SELECT token_hash, row_to_json(orders)::text FROM orders WHERE id = $1`, got.ID).Scan(&hash, &rowText); err != nil {
		t.Fatal(err)
	}
	want, _ := order.HashToken(token)
	if hash != want {
		t.Fatalf("hash %s want %s", hash, want)
	}
	if contains(rowText, token) {
		t.Fatal("la fila contiene el token")
	}
	var itemsText string
	if err := f.db.QueryRow(`SELECT COALESCE(json_agg(order_items)::text, '') FROM order_items WHERE order_id = $1`, got.ID).Scan(&itemsText); err != nil {
		t.Fatal(err)
	}
	if contains(itemsText, token) {
		t.Fatal("las líneas contienen el token")
	}
}

func TestPreciosSalenDelCatalogo_ElPrecioCambiaDespuesDeCrearElPedido(t *testing.T) {
	f := newFixture(t)
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	changed := negra()
	changed.Price = 15990
	f.sync(t, changed, blanca())
	again, err := f.svc.GetByID(context.Background(), f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Items[0].UnitPrice != 12990 || again.Totals.Total != 29970 {
		t.Fatalf("el pedido cambió: %+v %+v", again.Items[0], again.Totals)
	}
}

func TestMetodoDeEntrega_RetiroDeshabilitado(t *testing.T) {
	f := newFixture(t)
	_, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-blanca", 1, "pickup", 11990))
	if !errors.Is(err, order.ErrShippingUnavailable) {
		t.Fatalf("err %v", err)
	}
}

func TestMetodoDeEntrega_RetiroHabilitado(t *testing.T) {
	f := newFixture(t)
	f.configureStore(t, true, "3990", true)
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-blanca", 1, "pickup", 11990))
	if err != nil {
		t.Fatal(err)
	}
	if got.Totals.ShippingTotal != 0 || got.Totals.Total != 11990 || got.Address != nil {
		t.Fatalf("totales %+v addr %+v", got.Totals, got.Address)
	}
}

func TestValidacionDelCarrito_ProductoInexistenteYCantidadExcedida(t *testing.T) {
	f := newFixture(t)
	in := input("polera-roja", 1, "delivery", 1)
	in.Items = []pricing.Line{{ProductID: "polera-roja", Quantity: 1}, {ProductID: "polera-negra", Quantity: 6}}
	_, _, err := f.svc.Create(context.Background(), f.principal(false), in)
	var cart *order.CartError
	if !errors.As(err, &cart) {
		t.Fatalf("err %v", err)
	}
	if len(cart.Items) != 2 || cart.Items[0].Code != "not_found" || cart.Items[1].Code != "max_quantity_exceeded" || cart.Items[1].MaxQuantity != 5 {
		t.Fatalf("items %+v", cart.Items)
	}
}

func TestValidacionDelCarrito_ProductoRepetido(t *testing.T) {
	f := newFixture(t)
	in := input("polera-negra", 1, "delivery", 1)
	in.Items = []pricing.Line{{ProductID: "polera-negra", Quantity: 1}, {ProductID: "polera-negra", Quantity: 1}}
	_, _, err := f.svc.Create(context.Background(), f.principal(false), in)
	var cart *order.CartError
	if !errors.As(err, &cart) || len(cart.Items) != 1 || cart.Items[0].Code != "duplicated" {
		t.Fatalf("err %v", err)
	}
}

func TestValidacionDelCarrito_ProductoArchivado(t *testing.T) {
	f := newFixture(t)
	f.sync(t, blanca())
	_, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 1, "delivery", 1))
	var cart *order.CartError
	if !errors.As(err, &cart) || len(cart.Items) != 1 || cart.Items[0].ID != "polera-negra" || cart.Items[0].Code != "not_found" {
		t.Fatalf("err %v", err)
	}
}

func TestConfirmacionDelTotal_TotalDistinto(t *testing.T) {
	f := newFixture(t)
	_, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 25980))
	var changed *order.TotalChangedError
	if !errors.As(err, &changed) {
		t.Fatalf("err %v", err)
	}
	if changed.Totals.Subtotal != 25980 || changed.Totals.ShippingTotal != 3990 || changed.Totals.Total != 29970 || changed.Totals.TaxIncluded != 4785 {
		t.Fatalf("preview %+v", changed.Totals)
	}
	if len(changed.Lines) != 1 || changed.Lines[0].Name != "Polera negra" {
		t.Fatalf("líneas %+v", changed.Lines)
	}
	var orders, counters int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE org_id = $1`, f.orgID).Scan(&orders); err != nil {
		t.Fatal(err)
	}
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM order_counters WHERE org_id = $1`, f.orgID).Scan(&counters); err != nil {
		t.Fatal(err)
	}
	if orders != 0 || counters != 0 {
		t.Fatalf("orders %d counters %d", orders, counters)
	}
}

func TestOrdenDeLasValidaciones_MetodoAntesQueCarrito(t *testing.T) {
	f := newFixture(t)
	_, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-roja", 1, "pickup", 1))
	if !errors.Is(err, order.ErrShippingUnavailable) {
		t.Fatalf("err %v", err)
	}
}

func TestOrdenDeLasValidaciones_CarritoAntesQueTotal(t *testing.T) {
	f := newFixture(t)
	_, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-roja", 1, "delivery", 1))
	var cart *order.CartError
	if !errors.As(err, &cart) {
		t.Fatalf("err %v", err)
	}
}

func TestVencimiento_PedidoVencido(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	f.svc.SetClock(func() time.Time { return now })
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	n, err := f.svc.ExpireDue(context.Background(), now.Add(order.TTL+time.Second))
	if err != nil || n < 1 {
		t.Fatalf("n %d err %v", n, err)
	}
	again, err := f.svc.GetByID(context.Background(), f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Status != order.StatusExpired {
		t.Fatalf("status %s", again.Status)
	}
}

func TestVencimiento_PedidoPagadoNoVence(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	f.svc.SetClock(func() time.Time { return now })
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	tx := begin(t, f.db)
	paidAt := now.Add(time.Minute)
	if err := f.svc.MarkPaid(context.Background(), tx, f.orgID, got.ID, paidAt); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ExpireDue(context.Background(), now.Add(3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	again, err := f.svc.GetByID(context.Background(), f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Status != order.StatusPaid {
		t.Fatalf("status %s", again.Status)
	}
}

func TestMarcarComoPagado_DesdePendienteYDesdeVencido(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	f.svc.SetClock(func() time.Time { return now })
	pending, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	expired, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-blanca", 1, "delivery", 15980))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ExpireDue(context.Background(), now.Add(order.TTL+time.Second)); err != nil {
		t.Fatal(err)
	}
	tx := begin(t, f.db)
	paidAt := now.Add(3 * time.Hour)
	if err := f.svc.MarkPaid(context.Background(), tx, f.orgID, pending.ID, paidAt); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.MarkPaid(context.Background(), tx, f.orgID, expired.ID, paidAt); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{pending.ID, expired.ID} {
		got, err := f.svc.GetByID(context.Background(), f.orgID, id)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != order.StatusPaid || got.PaidAt == nil || !got.PaidAt.Equal(paidAt) {
			t.Fatalf("pedido %+v", got)
		}
	}
}

func TestMarcarComoPagado_PedidoYaPagado(t *testing.T) {
	f := newFixture(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	f.svc.SetClock(func() time.Time { return now })
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	first := now.Add(time.Minute)
	tx := begin(t, f.db)
	if err := f.svc.MarkPaid(context.Background(), tx, f.orgID, got.ID, first); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	tx = begin(t, f.db)
	err = f.svc.MarkPaid(context.Background(), tx, f.orgID, got.ID, now.Add(time.Hour))
	if !errors.Is(err, order.ErrNotPayable) {
		t.Fatalf("err %v", err)
	}
	_ = tx.Rollback()
	again, err := f.svc.GetByID(context.Background(), f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.PaidAt == nil || !again.PaidAt.Equal(first) {
		t.Fatalf("paid_at %+v", again.PaidAt)
	}
}

func TestMarcaDeRevision_MarcarParaRevision(t *testing.T) {
	f := newFixture(t)
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	tx := begin(t, f.db)
	if err := f.svc.FlagForReview(context.Background(), tx, f.orgID, got.ID, "amount_mismatch"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	again, err := f.svc.GetByID(context.Background(), f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Status != order.StatusPendingPayment || !again.NeedsReview || again.ReviewReason != "amount_mismatch" {
		t.Fatalf("pedido %+v", again)
	}
}

func TestItemsTx_LeeLasLineasDentroDeLaTransaccion(t *testing.T) {
	f := newFixture(t)
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	tx := begin(t, f.db)
	defer func() { _ = tx.Rollback() }()
	locked, err := f.svc.GetForUpdate(context.Background(), tx, f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(locked.Items) != 0 {
		t.Fatalf("GetForUpdate trajo líneas: %+v", locked.Items)
	}
	items, err := f.svc.ItemsTx(context.Background(), tx, f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "Polera negra" || items[0].Quantity != 2 || items[0].Total != 25980 {
		t.Fatalf("líneas %+v", items)
	}
	other, err := f.svc.ItemsTx(context.Background(), tx, "otra-organizacion", got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 0 {
		t.Fatalf("otra organización vio las líneas: %+v", other)
	}
}

func TestGetForUpdate_SinLineas(t *testing.T) {
	f := newFixture(t)
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	tx := begin(t, f.db)
	defer func() { _ = tx.Rollback() }()
	locked, err := f.svc.GetForUpdate(context.Background(), tx, f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if locked.ID != got.ID || len(locked.Items) != 0 || locked.Number != 1 {
		t.Fatalf("bloqueado %+v", locked)
	}
}

func TestNumeracion_SecuenciasSeparadas(t *testing.T) {
	f := newFixture(t)
	a, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	live, _, err := f.svc.Create(context.Background(), f.principal(true), input("polera-blanca", 1, "delivery", 15980))
	if err != nil {
		t.Fatal(err)
	}
	if a.Number != 1 || b.Number != 2 || live.Number != 1 || !live.Livemode {
		t.Fatalf("números test %d %d live %d", a.Number, b.Number, live.Number)
	}
}

func TestNumeracion_CreacionConcurrente(t *testing.T) {
	f := newFixture(t)
	var mu sync.Mutex
	numbers := make([]int64, 0, 20)
	var wg sync.WaitGroup
	errCh := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
			if err != nil {
				errCh <- err
				return
			}
			mu.Lock()
			numbers = append(numbers, got.Number)
			mu.Unlock()
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
	sort.Slice(numbers, func(i, j int) bool { return numbers[i] < numbers[j] })
	if len(numbers) != 20 {
		t.Fatalf("números %v", numbers)
	}
	for i, n := range numbers {
		if n != int64(i+1) {
			t.Fatalf("números %v", numbers)
		}
	}
}

func TestGetByTokenAnyStore(t *testing.T) {
	f := newFixture(t)
	_, token, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.GetByTokenAnyStore(context.Background(), token)
	if err != nil || got.OrgID != f.orgID {
		t.Fatalf("got %+v err %v", got, err)
	}
	if _, err := f.svc.GetByToken(context.Background(), f.orgID, true, token); !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("otro modo: %v", err)
	}
	if _, err := f.svc.GetByToken(context.Background(), f.orgID, false, "abc"); !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("mal formado: %v", err)
	}
}

func TestDatosNormalizados(t *testing.T) {
	f := newFixture(t)
	in := input("polera-negra", 2, "delivery", 29970)
	in.Customer.Email = "ana@example.com"
	in.Customer.RUT = "12345678-5"
	got, _, err := f.svc.Create(context.Background(), f.principal(false), in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Customer.Email != "ana@example.com" || got.Customer.RUT != "12345678-5" {
		t.Fatalf("cliente %+v", got.Customer)
	}
}

func begin(t *testing.T, db *sql.DB) *sql.Tx {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	return tx
}

func contains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
