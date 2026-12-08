package redact_test

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/redact"
)

func TestPath(t *testing.T) {
	token := "abcdefghijklmnopqrstuvwxyz0123456789ABCDE"
	cases := []struct {
		in, want string
	}{
		{"/api/public/v1/orders/" + token, "/api/public/v1/orders/[token]"},
		{"/api/public/v1/orders/" + token + "/payments", "/api/public/v1/orders/[token]/payments"},
		{"/api/public/v1/orders/" + token + "/payments/pay-1/return", "/api/public/v1/orders/[token]/payments/pay-1/return"},
		{"/p/" + token, "/p/:token"},
		{"/clients/1", "/clients/1"},
		{"/api/public/v1/config", "/api/public/v1/config"},
		{"/api/public/v1/orders", "/api/public/v1/orders"},
		{"/pricing", "/pricing"},
	}
	for _, tc := range cases {
		if got := redact.Path(tc.in); got != tc.want {
			t.Fatalf("Path(%q) = %q, want %q", tc.in, got, tc.want)
		}
		if token != "" && gotContains(redact.Path(tc.in), token) {
			t.Fatalf("el resultado conserva el token: %q", redact.Path(tc.in))
		}
	}
}

func gotContains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && (s == sub || len(s) > 0 && contains(s, sub))
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
