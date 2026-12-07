package testutil

import (
	"strings"
	"testing"
)

// AssertInertiaPage checks the root HTML shell used by gonertia.
func AssertInertiaPage(t *testing.T, body string) {
	t.Helper()
	lower := strings.ToLower(body)
	if !strings.Contains(lower, "<html") {
		t.Fatal("expected full HTML page")
	}
	if !strings.Contains(body, `id="app"`) {
		t.Fatal("expected inertia root div id=\"app\"")
	}
}

// AssertFullPage is an alias for AssertInertiaPage.
func AssertFullPage(t *testing.T, body string) {
	AssertInertiaPage(t, body)
}
