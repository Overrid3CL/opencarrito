package client

import "testing"

func TestSearchTerm_TrimsSpace(t *testing.T) {
	cases := map[string]string{
		"76.086.428-5":  "76.086.428-5",
		"  76086428-5 ": "76086428-5",
		"Juan Pérez":    "Juan Pérez",
		"a.b@x.cl":      "a.b@x.cl",
		"+56 9 1234":    "+56 9 1234",
		"1.5 Ltda":      "1.5 Ltda",
	}
	for in, want := range cases {
		if got := searchTerm(in); got != want {
			t.Errorf("searchTerm(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSearchSubtitle(t *testing.T) {
	cases := []struct {
		name string
		c    Client
		want string
	}{
		{"vacío", Client{}, ""},
		{"solo rut", Client{TaxID: "76086428-5"}, "76086428-5"},
		{"rut y correo", Client{TaxID: "76086428-5", PrimaryContactEmail: "a@b.cl", PrimaryContactPhone: "1"}, "76086428-5 · a@b.cl"},
		{"teléfono", Client{PrimaryContactPhone: "+56912345678", PrimaryContactName: "Ana"}, "+56912345678"},
		{"contacto", Client{PrimaryContactName: "Ana"}, "Ana"},
	}
	for _, tc := range cases {
		if got := searchSubtitle(tc.c); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}
