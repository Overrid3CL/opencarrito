package rut

import "testing"

func TestValid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"RUT válidos: 12345678-5", "12345678-5", true},
		{"RUT válidos: 11111111-1", "11111111-1", true},
		{"RUT válidos: 76086428-5", "76086428-5", true},
		{"RUT válidos: 10000013-K", "10000013-K", true},
		{"RUT válidos: 10000004-0", "10000004-0", true},
		{"RUT válidos: 1-9", "1-9", true},

		{"Dígito verificador incorrecto: 12345678-9", "12345678-9", false},
		{"Dígito verificador incorrecto: 11111111-2", "11111111-2", false},
		{"Dígito verificador incorrecto: 10000013-0", "10000013-0", false},

		{"Entradas rechazadas: vacío", "", false},
		{"Entradas rechazadas: abc", "abc", false},
		{"Entradas rechazadas: K en cuerpo", "1234K678-5", false},
		{"Entradas rechazadas: cuerpo largo", "123456789-2", false},
		{"Entradas rechazadas: 0-0", "0-0", false},
		{"Entradas rechazadas: solo K", "K", false},
		{"Entradas rechazadas: dígito no ASCII", "٣-0", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Valid(tt.input); got != tt.want {
				t.Errorf("Valid(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"Formatos de entrada equivalentes: con puntos", "12.345.678-5", "12345678-5", false},
		{"Formatos de entrada equivalentes: sin guion", "123456785", "12345678-5", false},
		{"Formatos de entrada equivalentes: espacios alrededor", " 12345678-5 ", "12345678-5", false},
		{"Formatos de entrada equivalentes: espacios internos", "12 345 678-5", "12345678-5", false},
		{"standard format", "12345678-5", "12345678-5", false},

		{"Dígito verificador en minúscula", "10.000.013-k", "10000013-K", false},

		{"Ceros a la izquierda", "012345678-5", "12345678-5", false},

		{"valid 1-9", "1-9", "1-9", false},

		{"Entradas rechazadas: vacío", "", "", true},
		{"Entradas rechazadas: abc", "abc", "", true},
		{"Entradas rechazadas: K en cuerpo", "1234K678-5", "", true},
		{"Entradas rechazadas: cuerpo largo", "123456789-2", "", true},
		{"Entradas rechazadas: 0-0", "0-0", "", true},
		{"Entradas rechazadas: solo K", "K", "", true},
		{"Entradas rechazadas: dígito no ASCII", "٣-0", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Normalize(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Normalize(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Normalize(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	tests := []struct{ in, want string }{
		{"77777777-7", "77.777.777-7"},
		{"12345678-5", "12.345.678-5"},
		{"1234567-4", "1.234.567-4"},
		{"10000013-K", "10.000.013-K"},
		{"1-9", "1-9"},
		{"", ""},
		{"sin guion", "sin guion"},
		{"12a45-5", "12a45-5"},
	}
	for _, tt := range tests {
		if got := Format(tt.in); got != tt.want {
			t.Errorf("Format(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestFormat_RoundTripConNormalize(t *testing.T) {
	n, err := Normalize("77.777.777-7")
	if err != nil {
		t.Fatalf("el RUT del ejemplo debe ser válido: %v", err)
	}
	if got := Format(n); got != "77.777.777-7" {
		t.Fatalf("Format(%q) = %q", n, got)
	}
}
