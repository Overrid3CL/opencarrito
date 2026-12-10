package payment_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

func TestPagoCreado(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	before := time.Now().Add(-time.Second)
	p, created := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if !created || p.Status != payment.StatusPending || p.Amount != 29970 || p.Attempt != 1 {
		t.Fatalf("pago %#v created %v", p, created)
	}
	if p.ExpiresAt.Sub(p.CreatedAt) != payment.TTL || p.CreatedAt.Before(before) {
		t.Fatalf("vencimiento %s creado %s", p.ExpiresAt, p.CreatedAt)
	}
	if f.gw.CreateCalls() != 1 || p.RedirectURL == "" || p.ProviderRef == "" {
		t.Fatalf("pasarela calls=%d redirect=%q", f.gw.CreateCalls(), p.RedirectURL)
	}
	if f.countPayments(t, o.ID) != 1 {
		t.Fatal("más de un pago")
	}
}

func TestPasarelaNoHabilitada(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	_, _, err := f.pay.Start(context.Background(), f.principal(false), token, payment.StartInput{Gateway: "noexiste", ReturnURL: returnURL})
	if !errors.Is(err, payment.ErrGatewayUnavailable) {
		t.Fatalf("err %v", err)
	}
}

func TestClaveRealEnDesarrollo(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, true)
	_, _, err := f.pay.Start(context.Background(), f.principal(true), token, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if !errors.Is(err, payment.ErrGatewayUnavailable) {
		t.Fatalf("err %v", err)
	}
	if f.gw.CreateCalls() != 0 {
		t.Fatal("creó un cobro con la clave real")
	}
}

func TestURLDeRetornoDeOtroSitio(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	_, _, err := f.pay.Start(context.Background(), f.principal(false), token, payment.StartInput{Gateway: "fake", ReturnURL: "https://sitio-ajeno.cl/gracias"})
	if !errors.Is(err, payment.ErrReturnURLNotAllowed) {
		t.Fatalf("err %v", err)
	}
	if f.countPayments(t, o.ID) != 0 {
		t.Fatal("se creó un pago")
	}
}

func TestURLDeRetornoInvalida(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	for _, raw := range []string{"javascript:alert(1)", "/gracias"} {
		_, _, err := f.pay.Start(context.Background(), f.principal(false), token, payment.StartInput{Gateway: "fake", ReturnURL: raw})
		var invalid *payment.ValidationError
		if !errors.As(err, &invalid) || invalid.Fields["return_url"] == "" {
			t.Fatalf("%s err %v", raw, err)
		}
	}
}

func TestPedidoYaPagadoOVencido(t *testing.T) {
	f := newFix(t)
	paid, paidToken := f.placeOrder(t, false)
	tx, err := f.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := f.orders.MarkPaid(context.Background(), tx, f.orgID, paid.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	_, _, err = f.pay.Start(context.Background(), f.principal(false), paidToken, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if !errors.Is(err, payment.ErrOrderNotPayable) {
		t.Fatalf("pagado %v", err)
	}

	expired, expiredToken := f.placeOrder(t, false)
	f.pay.SetClock(func() time.Time { return time.Now().Add(3 * time.Hour) })
	_, _, err = f.pay.Start(context.Background(), f.principal(false), expiredToken, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if !errors.Is(err, payment.ErrOrderNotPayable) {
		t.Fatalf("vencido %v", err)
	}
	if f.countPayments(t, expired.ID) != 0 {
		t.Fatal("se creó un pago de un pedido vencido")
	}
}

func TestRepeticionConLaMismaPasarela(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	in := payment.StartInput{Gateway: "fake", ReturnURL: returnURL}
	first, created := f.start(t, token, false, in)
	if !created {
		t.Fatal("el primero no se creó")
	}
	second, created := f.start(t, token, false, in)
	if created || second.ID != first.ID || second.RedirectURL != first.RedirectURL {
		t.Fatalf("segundo %#v created %v", second, created)
	}
	if f.countPayments(t, o.ID) != 1 || f.gw.CreateCalls() != 1 {
		t.Fatalf("pagos %d llamadas %d", f.countPayments(t, o.ID), f.gw.CreateCalls())
	}
}

func TestOtraPasarelaConUnPagoAbierto(t *testing.T) {
	f := newFix(t)
	otra := echoGateway{id: "otra", state: payment.ProviderState{Status: payment.ProviderPending, Amount: 29970, Currency: "CLP"}}
	if err := f.reg.Register(payment.Registration{Gateway: otra, Config: otra}); err != nil {
		t.Fatal(err)
	}
	_, token := f.placeOrder(t, false)
	f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	_, _, err := f.pay.Start(context.Background(), f.principal(false), token, payment.StartInput{Gateway: "otra", ReturnURL: returnURL})
	if !errors.Is(err, payment.ErrPaymentInProgress) {
		t.Fatalf("err %v", err)
	}
}

func TestNuevoIntentoDespuesDeUnRechazo(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	first, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(first.ProviderRef, payment.ProviderState{Status: payment.ProviderFailed, Amount: 29970, Currency: "CLP", Reason: "rejected"})
	if err := f.pay.Reconcile(context.Background(), first.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	second, created := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if !created || second.ID == first.ID || second.Attempt != 2 {
		t.Fatalf("segundo %#v created %v", second, created)
	}
	if f.countPayments(t, o.ID) != 2 {
		t.Fatal("no hay dos intentos")
	}
}

func TestLaPasarelaNoResponde(t *testing.T) {
	f := newFix(t)
	o, token := f.placeOrder(t, false)
	f.gw.FailNextCreate(errors.New("timeout"))
	_, _, err := f.pay.Start(context.Background(), f.principal(false), token, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if !errors.Is(err, payment.ErrGatewayError) {
		t.Fatalf("err %v", err)
	}
	var status, reason, orderStatus string
	if err := f.db.QueryRow(`SELECT status, failure_reason FROM payments WHERE order_id = $1`, o.ID).Scan(&status, &reason); err != nil {
		t.Fatal(err)
	}
	if status != payment.StatusFailed || reason != payment.ReasonGatewayError {
		t.Fatalf("pago %s %s", status, reason)
	}
	if err := f.db.QueryRow(`SELECT status FROM orders WHERE id = $1`, o.ID).Scan(&orderStatus); err != nil {
		t.Fatal(err)
	}
	if orderStatus != "pending_payment" {
		t.Fatalf("pedido %s", orderStatus)
	}
}

func TestErrorDeCreacionSinCredencialesEnElLog(t *testing.T) {
	f := newFix(t)
	publicID := "test-api-key-no-debe-aparecer"
	privateID := "test-secret-key-tampoco"
	_, token := f.placeOrder(t, false)
	f.gw.FailNextCreate(errors.New("flow: create: http 401: code=401"))

	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	_, _, err := f.pay.Start(context.Background(), f.principal(false), token, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if !errors.Is(err, payment.ErrGatewayError) {
		t.Fatalf("err %v", err)
	}
	log := buf.String()
	if !strings.Contains(log, "payment create") || !strings.Contains(log, "gateway=fake") {
		t.Fatalf("falta el registro: %s", log)
	}
	if strings.Contains(log, publicID) || strings.Contains(log, privateID) {
		t.Fatalf("el log contiene una credencial: %s", log)
	}
}
