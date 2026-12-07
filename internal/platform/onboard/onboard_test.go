package onboard

import (
	"testing"
)

func TestParseModulesFlag_all(t *testing.T) {
	got, err := ParseModulesFlag("all")
	if err != nil {
		t.Fatal(err)
	}
	// The opencarrito ships with no optional modules.
	if len(got) != 0 {
		t.Fatalf("expected no optional modules, got %v", got)
	}
}

func TestParseModulesFlag_empty(t *testing.T) {
	got, err := ParseModulesFlag("")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no modules, got %v", got)
	}
}

func TestParseModulesFlag_unknown(t *testing.T) {
	if _, err := ParseModulesFlag("nope"); err == nil {
		t.Fatal("expected error")
	}
}
