package assistant

import (
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

func cfgWith(a config.AssistantConfig) config.Config { return config.Config{Assistant: a} }

func TestNewLLM_DriverSelection(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.AssistantConfig
		want string // "" = apagado
	}{
		{"off", config.AssistantConfig{Driver: "off"}, ""},
		{"empty", config.AssistantConfig{}, ""},
		{"unknown", config.AssistantConfig{Driver: "nope"}, ""},
		{"anthropic without key", config.AssistantConfig{Driver: "anthropic"}, ""},
		{"anthropic", config.AssistantConfig{Driver: "anthropic", APIKey: "k", Timeout: time.Second}, "anthropic"},
		{"fake", config.AssistantConfig{Driver: "fake"}, "fake"},
		{"log", config.AssistantConfig{Driver: "log"}, "log"},
	}
	for _, c := range cases {
		got := newLLM(cfgWith(c.cfg))
		var kind string
		switch got.(type) {
		case nil:
		case *AnthropicLLM:
			kind = "anthropic"
		case *FakeLLM:
			kind = "fake"
		case *LogLLM:
			kind = "log"
		}
		if kind != c.want {
			t.Errorf("%s: driver %q, want %q", c.name, kind, c.want)
		}
	}
}

func TestMigrations_Version215(t *testing.T) {
	ms := Migrations()
	if len(ms) != 1 || ms[0].Version != "215" || ms[0].Name != "assistant_usages" || ms[0].SQL == "" {
		t.Fatalf("migrations: %+v", ms)
	}
}

func TestPermUse_RegisteredAndHeldByAdminNotMember(t *testing.T) {
	found := false
	for _, d := range permission.All() {
		if d.Key == PermUse {
			found = true
		}
	}
	if !found {
		t.Fatal("assistant.use must be registered")
	}
	if !permission.LegacySetForRole(orgctx.RoleAdmin).Has(PermUse) || !permission.LegacySetForRole(orgctx.RoleOwner).Has(PermUse) {
		t.Error("owner and admin must hold assistant.use")
	}
	if permission.LegacySetForRole(orgctx.RoleMember).Has(PermUse) || permission.LegacySetForRole(orgctx.RoleAPIKey).Has(PermUse) {
		t.Error("member and api_key must not hold assistant.use")
	}
}
