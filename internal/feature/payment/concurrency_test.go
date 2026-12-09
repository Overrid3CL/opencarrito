package payment_test

import (
	"context"
	"database/sql"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

func TestPeticionesSimultaneas(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	in := payment.StartInput{Gateway: "fake", ReturnURL: returnURL}
	var wg sync.WaitGroup
	var mu sync.Mutex
	type result struct {
		id      string
		created bool
		err     error
	}
	got := make([]result, 10)
	for i := range got {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			p, created, err := f.pay.Start(context.Background(), f.principal(false), token, in)
			mu.Lock()
			got[i] = result{id: p.ID, created: created, err: err}
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	createdN := 0
	var id string
	for _, r := range got {
		if r.err != nil && r.err != payment.ErrPaymentInProgress {
			t.Fatalf("err %v", r.err)
		}
		if r.err == nil && r.created {
			createdN++
			id = r.id
		}
		if r.err == nil && !r.created && id == "" {
			id = r.id
		}
		if r.err == nil && !r.created && id != "" && r.id != id && r.id != "" {
			t.Fatalf("ids distintos %s %s", id, r.id)
		}
	}
	if createdN != 1 {
		t.Fatalf("creaciones %d %#v", createdN, got)
	}
	if f.countPayments(t, o.ID) != 1 || f.gw.CreateCalls() != 1 {
		t.Fatalf("pagos %d llamadas %d", f.countPayments(t, o.ID), f.gw.CreateCalls())
	}
}

func TestVeinteReconciliacionesSimultaneas(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(p.ProviderRef, payment.ProviderState{Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP"})
	var hooks atomic.Int32
	f.pay.OnPaid(func(context.Context, *sql.Tx, order.Order, payment.Payment) error {
		hooks.Add(1)
		return nil
	})
	var wg sync.WaitGroup
	errCh := make(chan error, 20)
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errCh <- f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob)
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	if hooks.Load() != 1 {
		t.Fatalf("acciones %d", hooks.Load())
	}
	var n int
	if err := f.db.QueryRow(`SELECT count(*) FROM payment_events WHERE payment_id = $1 AND to_status = 'paid'`, p.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("eventos a paid %d", n)
	}
	orderStatus, _, _, _ := f.orderState(t, o.ID)
	if orderStatus != "paid" {
		t.Fatalf("pedido %s", orderStatus)
	}
}

func TestLaFilaNoEstaBloqueadaDuranteLaConsulta(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	p, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	release := f.gw.BlockFetch()
	errCh := make(chan error, 1)
	go func() {
		errCh <- f.pay.Reconcile(context.Background(), p.ID, payment.SourceJob)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := f.gw.WaitFetch(ctx); err != nil {
		t.Fatal(err)
	}
	tx, err := f.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.ExecContext(ctx, `SELECT id FROM payments WHERE id = $1 FOR UPDATE NOWAIT`, p.ID)
	_ = tx.Rollback()
	if err != nil {
		t.Fatalf("la fila está bloqueada durante la consulta: %v", err)
	}
	release()
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}
