package webhook_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

// TestDocs_VerificarAMano ejecuta el ejemplo de docs/webhooks.md para que no
// quede desactualizado respecto al vector de design.md.
func TestDocs_VerificarAMano(t *testing.T) {
	secret, err := base64.StdEncoding.DecodeString("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	if err != nil {
		t.Fatal(err)
	}
	id := "evt_01JEXAMPLE0000000000000000"
	ts := "1796914800"
	body := []byte(`{"id":"evt_01JEXAMPLE0000000000000000","type":"order.paid","created_at":"2026-12-10T15:00:00Z","livemode":false,"data":{"order":{"number":12}}}`)
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(id + "." + ts + "."))
	_, _ = mac.Write(body)
	got := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	want := "v1,pJ/ifOJk2EA9JxD3IRYEnS02B/9k4Ahi5U6xkXEDfjk="
	if got != want {
		t.Fatalf("ejemplo de docs/webhooks.md = %q, want %q", got, want)
	}
}
