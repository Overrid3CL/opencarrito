package webhook_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
)

// Vector de design.md, comprobado con standardwebhooks 1.4.2.
var (
	vectorSecret = func() []byte {
		b := make([]byte, 32)
		for i := 0; i < 32; i++ {
			b[i] = byte(i)
		}
		return b
	}()
	vectorID        = "evt_01JEXAMPLE0000000000000000"
	vectorTimestamp = time.Unix(1796914800, 0).UTC()
	vectorBody      = []byte(`{"id":"evt_01JEXAMPLE0000000000000000","type":"order.paid","created_at":"2026-12-10T15:00:00Z","livemode":false,"data":{"order":{"number":12}}}`)
	vectorSig       = "v1,pJ/ifOJk2EA9JxD3IRYEnS02B/9k4Ahi5U6xkXEDfjk="
)

func TestSign_VectorConocido(t *testing.T) {
	got := webhook.Sign(vectorSecret, vectorID, vectorTimestamp, vectorBody)
	if got != vectorSig {
		t.Fatalf("firma = %q, want %q", got, vectorSig)
	}
	wantDisplay := "whsec_" + base64.StdEncoding.EncodeToString(vectorSecret)
	if webhook.FormatSecret(vectorSecret) != wantDisplay {
		t.Fatalf("formato = %q, want %q", webhook.FormatSecret(vectorSecret), wantDisplay)
	}
	if !webhook.Verify(vectorSecret, vectorID, vectorTimestamp, vectorBody, vectorSig) {
		t.Fatal("Verify rechazó el vector conocido")
	}
}

func TestSign_CuerpoAlterado(t *testing.T) {
	altered := append([]byte{}, vectorBody...)
	altered[len(altered)-2] = 'X'
	got := webhook.Sign(vectorSecret, vectorID, vectorTimestamp, altered)
	if got == vectorSig {
		t.Fatal("la firma no debió coincidir con el cuerpo alterado")
	}
	if webhook.Verify(vectorSecret, vectorID, vectorTimestamp, altered, vectorSig) {
		t.Fatal("Verify aceptó un cuerpo alterado")
	}
}
