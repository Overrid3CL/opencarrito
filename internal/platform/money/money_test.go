package money

import "testing"

func TestDecimalPlaces(t *testing.T) {
	if got := DecimalPlaces("CLP"); got != 0 {
		t.Fatalf("CLP: got %d", got)
	}
	if got := DecimalPlaces("USD"); got != 2 {
		t.Fatalf("USD: got %d", got)
	}
}

func TestRoundCLP(t *testing.T) {
	if got := Round(238.4, "CLP"); got != 238 {
		t.Fatalf("round down: got %v", got)
	}
	if got := Round(238.6, "CLP"); got != 239 {
		t.Fatalf("round up: got %v", got)
	}
	subtotal := 200.0
	tax := Round(subtotal*19/100, "CLP")
	if tax != 38 {
		t.Fatalf("IVA: got %v want 38", tax)
	}
	total := Round(subtotal+tax, "CLP")
	if total != 238 {
		t.Fatalf("total: got %v want 238", total)
	}
}

func TestRoundUSD(t *testing.T) {
	if got := Round(10.555, "USD"); got != 10.56 {
		t.Fatalf("USD: got %v", got)
	}
}

func TestIsWhole(t *testing.T) {
	if !IsWhole(100, "CLP") {
		t.Fatal("100 should be whole CLP")
	}
	if IsWhole(100.5, "CLP") {
		t.Fatal("100.5 should not be whole CLP")
	}
	if !IsWhole(10.55, "USD") {
		t.Fatal("10.55 should be whole USD at 2dp")
	}
}
