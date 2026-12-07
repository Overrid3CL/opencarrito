package publiclink

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMint_UniqueAndHashed(t *testing.T) {
	raw1, hash1, err := Mint()
	if err != nil {
		t.Fatal(err)
	}
	raw2, hash2, _ := Mint()
	if raw1 == raw2 || hash1 == hash2 {
		t.Fatal("tokens must be unique")
	}
	if !LooksLikeToken(raw1) {
		t.Fatalf("minted token does not look like a token: %q", raw1)
	}
	if hash1 != Hash(raw1) || len(hash1) != 64 {
		t.Fatalf("hash must be the 64-char sha256 hex of the raw token: %q", hash1)
	}
	if strings.Contains(hash1, raw1) || hash1 == raw1 {
		t.Fatal("hash must not contain the raw token")
	}
}

func TestLooksLikeToken(t *testing.T) {
	good, _, _ := Mint()
	cases := map[string]bool{
		good:                           true,
		"":                             false,
		"short":                        false,
		good + "x":                     false,
		good[:42] + "+":                false,
		good[:42] + "/":                false,
		good[:42] + " ":                false,
		strings.Repeat("a", 43):        true,
		strings.Repeat("a", 43) + "\n": false,
	}
	for in, want := range cases {
		if got := LooksLikeToken(in); got != want {
			t.Errorf("LooksLikeToken(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestHashEqual(t *testing.T) {
	if !HashEqual("abc", "abc") || HashEqual("abc", "abd") || HashEqual("abc", "abcd") {
		t.Fatal("HashEqual wrong")
	}
}

func TestURL(t *testing.T) {
	if got := URL("https://app.example.com/", "tok"); got != "https://app.example.com/p/tok" {
		t.Fatalf("got %q", got)
	}
	if got := URL(" http://localhost:8080 ", "tok"); got != "http://localhost:8080/p/tok" {
		t.Fatalf("got %q", got)
	}
}

func TestActive(t *testing.T) {
	now := time.Now()
	rev := now.Add(-time.Minute)
	cases := []struct {
		name    string
		revoked *time.Time
		expires time.Time
		want    bool
	}{
		{"live", nil, now.Add(time.Hour), true},
		{"expired", nil, now.Add(-time.Second), false},
		{"expires exactly now", nil, now, false},
		{"revoked", &rev, now.Add(time.Hour), false},
	}
	for _, tc := range cases {
		if got := Active(tc.revoked, tc.expires, now); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestSetResponseHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	SetResponseHeaders(rec)
	h := rec.Header()
	if h.Get("Referrer-Policy") != "no-referrer" || h.Get("Cache-Control") != "no-store" ||
		!strings.Contains(h.Get("X-Robots-Tag"), "noindex") {
		t.Fatalf("headers: %v", h)
	}
}

func TestRedactPath(t *testing.T) {
	if got := RedactPath("/p/secret-token"); got != "/p/:token" {
		t.Fatalf("got %q", got)
	}
	if got := RedactPath("/p/secret/extra"); strings.Contains(got, "secret") {
		t.Fatalf("leaks: %q", got)
	}
	if got := RedactPath("/clients/1"); got != "/clients/1" {
		t.Fatalf("got %q", got)
	}
	if got := RedactPath("/pricing"); got != "/pricing" {
		t.Fatalf("got %q", got)
	}
}
