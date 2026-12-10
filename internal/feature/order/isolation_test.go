package order_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

func TestAislamiento_CatalogoDeOtraTienda(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	b.sync(t, negra())
	a.sync(t, blanca())
	rec := do(a.router(100), http.MethodPost, publicapi.Prefix+"/orders", a.testKey, orderBody)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "cart_invalid" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !hasItemCode(t, rec, "polera-negra", "not_found") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestTokenDeOtraTiendaDeOtroModoDesconocidoOMalFormado(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	created := do(a.router(100), http.MethodPost, publicapi.Prefix+"/orders", a.testKey, orderBody)
	if created.Code != http.StatusCreated {
		t.Fatalf("crear %d %s", created.Code, created.Body.String())
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	unknown, _, err := order.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	h := a.router(100)
	recs := []*httptest.ResponseRecorder{
		do(b.router(100), http.MethodGet, publicapi.Prefix+"/orders/"+body.Token, b.testKey, ""),
		do(h, http.MethodGet, publicapi.Prefix+"/orders/"+body.Token, a.liveKey, ""),
		do(h, http.MethodGet, publicapi.Prefix+"/orders/"+unknown, a.testKey, ""),
		do(h, http.MethodGet, publicapi.Prefix+"/orders/abc", a.testKey, ""),
	}
	first := errorCore(t, recs[0])
	for i, rec := range recs {
		if rec.Code != http.StatusNotFound {
			t.Fatalf("caso %d status %d body %s", i, rec.Code, rec.Body.String())
		}
		if errorCore(t, rec) != first {
			t.Fatalf("caso %d cuerpo %s distinto de %s", i, rec.Body.String(), first)
		}
	}
}

func TestAislamientoEntreOrganizaciones_PedidoDeOtraOrganizacion(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	in := input("polera-negra", 2, "delivery", 29970)
	other, _, err := b.svc.Create(context.Background(), b.principal(true), in)
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.svc.GetByID(context.Background(), a.orgID, other.ID)
	if !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("la organización A vio el pedido de B: %v", err)
	}
	got, err := b.svc.GetByID(context.Background(), b.orgID, other.ID)
	if err != nil || got.ID != other.ID {
		t.Fatalf("B no recuperó su pedido: %v", err)
	}
}

func TestAislamientoEntreOrganizaciones_PedidoDeOtraOrganizacion_Acciones(t *testing.T) {
	a := newFixture(t)
	a.withAudit()
	b := newFixture(t)
	other, _, err := b.svc.Create(context.Background(), b.principal(true), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	tx, err := b.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.svc.MarkPaid(context.Background(), tx, b.orgID, other.ID, other.CreatedAt); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	ctx, sc := a.actorCtx()
	if _, err := a.svc.Cancel(ctx, sc, other.ID, order.CancelInput{ExpectedStatus: order.StatusPaid}); !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := a.svc.Fulfill(ctx, sc, other.ID, order.FulfillInput{}); !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("fulfill: %v", err)
	}
	if _, err := a.svc.UpdateTracking(ctx, sc, other.ID, order.Tracking{Number: "1"}); !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("tracking: %v", err)
	}
	got, err := b.svc.GetByID(context.Background(), b.orgID, other.ID)
	if err != nil || got.Status != order.StatusPaid || got.FulfillmentStatus != order.FulfillmentUnfulfilled {
		t.Fatalf("pedido de B cambió: %#v err %v", got, err)
	}
}

func TestAislamientoEntreOrganizaciones_Listado(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	inA := input("polera-negra", 2, "delivery", 29970)
	inA.Customer.Email = "tienda-a@example.com"
	inB := input("polera-negra", 2, "delivery", 29970)
	inB.Customer.Email = "tienda-b@example.com"
	if _, _, err := a.svc.Create(context.Background(), a.principal(true), inA); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.svc.Create(context.Background(), b.principal(true), inB); err != nil {
		t.Fatal(err)
	}
	rows, total, err := a.svc.List(context.Background(), a.orgID, order.ListFilter{Livemode: true})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].CustomerEmail != "tienda-a@example.com" {
		t.Fatalf("listado de A: %+v total %d", rows, total)
	}
	for _, row := range rows {
		if row.CustomerEmail == "tienda-b@example.com" {
			t.Fatal("el listado de A incluye un pedido de B")
		}
	}
}

func errorCore(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v body %s", err, rec.Body.String())
	}
	return body.Error.Code + "\n" + body.Error.Message
}
