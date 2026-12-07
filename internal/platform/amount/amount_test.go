package amount

import (
	"encoding/json"
	"math/rand"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		v       int64
		want    Minor
		wantErr bool
	}{
		{"valid zero", 0, 0, false},
		{"valid amount", 12990, 12990, false},
		{"valid max", int64(Max), Max, false},
		{"negative", -1, 0, true},
		{"over max", int64(Max) + 1, 0, true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := New(tt.v)
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("New() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMinor_Mul(t *testing.T) {
	tests := []struct {
		name     string
		m        Minor
		quantity int
		want     Minor
		wantErr  bool
	}{
		{"multiplication by quantity", 12990, 3, 38970, false},
		{"result out of range", 999999999999, 2, 0, true},
		{"quantity zero", 1000, 0, 0, true},
		{"quantity negative", 1000, -1, 0, true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.m.Mul(tt.quantity)
			if (err != nil) != tt.wantErr {
				t.Errorf("Minor.Mul() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Minor.Mul() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		name    string
		values  []Minor
		want    Minor
		wantErr bool
	}{
		{"sum of amounts", []Minor{1000, 2500, 0}, 3500, false},
		{"sum to max", []Minor{Max - 1, 1}, Max, false},
		{"overflow", []Minor{Max, 1}, 0, true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Sum(tt.values...)
			if (err != nil) != tt.wantErr {
				t.Errorf("Sum() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Sum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		want    Minor
		wantErr bool
	}{
		{"valid text", "12990", 12990, false},
		{"zero", "0", 0, false},
		{"decimal", "12.990", 0, true},
		{"decimal with zeros", "12990.00", 0, true},
		{"negative", "-5", 0, true},
		{"scientific notation", "1e3", 0, true},
		{"space prefix", " 12990", 0, true},
		{"dollar sign", "$100", 0, true},
		{"empty", "", 0, true},
		{"too long", "1234567890123", 0, true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.s)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Parse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVATIncluded(t *testing.T) {
	tests := []struct {
		name    string
		total   Minor
		wantNet Minor
		wantVat Minor
	}{
		{"reference 1190", 1190, 1000, 190},
		{"reference 1000", 1000, 840, 160},
		{"reference 19990", 19990, 16798, 3192},
		{"reference 1", 1, 1, 0},
		{"reference 0", 0, 0, 0},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotNet, gotVat := VATIncluded(tt.total)
			if gotNet != tt.wantNet {
				t.Errorf("VATIncluded() net = %v, want %v", gotNet, tt.wantNet)
			}
			if gotVat != tt.wantVat {
				t.Errorf("VATIncluded() vat = %v, want %v", gotVat, tt.wantVat)
			}
		})
	}
}

func TestVATIncluded_Property(t *testing.T) {
	rng := rand.New(rand.NewSource(42)) //nolint:gosec // deterministic seed for property test
	
	totals := []Minor{0, 1, 118, 119, 120, Max}
	for i := 0; i < 100000; i++ {
		totals = append(totals, Minor(rng.Int63n(int64(Max)+1)))
	}
	
	for _, total := range totals {
		net, vat := VATIncluded(total)
		
		if net+vat != total {
			t.Errorf("VATIncluded(%v): net(%v) + vat(%v) = %v, want %v", 
				total, net, vat, net+vat, total)
		}
		
		if net < 0 {
			t.Errorf("VATIncluded(%v): net = %v, want >= 0", total, net)
		}
		
		if vat < 0 {
			t.Errorf("VATIncluded(%v): vat = %v, want >= 0", total, vat)
		}
	}
}

func TestMinor_Format(t *testing.T) {
	tests := []struct {
		name string
		m    Minor
		want string
	}{
		{"zero", 0, "$0"},
		{"hundreds", 990, "$990"},
		{"thousands", 12990, "$12.990"},
		{"millions", 1234567, "$1.234.567"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.Format(); got != tt.want {
				t.Errorf("Minor.Format() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMinor_JSON(t *testing.T) {
	t.Run("marshal", func(t *testing.T) {
		m := Minor(12990)
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
		want := "12990"
		if string(data) != want {
			t.Errorf("json.Marshal() = %s, want %s", data, want)
		}
	})
	
	t.Run("unmarshal valid", func(t *testing.T) {
		var m Minor
		err := json.Unmarshal([]byte("12990"), &m)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}
		if m != 12990 {
			t.Errorf("json.Unmarshal() = %v, want 12990", m)
		}
	})
	
	t.Run("unmarshal rejects decimal", func(t *testing.T) {
		var m Minor
		err := json.Unmarshal([]byte("12990.5"), &m)
		if err == nil {
			t.Error("json.Unmarshal(12990.5) should reject decimal")
		}
	})
	
	t.Run("unmarshal rejects negative", func(t *testing.T) {
		var m Minor
		err := json.Unmarshal([]byte("-1"), &m)
		if err == nil {
			t.Error("json.Unmarshal(-1) should reject negative")
		}
	})
	
	t.Run("unmarshal rejects string", func(t *testing.T) {
		var m Minor
		err := json.Unmarshal([]byte(`"12990"`), &m)
		if err == nil {
			t.Error(`json.Unmarshal("12990") should reject string`)
		}
	})
	
	t.Run("unmarshal rejects over max", func(t *testing.T) {
		var m Minor
		err := json.Unmarshal([]byte("1000000000000"), &m)
		if err == nil {
			t.Error("json.Unmarshal(1000000000000) should reject over max")
		}
	})
}
