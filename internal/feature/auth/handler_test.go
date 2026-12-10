package auth

import (
	"net/http/httptest"
	"testing"
)

func TestRedirectTarget_RejectsOpenRedirect(t *testing.T) {
	req := httptest.NewRequest("GET", "/login?next=//evil.com", nil)
	if got := redirectTarget(req, "/"); got != "/" {
		t.Fatalf("got %q", got)
	}
	req = httptest.NewRequest("GET", "/login?next=/orders", nil)
	if got := redirectTarget(req, "/"); got != "/orders" {
		t.Fatalf("got %q", got)
	}
}
