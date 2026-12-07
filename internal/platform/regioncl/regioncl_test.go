package regioncl

import "testing"

func TestAll_Count(t *testing.T) {
	regions := All()
	if len(regions) != 16 {
		t.Errorf("All() returned %d regions, want 16", len(regions))
	}
}

func TestAll_Order(t *testing.T) {
	expectedCodes := []string{
		"AP", "TA", "AN", "AT", "CO", "VS", "RM", "LI",
		"ML", "NB", "BI", "AR", "LR", "LL", "AI", "MA",
	}
	
	regions := All()
	for i, expected := range expectedCodes {
		if regions[i].Code != expected {
			t.Errorf("All()[%d].Code = %q, want %q", i, regions[i].Code, expected)
		}
	}
}

func TestName(t *testing.T) {
	tests := []struct {
		code     string
		wantName string
		wantOk   bool
	}{
		{"RM", "Metropolitana de Santiago", true},
		{"NB", "Ñuble", true},
		{"MA", "Magallanes y de la Antártica Chilena", true},
		{"XX", "", false},
		{"", "", false},
	}
	
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			gotName, gotOk := Name(tt.code)
			if gotOk != tt.wantOk {
				t.Errorf("Name(%q) ok = %v, want %v", tt.code, gotOk, tt.wantOk)
			}
			if gotOk && gotName != tt.wantName {
				t.Errorf("Name(%q) = %q, want %q", tt.code, gotName, tt.wantName)
			}
		})
	}
}

func TestValid(t *testing.T) {
	tests := []struct {
		code string
		want bool
	}{
		{"VS", true},
		{"RM", true},
		{"AP", true},
		{"MA", true},
		{"vs", false},
		{"CL-VS", false},
		{"XX", false},
		{"", false},
	}
	
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			if got := Valid(tt.code); got != tt.want {
				t.Errorf("Valid(%q) = %v, want %v", tt.code, got, tt.want)
			}
		})
	}
}

func TestAll_Immutability(t *testing.T) {
	first := All()
	
	first[0].Code = "MODIFIED"
	first[0].Name = "Modified Name"
	
	second := All()
	
	if second[0].Code == "MODIFIED" {
		t.Error("Modifying result of All() affected subsequent calls")
	}
	if second[0].Name == "Modified Name" {
		t.Error("Modifying result of All() affected subsequent calls")
	}
	
	if second[0].Code != "AP" {
		t.Errorf("Second call to All()[0].Code = %q, want AP", second[0].Code)
	}
}
