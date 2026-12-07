package modules

import "testing"

// The opencarrito ships with an empty optional-module catalog. These tests pin
// the generic catalog behaviour so future module additions keep it consistent.

func TestCatalogIsEmptyByDefault(t *testing.T) {
	if got := len(Catalog()); got != 0 {
		t.Fatalf("expected empty catalog, got %d entries", got)
	}
	if got := len(AllOptionalCodes()); got != 0 {
		t.Fatalf("expected no optional codes, got %d", got)
	}
}

func TestUnknownModuleIsNotEnabled(t *testing.T) {
	if ModuleEnabled([]string{"anything"}, "anything") {
		t.Fatal("unknown module must not be reported as enabled")
	}
	if IsKnownModule("anything") {
		t.Fatal("unknown module must not be known")
	}
	if IsValid("anything") {
		t.Fatal("unknown module must not be valid")
	}
}

func TestFlagEnabledHonorsOverride(t *testing.T) {
	// With no catalog default, an explicit override still wins.
	settings := ModuleSettings{"billing": {"some_flag": true}}
	if !FlagEnabled(settings, "billing", "some_flag") {
		t.Fatal("expected override true")
	}
	if FlagEnabled(nil, "billing", "some_flag") {
		t.Fatal("expected default false for unknown flag")
	}
}

func TestDisableModuleHidesCode(t *testing.T) {
	DisableModule("temp_mod")
	t.Cleanup(func() { delete(disabledCodes, "temp_mod") })
	if !IsDisabled("temp_mod") {
		t.Fatal("expected module to be disabled")
	}
	if ModuleEnabled([]string{"temp_mod"}, "temp_mod") {
		t.Fatal("disabled module must not be enabled")
	}
}
