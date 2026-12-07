package apikey

import (
	"regexp"
	"strings"
	"testing"
)

func TestGenerateKey_FormatAndHash(t *testing.T) {
	plain, prefix, hash, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(plain, "ak_") {
		t.Fatalf("key must start with ak_: %q", plain)
	}
	if !regexp.MustCompile(`^ak_[A-Za-z0-9_-]{43}$`).MatchString(plain) {
		t.Fatalf("unexpected key format: %q", plain)
	}
	if !LooksLikeKey(plain) {
		t.Fatal("generated key must pass LooksLikeKey")
	}
	if prefix != plain[:11] || len(prefix) != 11 {
		t.Fatalf("prefix must be the first 11 chars, got %q", prefix)
	}
	if hash != HashKey(plain) || len(hash) != 64 {
		t.Fatalf("hash must be hex sha-256 of the key, got %q", hash)
	}
	if strings.Contains(hash, plain) || strings.Contains(plain, hash) {
		t.Fatal("hash must not embed the key")
	}
}

func TestGenerateKey_Unique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		plain, _, hash, err := GenerateKey()
		if err != nil {
			t.Fatal(err)
		}
		if seen[plain] || seen[hash] {
			t.Fatal("duplicate key generated")
		}
		seen[plain], seen[hash] = true, true
	}
}

func TestHashKey_Deterministic(t *testing.T) {
	if HashKey("ak_x") != HashKey("ak_x") {
		t.Fatal("hash must be deterministic")
	}
	if HashKey("ak_x") == HashKey("ak_y") {
		t.Fatal("different keys must hash differently")
	}
}

func TestLooksLikeKey(t *testing.T) {
	plain, _, _, _ := GenerateKey()
	cases := map[string]bool{
		plain:                      true,
		"":                         false,
		"ak_short":                 false,
		"sk_" + plain[3:]:          false,
		plain + "x":                false,
		"eyJhbGciOiJIUzI1NiJ9.e.s": false,
	}
	for in, want := range cases {
		if got := LooksLikeKey(in); got != want {
			t.Errorf("LooksLikeKey(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestHashesEqual(t *testing.T) {
	if !hashesEqual("abc", "abc") || hashesEqual("abc", "abd") || hashesEqual("abc", "ab") {
		t.Fatal("hashesEqual misbehaves")
	}
}
