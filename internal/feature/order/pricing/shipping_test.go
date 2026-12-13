package pricing_test

import (
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

func g(n int64) *int64 { return &n }

func zoneSantiago() *pricing.Zone {
	return &pricing.Zone{Name: "Santiago", Tiers: []pricing.Tier{
		{MaxWeightGrams: g(5000), Price: 4990},
		{MaxWeightGrams: g(1000), Price: 2990},
	}}
}

func weightProducts() map[string]catalog.Product {
	return map[string]catalog.Product{
		"a": {ID: "a", Name: "A", Price: 1000, WeightGrams: 400},
		"b": {ID: "b", Name: "B", Price: 2000, WeightGrams: 250},
		"s": {ID: "s", Name: "Sin peso", Price: 500},
	}
}

func computeZone(t *testing.T, z *pricing.Zone, method string, lines ...pricing.Line) (pricing.Result, error) {
	t.Helper()
	res, problems, err := pricing.Compute(pricing.Input{
		Lines: lines, Products: weightProducts(),
		Shipping: pricing.Shipping{Method: method, Mode: pricing.ModeZones, FlatCost: 9999, Zone: z},
	})
	if len(problems) > 0 {
		t.Fatalf("problemas %+v", problems)
	}
	return res, err
}

func TestZonas_LimitesDeTramo(t *testing.T) {
	cases := []struct {
		name  string
		qty   int
		cost  amount.Minor
		grams int64
	}{
		{"justo en el primer límite", 1, 2990, 400},
		{"dos unidades bajo el límite", 2, 2990, 800},
		{"un gramo sobre el límite pasa al siguiente", 3, 4990, 1200},
		{"justo en el segundo límite", 12, 4990, 4800},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := computeZone(t, zoneSantiago(), "delivery", pricing.Line{ProductID: "a", Quantity: c.qty})
			if err != nil {
				t.Fatal(err)
			}
			if res.Totals.ShippingTotal != c.cost || res.WeightGrams != c.grams || res.ZoneName != "Santiago" {
				t.Fatalf("envío %d peso %d zona %q", res.Totals.ShippingTotal, res.WeightGrams, res.ZoneName)
			}
		})
	}
}

func TestZonas_LimiteExacto(t *testing.T) {
	z := &pricing.Zone{Name: "Z", Tiers: []pricing.Tier{{MaxWeightGrams: g(1000), Price: 100}, {MaxWeightGrams: g(2000), Price: 200}}}
	// 4 x 250 = 1000 g: cabe en el primero. 5 x 250 = 1250 g: pasa al segundo.
	r1, err := computeZone(t, z, "delivery", pricing.Line{ProductID: "b", Quantity: 4})
	if err != nil || r1.Totals.ShippingTotal != 100 {
		t.Fatalf("1000 g: %v %d", err, r1.Totals.ShippingTotal)
	}
	r2, err := computeZone(t, z, "delivery", pricing.Line{ProductID: "b", Quantity: 5})
	if err != nil || r2.Totals.ShippingTotal != 200 {
		t.Fatalf("1250 g: %v %d", err, r2.Totals.ShippingTotal)
	}
}

func TestZonas_CarritoDeVariasLineasSumaPesos(t *testing.T) {
	res, err := computeZone(t, zoneSantiago(), "delivery",
		pricing.Line{ProductID: "a", Quantity: 2}, pricing.Line{ProductID: "b", Quantity: 1}, pricing.Line{ProductID: "s", Quantity: 3})
	if err != nil {
		t.Fatal(err)
	}
	if res.WeightGrams != 1050 || res.Totals.ShippingTotal != 4990 {
		t.Fatalf("peso %d envío %d", res.WeightGrams, res.Totals.ShippingTotal)
	}
	if res.Totals.Total != res.Totals.Subtotal+4990 {
		t.Fatalf("total %d", res.Totals.Total)
	}
}

func TestZonas_TramoSinLimite(t *testing.T) {
	z := &pricing.Zone{Name: "Regiones", Tiers: []pricing.Tier{{MaxWeightGrams: g(1000), Price: 4990}, {Price: 9990}}}
	res, err := computeZone(t, z, "delivery", pricing.Line{ProductID: "a", Quantity: 100})
	if err != nil || res.Totals.ShippingTotal != 9990 {
		t.Fatalf("%v %d", err, res.Totals.ShippingTotal)
	}
}

func TestZonas_TramoGratis(t *testing.T) {
	z := &pricing.Zone{Name: "Gratis", Tiers: []pricing.Tier{{MaxWeightGrams: g(1000), Price: 0}}}
	res, err := computeZone(t, z, "delivery", pricing.Line{ProductID: "a", Quantity: 1})
	if err != nil || res.Totals.ShippingTotal != 0 || res.ZoneName != "Gratis" {
		t.Fatalf("%v %+v", err, res)
	}
}

func TestZonas_DemasiadoPesado(t *testing.T) {
	_, err := computeZone(t, zoneSantiago(), "delivery", pricing.Line{ProductID: "a", Quantity: 13})
	var se *pricing.ShippingError
	if !errors.As(err, &se) || se.Reason != pricing.ReasonTooHeavy {
		t.Fatalf("error %v", err)
	}
}

func TestZonas_SinZona(t *testing.T) {
	_, err := computeZone(t, nil, "delivery", pricing.Line{ProductID: "a", Quantity: 1})
	var se *pricing.ShippingError
	if !errors.As(err, &se) || se.Reason != pricing.ReasonNoZone {
		t.Fatalf("error %v", err)
	}
}

func TestZonas_ZonaSinTramosEsTooHeavy(t *testing.T) {
	_, err := computeZone(t, &pricing.Zone{Name: "Vacía"}, "delivery", pricing.Line{ProductID: "a", Quantity: 1})
	var se *pricing.ShippingError
	if !errors.As(err, &se) || se.Reason != pricing.ReasonTooHeavy {
		t.Fatalf("error %v", err)
	}
}

func TestZonas_RetiroNoEvaluaZonaNiCobra(t *testing.T) {
	res, err := computeZone(t, nil, "pickup", pricing.Line{ProductID: "a", Quantity: 100})
	if err != nil || res.Totals.ShippingTotal != 0 || res.ZoneName != "" {
		t.Fatalf("%v %+v", err, res)
	}
}

func TestZonas_CostoFijoIgnoraZonaPeroCalculaPeso(t *testing.T) {
	res, problems, err := pricing.Compute(pricing.Input{
		Lines: []pricing.Line{{ProductID: "a", Quantity: 2}}, Products: weightProducts(),
		Shipping: pricing.Shipping{Method: "delivery", Mode: pricing.ModeFlat, FlatCost: 3990, Zone: zoneSantiago()},
	})
	if err != nil || len(problems) > 0 {
		t.Fatal(err, problems)
	}
	if res.Totals.ShippingTotal != 3990 || res.ZoneName != "" || res.WeightGrams != 800 {
		t.Fatalf("%+v", res)
	}
}

func TestZonas_ModoVacioEsCostoFijo(t *testing.T) {
	res, _, err := pricing.Compute(pricing.Input{
		Lines: []pricing.Line{{ProductID: "a", Quantity: 1}}, Products: weightProducts(),
		Shipping: pricing.Shipping{Method: "delivery", FlatCost: 3990},
	})
	if err != nil || res.Totals.ShippingTotal != 3990 {
		t.Fatalf("%v %+v", err, res)
	}
}

// El carrito inválido se reporta antes que el destino (ADR-0013).
func TestZonas_CarritoAntesQueDestino(t *testing.T) {
	_, problems, err := pricing.Compute(pricing.Input{
		Lines: []pricing.Line{{ProductID: "nope", Quantity: 1}}, Products: weightProducts(),
		Shipping: pricing.Shipping{Method: "delivery", Mode: pricing.ModeZones},
	})
	if err != nil || len(problems) != 1 {
		t.Fatalf("%v %+v", err, problems)
	}
}
