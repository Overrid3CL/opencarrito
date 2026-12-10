package order_test

import (
	"context"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/google/uuid"
)

func TestListadoDePedidos_OrdenYPaginacion(t *testing.T) {
	f := newFixture(t)
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for n := int64(1); n <= 30; n++ {
		f.seedOrder(t, seeded{
			number: n, status: order.StatusPendingPayment, email: "ana@example.com", name: "Ana",
			live: true, at: base.Add(time.Duration(n) * time.Minute),
		})
	}
	page1, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Page: 1, PerPage: 25})
	if err != nil {
		t.Fatal(err)
	}
	if total != 30 || len(page1) != 25 {
		t.Fatalf("página 1: %d filas, total %d", len(page1), total)
	}
	if page1[0].Number != 30 || page1[24].Number != 6 {
		t.Fatalf("orden página 1: primero %d último %d", page1[0].Number, page1[24].Number)
	}
	page2, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Page: 2, PerPage: 25})
	if err != nil {
		t.Fatal(err)
	}
	if total != 30 || len(page2) != 5 {
		t.Fatalf("página 2: %d filas, total %d", len(page2), total)
	}
	if page2[0].Number != 5 || page2[4].Number != 1 {
		t.Fatalf("orden página 2: primero %d último %d", page2[0].Number, page2[4].Number)
	}
}

func TestListadoDePedidos_SinPedidos(t *testing.T) {
	f := newFixture(t)
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true})
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(rows) != 0 {
		t.Fatalf("total %d filas %d", total, len(rows))
	}
}

func TestSeparacionPorModo_ModoPorDefecto(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	for i, live := range []bool{true, true, false, false, false} {
		f.seedOrder(t, seeded{
			number: int64(i + 1), status: order.StatusPendingPayment,
			email: "modo@example.com", name: "Modo", live: live, at: at.Add(time.Duration(i) * time.Minute),
		})
	}
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("reales: total %d filas %d", total, len(rows))
	}
}

func TestSeparacionPorModo_ModoDePrueba(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	for i, live := range []bool{true, true, false, false, false} {
		f.seedOrder(t, seeded{
			number: int64(i + 1), status: order.StatusPendingPayment,
			email: "modo@example.com", name: "Modo", live: live, at: at.Add(time.Duration(i) * time.Minute),
		})
	}
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: false})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(rows) != 3 {
		t.Fatalf("prueba: total %d filas %d", total, len(rows))
	}
}

func TestFiltrosYBusqueda_FiltroPorEstado(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPaid, email: "a@example.com", name: "Ana", live: true, at: at})
	f.seedOrder(t, seeded{number: 2, status: order.StatusPendingPayment, email: "b@example.com", name: "Bea", live: true, at: at.Add(time.Minute)})
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Status: order.StatusPaid})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].Status != order.StatusPaid || rows[0].Number != 1 {
		t.Fatalf("filtro paid: %+v total %d", rows, total)
	}
}

func TestFiltrosYBusqueda_BusquedaPorNumero(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 3, 11, 0, 0, 0, time.UTC)
	for _, n := range []int64{12, 112, 120} {
		f.seedOrder(t, seeded{
			number: n, status: order.StatusPendingPayment, email: "n@example.com", name: "N",
			live: true, at: at.Add(time.Duration(n) * time.Second),
		})
	}
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Query: "12"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].Number != 12 {
		t.Fatalf("búsqueda 12: %+v total %d", rows, total)
	}
}

func TestFiltrosYBusqueda_BusquedaPorCorreo(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPendingPayment, email: "ana@example.com", name: "Ana Rojas", live: true, at: at})
	f.seedOrder(t, seeded{number: 2, status: order.StatusPendingPayment, email: "otro@example.com", name: "Otro", live: true, at: at.Add(time.Minute)})
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Query: "ANA@"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].CustomerEmail != "ana@example.com" {
		t.Fatalf("búsqueda ANA@: %+v total %d", rows, total)
	}
}

func TestFiltrosYBusqueda_PedidosPorRevisar(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPaid, email: "a@example.com", name: "Ana", live: true, at: at, review: true, reason: "amount_mismatch"})
	f.seedOrder(t, seeded{number: 2, status: order.StatusPaid, email: "b@example.com", name: "Bea", live: true, at: at.Add(time.Minute)})
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, NeedsReview: true})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || !rows[0].NeedsReview || rows[0].Number != 1 {
		t.Fatalf("revisión: %+v total %d", rows, total)
	}
}

func TestFiltrosYBusqueda_EstadoInvalido(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 3, 14, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPaid, email: "a@example.com", name: "Ana", live: true, at: at})
	f.seedOrder(t, seeded{number: 2, status: order.StatusExpired, email: "b@example.com", name: "Bea", live: true, at: at.Add(time.Minute)})
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Status: "inventado"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("el estado inválido no se ignoró: total %d filas %d", total, len(rows))
	}
}

func TestFiltrosYBusqueda_PorcentajeYGuionBajoLiterales(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPendingPayment, email: "literal@example.com", name: "100%_off", live: true, at: at})
	f.seedOrder(t, seeded{number: 2, status: order.StatusPendingPayment, email: "comodin@example.com", name: "100XYoff", live: true, at: at.Add(time.Minute)})
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Query: `%_`})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].CustomerName != "100%_off" {
		t.Fatalf("comodines literales: %+v total %d", rows, total)
	}
}

type seeded struct {
	number      int64
	status      string
	email       string
	name        string
	live        bool
	review      bool
	reason      string
	at          time.Time
	fulfillment string
	method      string
}

func (f fixture) seedOrder(t *testing.T, o seeded) {
	t.Helper()
	if o.status == "" {
		o.status = order.StatusPendingPayment
	}
	if o.fulfillment == "" {
		o.fulfillment = order.FulfillmentUnfulfilled
	}
	if o.method == "" {
		o.method = "pickup"
	}
	_, err := f.db.Exec(`
		INSERT INTO orders (
			id, org_id, livemode, number, token_hash, status, currency,
			subtotal, shipping_total, total, tax_included,
			customer_email, customer_name, customer_phone, customer_rut,
			shipping_method, origin_host,
			created_at, updated_at, expires_at, needs_review, review_reason,
			fulfillment_status
		) VALUES (
			$1,$2,$3,$4,$5,$6,'CLP',
			1000,0,1000,160,
			$7,$8,'','',
			$13,'',
			$9,$9,$10,$11,$12,
			$14
		)`,
		uuid.NewString(), f.orgID, o.live, o.number, uuid.NewString(), o.status,
		o.email, o.name, o.at.UTC(), o.at.Add(2*time.Hour).UTC(), o.review, o.reason,
		o.method, o.fulfillment,
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFiltrosYBusqueda_PorDespachar(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPaid, email: "a@example.com", name: "A", live: true, at: at, fulfillment: order.FulfillmentUnfulfilled, method: "delivery"})
	f.seedOrder(t, seeded{number: 2, status: order.StatusPaid, email: "b@example.com", name: "B", live: true, at: at.Add(time.Minute), fulfillment: order.FulfillmentFulfilled, method: "delivery"})
	f.seedOrder(t, seeded{number: 3, status: order.StatusPendingPayment, email: "c@example.com", name: "C", live: true, at: at.Add(2 * time.Minute)})
	f.seedOrder(t, seeded{number: 4, status: order.StatusCancelled, email: "d@example.com", name: "D", live: true, at: at.Add(3 * time.Minute)})
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Fulfillment: order.FulfillmentUnfulfilled})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].Number != 1 {
		t.Fatalf("por despachar: %+v total %d", rows, total)
	}
}

func TestFiltrosYBusqueda_Entregados(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 9, 11, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPaid, email: "a@example.com", name: "A", live: true, at: at, fulfillment: order.FulfillmentUnfulfilled, method: "delivery"})
	f.seedOrder(t, seeded{number: 2, status: order.StatusPaid, email: "b@example.com", name: "B", live: true, at: at.Add(time.Minute), fulfillment: order.FulfillmentFulfilled, method: "delivery"})
	f.seedOrder(t, seeded{number: 3, status: order.StatusPendingPayment, email: "c@example.com", name: "C", live: true, at: at.Add(2 * time.Minute)})
	f.seedOrder(t, seeded{number: 4, status: order.StatusCancelled, email: "d@example.com", name: "D", live: true, at: at.Add(3 * time.Minute)})
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Fulfillment: order.FulfillmentFulfilled})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].Number != 2 {
		t.Fatalf("entregados: %+v total %d", rows, total)
	}
}

func TestFiltrosYBusqueda_EntregaInvalida(t *testing.T) {
	f := newFixture(t)
	at := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	f.seedOrder(t, seeded{number: 1, status: order.StatusPaid, email: "a@example.com", name: "A", live: true, at: at})
	f.seedOrder(t, seeded{number: 2, status: order.StatusPendingPayment, email: "b@example.com", name: "B", live: true, at: at.Add(time.Minute)})
	rows, total, err := f.svc.List(context.Background(), f.orgID, order.ListFilter{Livemode: true, Fulfillment: "inventado"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("entrega inválida: %+v total %d", rows, total)
	}
}
