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
	req = httptest.NewRequest("GET", "/login?next=/clients", nil)
	if got := redirectTarget(req, "/"); got != "/clients" {
		t.Fatalf("got %q", got)
	}
}
