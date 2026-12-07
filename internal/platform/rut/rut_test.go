package rut

import "testing"

func TestValid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"12345678-5", "12345678-5", true},
		{"11111111-1", "11111111-1", true},
		{"76086428-5", "76086428-5", true},
		{"10000013-K", "10000013-K", true},
		{"10000004-0", "10000004-0", true},
		{"1-9", "1-9", true},
		
		{"incorrect dv 12345678-9", "12345678-9", false},
		{"incorrect dv 11111111-2", "11111111-2", false},
		{"incorrect dv 10000013-0", "10000013-0", false},
		
		{"empty", "", false},
		{"abc", "abc", false},
		{"K in body", "1234K678-5", false},
		{"too many digits", "123456789-2", false},
		{"zero body", "0-0", false},
		{"only K", "K", false},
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
		{"standard format", "12345678-5", "12345678-5", false},
		{"with dots", "12.345.678-5", "12345678-5", false},
		{"no dash", "123456785", "12345678-5", false},
		{"spaces around", " 12345678-5 ", "12345678-5", false},
		{"spaces inside", "12 345 678-5", "12345678-5", false},
		
		{"lowercase k", "10.000.013-k", "10000013-K", false},
		
		{"leading zeros", "012345678-5", "12345678-5", false},
		
		{"valid 1-9", "1-9", "1-9", false},
		
		{"empty", "", "", true},
		{"abc", "abc", "", true},
		{"K in body", "1234K678-5", "", true},
		{"too many digits", "123456789-2", "", true},
		{"zero body", "0-0", "", true},
		{"only K", "K", "", true},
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
