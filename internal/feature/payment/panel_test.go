package payment_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

func TestPedidoConUnIntentoFallidoYUnoPagado(t *testing.T) {
	f := newFix(t)
	_, token := f.placeOrder(t, false)
	first, _ := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	f.gw.SetState(first.ProviderRef, payment.ProviderState{
		Status: payment.ProviderFailed, Amount: 29970, Currency: "CLP", Reason: "rejected",
		Detail: map[string]any{"note": "detalle-que-no-sale-al-panel"},
	})
	if err := f.pay.Reconcile(context.Background(), first.ID, payment.SourceJob); err != nil {
		t.Fatal(err)
	}
	second, created := f.start(t, token, false, payment.StartInput{Gateway: "fake", ReturnURL: returnURL})
	if !created || second.Attempt != 2 {
		t.Fatalf("segundo intento %#v created %v", second, created)
	}
	f.gw.SetState(second.ProviderRef, payment.ProviderState{
		Status: payment.ProviderPaid, Amount: 29970, Currency: "CLP",
		Detail: map[string]any{"note": "detalle-que-no-sale-al-panel"},
	})
	if err := f.pay.Reconcile(context.Background(), second.ID, payment.SourceReturn); err != nil {
		t.Fatal(err)
	}

	rows, err := f.pay.ListByOrder(context.Background(), f.orgID, second.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Attempt != 2 || rows[1].Attempt != 1 {
		t.Fatalf("orden de intentos: %+v", attemptsOf(rows))
	}
	if rows[0].Status != payment.StatusPaid || rows[1].Status != payment.StatusFailed {
		t.Fatalf("estados %s y %s", rows[0].Status, rows[1].Status)
	}
	if rows[1].FailureReason != "rejected" || rows[0].ProviderRef == "" || rows[1].ProviderRef == "" {
		t.Fatalf("motivo o referencia: %+v / %+v", rows[0].Payment, rows[1].Payment)
	}
	assertChronological(t, rows[0].Events, payment.StatusPaid)
	assertChronological(t, rows[1].Events, payment.StatusFailed)
	for _, row := range rows {
		for _, ev := range row.Events {
			if ev.Detail != nil {
				t.Fatalf("ListByOrder incluye detail: %#v", ev.Detail)
			}
		}
	}

	panel, err := f.pay.ListForPanel(context.Background(), f.orgID, second.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(panel)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "detalle-que-no-sale-al-panel") || strings.Contains(string(raw), `"detail"`) {
		t.Fatalf("el panel recibió el detalle: %s", raw)
	}
	if len(panel) != 2 || panel[0].Attempt != 2 || panel[1].Attempt != 1 {
		t.Fatalf("panel %+v", panel)
	}
	if panel[0].PaidAt == "" || panel[1].FailureReason != "rejected" {
		t.Fatalf("fechas o motivo: %+v", panel)
	}
	if _, err := time.Parse(time.RFC3339, panel[0].Events[0].CreatedAt); err != nil {
		t.Fatal(err)
	}
}

func attemptsOf(rows []payment.PaymentWithEvents) []int {
	out := make([]int, len(rows))
	for i, row := range rows {
		out[i] = row.Attempt
	}
	return out
}

func assertChronological(t *testing.T, events []payment.Event, lastTo string) {
	t.Helper()
	if len(events) < 2 {
		t.Fatalf("bitácora corta: %#v", events)
	}
	if events[0].Kind != "created" {
		t.Fatalf("el primer evento no es la creación: %#v", events[0])
	}
	for i := 1; i < len(events); i++ {
		if events[i].CreatedAt.Before(events[i-1].CreatedAt) {
			t.Fatalf("eventos fuera de orden: %#v", events)
		}
	}
	if events[len(events)-1].ToStatus != lastTo {
		t.Fatalf("último evento %#v, want %s", events[len(events)-1], lastTo)
	}
}
