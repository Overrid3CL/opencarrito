package industry

import (
	"slices"
	"testing"
)

func TestGet(t *testing.T) {
	cases := []struct {
		name     string
		code     string
		wantCode string
		wantText string
	}{
		{"general", CodeGeneral, CodeGeneral, "General"},
		{"salud", CodeSalud, CodeSalud, "Salud"},
		{"educacion", CodeEducacion, CodeEducacion, "Educación"},
		// An org whose vertical was retired keeps working: it degrades to the
		// default instead of yielding a zero value.
		{"unknown degrades to default", "taller_barcos", CodeGeneral, "General"},
		{"empty degrades to default", "", CodeGeneral, "General"},
		// The pre-rename default code is not valid anymore either.
		{"legacy code degrades to default", "default", CodeGeneral, "General"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := Get(tc.code)
			if p.Code != tc.wantCode {
				t.Fatalf("Code = %q, want %q", p.Code, tc.wantCode)
			}
			if p.Label != tc.wantText {
				t.Fatalf("Label = %q, want %q", p.Label, tc.wantText)
			}
			if p.Description == "" {
				t.Fatalf("profile %q has no description", p.Code)
			}
		})
	}
}

func TestValid(t *testing.T) {
	for _, code := range Codes() {
		if !Valid(code) {
			t.Errorf("Valid(%q) = false for a registered code", code)
		}
	}
	for _, code := range []string{"", " ", "default", "GENERAL", "salud ", "otro"} {
		if Valid(code) {
			t.Errorf("Valid(%q) = true, want false", code)
		}
	}
}

func TestCodesStableAndDefaultFirst(t *testing.T) {
	got := Codes()
	want := []string{CodeGeneral, CodeSalud, CodeEducacion}
	if !slices.Equal(got, want) {
		t.Fatalf("Codes() = %v, want %v", got, want)
	}
	if got[0] != Default {
		t.Fatalf("first code = %q, want the default %q", got[0], Default)
	}
}

// The caller may sort or truncate what Codes returns; the registry order must
// not change under it.
func TestCodesReturnsACopy(t *testing.T) {
	first := Codes()
	first[0] = "mutado"
	slices.Reverse(first)
	if again := Codes(); again[0] != CodeGeneral {
		t.Fatalf("Codes() leaked its backing array: %v", again)
	}
}

func TestAllMatchesCodes(t *testing.T) {
	all := All()
	codes := Codes()
	if len(all) != len(codes) {
		t.Fatalf("len(All()) = %d, want %d", len(all), len(codes))
	}
	for i, p := range all {
		if p.Code != codes[i] {
			t.Fatalf("All()[%d].Code = %q, want %q", i, p.Code, codes[i])
		}
		if p.Label == "" || p.Description == "" {
			t.Fatalf("profile %q needs a label and a description", p.Code)
		}
	}
}
