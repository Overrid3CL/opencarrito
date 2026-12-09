package flow

import "testing"

func TestSign(t *testing.T) {
	// Vector calculado con:
	// printf '%s' 'amount5000apiKeyXXXX-XXXX-XXXXcurrencyCLP' | openssl dgst -sha256 -hmac 'secret-ejemplo'
	// La documentación de Flow muestra la cadena, no un HMAC ya calculado
	// (el ejemplo "33373581FC32576FAF33C46FC6454B1FFEBD7E1H" no es hexadecimal).
	params := map[string]string{
		"currency": "CLP",
		"apiKey":   "XXXX-XXXX-XXXX",
		"amount":   "5000",
	}
	const want = "44b584db83ca5f97dd0bef1c8dc5b4f24834e5efed470c1c2d46a466407a27eb"
	if got := sign(params, "secret-ejemplo"); got != want {
		t.Fatalf("sign = %s", got)
	}
	params["s"] = "no-entra"
	if got := sign(params, "secret-ejemplo"); got != want {
		t.Fatalf("la firma incluyó s: %s", got)
	}
}
