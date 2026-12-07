package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnsureForm_JSONInertiaBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"demo@opencarrito.local","password":"demo12345"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Inertia", "true")

	if err := EnsureForm(req); err != nil {
		t.Fatalf("EnsureForm: %v", err)
	}
	if got := req.FormValue("email"); got != "demo@opencarrito.local" {
		t.Fatalf("email: got %q", got)
	}
	if got := req.FormValue("password"); got != "demo12345" {
		t.Fatalf("password: got %q", got)
	}
}

func TestEnsureForm_JSONArrayFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/work", strings.NewReader(
		`{"title":"OT test","resource_ids":[],"resource_ids2":["a","b"]}`,
	))
	req.Header.Set("Content-Type", "application/json")

	if err := EnsureForm(req); err != nil {
		t.Fatalf("EnsureForm: %v", err)
	}
	if got := req.Form["resource_ids"]; len(got) != 0 {
		t.Fatalf("empty resource_ids: got %v", got)
	}
	if got := req.Form["resource_ids2"]; len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("resource_ids2: got %v", got)
	}
}

func TestFormMiddleware_URLForm(t *testing.T) {
	var email string
	h := FormMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		email = r.FormValue("email")
	}))
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("email=a@test.com&password=secret1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if email != "a@test.com" {
		t.Fatalf("email: got %q", email)
	}
}
