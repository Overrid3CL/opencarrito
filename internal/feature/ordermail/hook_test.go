package ordermail_test

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

func TestPaidHook_LaTransaccionSeRevierte(t *testing.T) {
	e := newEnv(t, "ventas@polerasnunoa.cl")
	o := e.place(t)
	tx, err := e.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.mails.PaidHook(context.Background(), tx, o, payment.Payment{}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, o.ID); n != 0 {
		t.Fatalf("quedaron %d mensajes encolados", n)
	}
}

func TestPaidHook_EncoladoRepetido(t *testing.T) {
	e := newEnv(t, "ventas@polerasnunoa.cl")
	o := e.place(t)
	for i := 0; i < 2; i++ {
		tx, err := e.db.BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.mails.PaidHook(context.Background(), tx, o, payment.Payment{}); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	keys := e.keys(t, o.ID)
	wantBuyer := "order:" + o.ID + ":paid:buyer"
	wantMerchant := "order:" + o.ID + ":paid:merchant"
	if len(keys) != 2 || keys[0] != wantBuyer || keys[1] != wantMerchant {
		t.Fatalf("claves %v", keys)
	}
}

func TestPaidHook_TiendaSinCorreoDeAvisos(t *testing.T) {
	e := newEnv(t, "")
	o := e.place(t)
	tx, err := e.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.mails.PaidHook(context.Background(), tx, o, payment.Payment{}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	keys := e.keys(t, o.ID)
	if len(keys) != 1 || keys[0] != "order:"+o.ID+":paid:buyer" {
		t.Fatalf("solo debía existir el mensaje del comprador, claves %v", keys)
	}
}

func TestPaidHook_AislamientoEntreOrganizaciones(t *testing.T) {
	a := newEnv(t, "ventas@a.cl")
	b := newEnv(t, "ventas@b.cl")
	oa := a.place(t)
	tx, err := a.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.mails.PaidHook(context.Background(), tx, oa, payment.Payment{}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var n int
	err = b.db.QueryRow(`SELECT COUNT(*) FROM outbound_messages WHERE org_id = $1 AND reference_id = $2`, b.orgID, oa.ID).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("la organización B vio %d mensajes del pedido de A", n)
	}
	if a.count(t, oa.ID) != 2 {
		t.Fatalf("A no tiene sus dos mensajes: %v", a.keys(t, oa.ID))
	}
}
