package order_test

import (
	"encoding/hex"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
)

func TestToken_FormaYUnicidad(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		token, hash, err := order.NewToken()
		if err != nil {
			t.Fatal(err)
		}
		if len(token) != 43 {
			t.Fatalf("largo %d", len(token))
		}
		if len(hash) != 64 {
			t.Fatalf("hash %d", len(hash))
		}
		if _, err := hex.DecodeString(hash); err != nil {
			t.Fatal(err)
		}
		got, ok := order.HashToken(token)
		if !ok || got != hash {
			t.Fatalf("HashToken ok=%v got %s want %s", ok, got, hash)
		}
		if seen[token] {
			t.Fatal("token repetido")
		}
		seen[token] = true
	}
}

func TestHashToken_RechazaFormasInvalidas(t *testing.T) {
	valid, _, err := order.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	cases := []string{
		"",
		"abc",
		valid[:42],
		valid + "A",
		valid[:10] + "+" + valid[11:],
		valid[:10] + "/" + valid[11:],
		valid[:10] + "=" + valid[11:],
	}
	for _, token := range cases {
		if _, ok := order.HashToken(token); ok {
			t.Fatalf("aceptó %q", token)
		}
	}
}
