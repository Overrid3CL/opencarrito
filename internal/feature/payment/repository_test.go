package payment_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestIndiceUnico_SegundoPagoAbierto(t *testing.T) {
	f := newFix(t)
	o, _ := f.placeOrder(t, false)
	now := time.Now().UTC()
	insert := `
		INSERT INTO payments (
			id, org_id, order_id, livemode, attempt, gateway, status, amount, currency,
			redirect_url, return_url, failure_reason, created_at, updated_at, expires_at
		) VALUES ($1,$2,$3,false,$4,'fake',$5,29970,'CLP','','http://localhost/gracias','',$6,$6,$7)`
	if _, err := f.db.Exec(insert, uuid.NewString(), f.orgID, o.ID, 1, "pending", now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	_, err := f.db.Exec(insert, uuid.NewString(), f.orgID, o.ID, 2, "created", now, now.Add(time.Hour))
	if err == nil || !strings.Contains(err.Error(), "23505") {
		t.Fatalf("el segundo pago abierto no chocó con el índice: %v", err)
	}
}
