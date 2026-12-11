package order_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// ExpireDue recorre los pedidos de toda la base, también los que otros paquetes
// crean a la vez con `go test ./...`. Por eso estos escenarios ocurren tres horas
// atrás: su pedido ya venció para el reloj real y a ExpireDue nunca se le pasa
// una fecha futura, que vencería pedidos vigentes de otros tests. Por lo mismo
// se afirma sobre el pedido propio y no sobre cuántos venció ExpireDue.
func pastClock(f fixture) time.Time {
	now := time.Now().UTC().Add(-3 * time.Hour)
	f.svc.SetClock(func() time.Time { return now })
	return now
}

func TestPedidoVencidoConPagoEnCurso(t *testing.T) {
	f := newFixture(t)
	now := pastClock(f)
	o, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`
		INSERT INTO payments (
			id, org_id, order_id, livemode, attempt, gateway, status, amount, currency,
			redirect_url, return_url, failure_reason, created_at, updated_at, expires_at
		) VALUES ($1,$2,$3,false,1,'fake','pending',29970,'CLP','','http://localhost/gracias','',$4,$4,$5)`,
		uuid.NewString(), f.orgID, o.ID, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ExpireDue(context.Background(), now.Add(3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != order.StatusPendingPayment {
		t.Fatalf("status %s", got.Status)
	}
}

func TestPedidoVencidoSinPagoEnCurso(t *testing.T) {
	f := newFixture(t)
	now := pastClock(f)
	o, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	payID := uuid.NewString()
	if _, err := f.db.Exec(`
		INSERT INTO payments (
			id, org_id, order_id, livemode, attempt, gateway, status, amount, currency,
			redirect_url, return_url, failure_reason, created_at, updated_at, expires_at
		) VALUES ($1,$2,$3,false,1,'fake','pending',29970,'CLP','','http://localhost/gracias','',$4,$4,$5)`,
		payID, f.orgID, o.ID, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	later := now.Add(3 * time.Hour)
	if _, err := f.svc.ExpireDue(context.Background(), later); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`UPDATE payments SET status = 'expired', updated_at = $2 WHERE id = $1`, payID, later); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.ExpireDue(context.Background(), later); err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.GetByID(context.Background(), f.orgID, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != order.StatusExpired {
		t.Fatalf("status %s", got.Status)
	}
}

func TestPedidoConUnPagoRechazado(t *testing.T) {
	f := newFixture(t)
	o, token, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := f.db.Exec(`
		INSERT INTO payments (
			id, org_id, order_id, livemode, attempt, gateway, status, amount, currency,
			redirect_url, return_url, failure_reason, created_at, updated_at, expires_at
		) VALUES ($1,$2,$3,false,1,'fake','failed',29970,'CLP','','http://localhost/gracias','rejected',$4,$4,$5)`,
		uuid.NewString(), f.orgID, o.ID, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	reg := payment.NewRegistry()
	svc := payment.NewService(payment.NewPostgresRepository(f.db), f.svc, f.stores, reg, config.Config{})
	h := order.NewPublicHandler(f.svc)
	h.SetPaymentStatusSource(svc)
	api := publicapi.New(f.stores, config.Config{PublicAPIRateLimitPerMin: 1000})
	api.Routes.GetOrder = h.Get
	r := chi.NewRouter()
	publicapi.Mount(r, api, nil)
	rec := do(r, http.MethodGet, publicapi.Prefix+"/orders/"+token, f.testKey, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "pending_payment" || body["last_payment_status"] != "failed" {
		t.Fatalf("cuerpo %#v", body)
	}
}
