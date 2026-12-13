package shipping_test

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
)

func TestAreaWhole(t *testing.T) {
	if !(shipping.Area{Region: "RM"}).Whole() || (shipping.Area{Region: "RM", ComunaCode: "13101"}).Whole() {
		t.Fatal("Whole mal calculado")
	}
}

func TestLimites(t *testing.T) {
	if shipping.MaxZones != 100 || shipping.MaxRatesPerZone != 20 || shipping.MaxNameLen != 60 {
		t.Fatal("límites distintos del diseño")
	}
	if shipping.MaxWeightGrams != 100_000_000_000 || shipping.MaxPrice != 999_999_999_999 {
		t.Fatal("máximos distintos del diseño")
	}
	if (&shipping.ValidationError{}).Error() == "" {
		t.Fatal("el error debe tener texto")
	}
}
