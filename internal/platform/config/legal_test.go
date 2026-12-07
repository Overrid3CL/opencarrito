package config

import "testing"

func TestLoadLegalConfig(t *testing.T) {
	t.Setenv("LEGAL_ENTITY_NAME", "  Ejemplo SpA ")
	t.Setenv("LEGAL_ENTITY_ADDRESS", "Av. Siempre Viva 123, Santiago")
	t.Setenv("LEGAL_CONTACT_EMAIL", "legal@ejemplo.cl")
	t.Setenv("MAIL_FROM", "Opencarrito <hola@ejemplo.cl>")

	got := loadLegalConfig()
	want := LegalConfig{
		LegalName: "Ejemplo SpA",
		Address:   "Av. Siempre Viva 123, Santiago", Email: "legal@ejemplo.cl",
	}
	if got != want {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestLoadLegalConfig_EmailCaeAMailFrom(t *testing.T) {
	t.Setenv("LEGAL_ENTITY_NAME", "")
	t.Setenv("LEGAL_CONTACT_EMAIL", "")
	t.Setenv("MAIL_FROM", "Opencarrito <notificaciones@ejemplo.cl>")
	if got := loadLegalConfig().Email; got != "notificaciones@ejemplo.cl" {
		t.Fatalf("email: %q", got)
	}
}

func TestBareEmail(t *testing.T) {
	cases := map[string]string{
		"Opencarrito <a@b.cl>": "a@b.cl",
		"a@b.cl":               "a@b.cl",
		"  a@b.cl ":            "a@b.cl",
		"":                     "",
		"Roto <a@b.cl":         "Roto <a@b.cl",
	}
	for in, want := range cases {
		if got := bareEmail(in); got != want {
			t.Errorf("bareEmail(%q) = %q, want %q", in, got, want)
		}
	}
}
