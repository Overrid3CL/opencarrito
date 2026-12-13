package comunacl

import "testing"

func TestFold(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Ñuñoa", "nunoa"},
		{"  Viña   del Mar ", "vina del mar"},
		{"PEÑALOLÉN", "penalolen"},
		{"Pütúr", "putur"},
		{"Chillán Viejo", "chillan viejo"},
		{"O’Higgins", "o'higgins"},
		{"O'Higgins", "o'higgins"},
		{"a\t\nb", "a b"},
		{"", ""},
		{"   ", ""},
	}
	for _, tt := range tests {
		if got := Fold(tt.in); got != tt.want {
			t.Errorf("Fold(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
