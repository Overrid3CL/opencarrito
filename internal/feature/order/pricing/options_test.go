package pricing_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

func variantProducts() map[string]catalog.Product {
	p := products()
	p["poleron-gris"] = catalog.Product{
		ID: "poleron-gris", Name: "Polerón gris", Price: 24990, MaxQuantity: maxPtr(5),
		Options: []catalog.Option{
			{Name: "Talla", Values: []catalog.OptionValue{
				{Name: "XS", PriceDelta: -1000}, {Name: "M"}, {Name: "XL", PriceDelta: 2000},
			}},
			{Name: "Estampado", Values: []catalog.OptionValue{
				{Name: "Sin estampado"}, {Name: "Con estampado", PriceDelta: 3000},
			}},
		},
	}
	return p
}

func compute(t *testing.T, lines ...pricing.Line) (pricing.Result, []pricing.ItemProblem) {
	t.Helper()
	res, problems, err := pricing.Compute(pricing.Input{
		Lines: lines, Products: variantProducts(),
		Shipping: pricing.Shipping{Method: "delivery", FlatCost: 3990},
	})
	if err != nil {
		t.Fatal(err)
	}
	return res, problems
}

func gris(qty int, talla, estampado string) pricing.Line {
	opts := map[string]string{}
	if talla != "" {
		opts["Talla"] = talla
	}
	if estampado != "" {
		opts["Estampado"] = estampado
	}
	return pricing.Line{ProductID: "poleron-gris", Quantity: qty, Options: opts}
}

// Escenario «Cotización con opciones» (variantes, Precio con modificadores).
func TestPrecioConModificadores_CotizacionConOpciones(t *testing.T) {
	res, problems := compute(t, gris(2, "XL", "Con estampado"))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	ln := res.Lines[0]
	if ln.UnitPrice != 29990 || ln.Total != 59980 {
		t.Fatalf("línea %+v", ln)
	}
	want := []pricing.ChosenOption{
		{Name: "Talla", Value: "XL", PriceDelta: 2000},
		{Name: "Estampado", Value: "Con estampado", PriceDelta: 3000},
	}
	if !reflect.DeepEqual(ln.Options, want) {
		t.Fatalf("opciones %+v", ln.Options)
	}
	got := res.Totals
	if got.Subtotal != 59980 || got.ShippingTotal != 3990 || got.Total != 63970 || got.TaxIncluded != 10214 {
		t.Fatalf("totales %+v", got)
	}
}

func TestPrecioConModificadores_ModificadorNegativo(t *testing.T) {
	res, problems := compute(t, gris(1, "XS", "Sin estampado"))
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	if res.Lines[0].UnitPrice != 23990 {
		t.Fatalf("unit_price %d", res.Lines[0].UnitPrice)
	}
}

// El orden de las opciones del resultado es el del producto, no el de la petición.
func TestPrecioConModificadores_OrdenDelProducto(t *testing.T) {
	res, _ := compute(t, pricing.Line{ProductID: "poleron-gris", Quantity: 1,
		Options: map[string]string{"Estampado": "Sin estampado", "Talla": "M"}})
	if got := res.Lines[0].Options; got[0].Name != "Talla" || got[1].Name != "Estampado" {
		t.Fatalf("orden %+v", got)
	}
}

func TestPrecioConModificadores_ProductoSinOpcionesTrae0(t *testing.T) {
	res, _ := compute(t, pricing.Line{ProductID: "polera-negra", Quantity: 1})
	if len(res.Lines[0].Options) != 0 {
		t.Fatalf("opciones %+v", res.Lines[0].Options)
	}
}

func TestMismoProductoConOpcionesDistintas_DosLineas(t *testing.T) {
	res, problems := compute(t, gris(1, "M", "Sin estampado"), gris(1, "XL", "Sin estampado"))
	if len(problems) != 0 || len(res.Lines) != 2 {
		t.Fatalf("lines %+v problems %+v", res.Lines, problems)
	}
	if res.Lines[0].UnitPrice != 24990 || res.Lines[1].UnitPrice != 26990 {
		t.Fatalf("precios %d %d", res.Lines[0].UnitPrice, res.Lines[1].UnitPrice)
	}
	if res.Totals.Subtotal != 51980 {
		t.Fatalf("subtotal %d", res.Totals.Subtotal)
	}
}

func TestMismaCombinacionDosVeces_UnSoloDuplicated(t *testing.T) {
	_, problems := compute(t,
		gris(1, "M", "Sin estampado"),
		pricing.Line{ProductID: "polera-negra", Quantity: 1},
		gris(2, "M", "Sin estampado"),
		gris(1, "M", "Sin estampado"),
	)
	want := []pricing.ItemProblem{{ID: "poleron-gris", Code: "duplicated", Index: 0}}
	if !reflect.DeepEqual(problems, want) {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestFaltaElegirUnaOpcion(t *testing.T) {
	_, problems := compute(t, gris(1, "M", ""))
	want := []pricing.ItemProblem{{ID: "poleron-gris", Code: "options_invalid", Index: 0}}
	if !reflect.DeepEqual(problems, want) {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestValorQueNoExiste(t *testing.T) {
	_, problems := compute(t, pricing.Line{ProductID: "polera-negra", Quantity: 1}, gris(1, "XXL", "Sin estampado"))
	want := []pricing.ItemProblem{{ID: "poleron-gris", Code: "options_invalid", Index: 1}}
	if !reflect.DeepEqual(problems, want) {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestOpcionDeMas_YNombreDeOpcionQueNoExiste(t *testing.T) {
	cases := map[string]map[string]string{
		"opción de más":           {"Talla": "M", "Estampado": "Sin estampado", "Color": "Rojo"},
		"opción que no existe":    {"Talla": "M", "Color": "Rojo"},
		"mayúsculas distintas":    {"talla": "M", "Estampado": "Sin estampado"},
		"valor con otra tilde":    {"Talla": "m", "Estampado": "Sin estampado"},
		"sin ninguna":             nil,
		"vacía":                   {},
		"valor vacío":             {"Talla": "", "Estampado": "Sin estampado"},
		"valor con espacio extra": {"Talla": "M ", "Estampado": "Sin estampado"},
	}
	for name, opts := range cases {
		t.Run(name, func(t *testing.T) {
			_, problems := compute(t, pricing.Line{ProductID: "poleron-gris", Quantity: 1, Options: opts})
			if len(problems) != 1 || problems[0].Code != "options_invalid" {
				t.Fatalf("problemas %+v", problems)
			}
		})
	}
}

func TestOpcionesEnUnProductoQueNoLasTiene(t *testing.T) {
	_, problems := compute(t, pricing.Line{ProductID: "polera-negra", Quantity: 1, Options: map[string]string{"Talla": "M"}})
	want := []pricing.ItemProblem{{ID: "polera-negra", Code: "options_invalid", Index: 0}}
	if !reflect.DeepEqual(problems, want) {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestMaximoSumadoEntreLineas(t *testing.T) {
	_, problems := compute(t, gris(3, "M", "Sin estampado"), gris(3, "XL", "Sin estampado"))
	want := []pricing.ItemProblem{{ID: "poleron-gris", Code: "max_quantity_exceeded", MaxQuantity: 5, Index: 0}}
	if !reflect.DeepEqual(problems, want) {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestMaximoSumado_ExactoEsValido(t *testing.T) {
	_, problems := compute(t, gris(3, "M", "Sin estampado"), gris(2, "XL", "Sin estampado"))
	if len(problems) != 0 {
		t.Fatalf("problemas %+v", problems)
	}
}

// El máximo solo se evalúa si el producto no tuvo otros problemas.
func TestMaximoNoSeEvaluaConOpcionesInvalidas(t *testing.T) {
	_, problems := compute(t, gris(4, "M", ""), gris(4, "XL", "Sin estampado"))
	if len(problems) != 1 || problems[0].Code != "options_invalid" || problems[0].Index != 0 {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestProblemasOrdenadosPorIndice(t *testing.T) {
	_, problems := compute(t,
		pricing.Line{ProductID: "polera-negra", Quantity: 6}, // 0: max excedido
		gris(1, "XXL", "Sin estampado"),                      // 1: options_invalid
		pricing.Line{ProductID: "no-existe", Quantity: 1},    // 2: not_found
		gris(1, "M", "Sin estampado"),                        // 3
		gris(1, "M", "Sin estampado"),                        // 4: duplicated, índice 3
	)
	got := make([]string, len(problems))
	for i, p := range problems {
		got[i] = p.Code
	}
	want := []string{"max_quantity_exceeded", "options_invalid", "not_found", "duplicated"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("códigos %v (%+v)", got, problems)
	}
	for i, idx := range []int{0, 1, 2, 3} {
		if problems[i].Index != idx {
			t.Fatalf("problema %d tiene índice %d, quiere %d", i, problems[i].Index, idx)
		}
	}
}

func TestPrecioUnitarioFueraDeRango(t *testing.T) {
	// El catálogo valida esto al sincronizar; el cálculo igual no desborda.
	_, _, err := pricing.Compute(pricing.Input{
		Lines: []pricing.Line{{ProductID: "x", Quantity: 1, Options: map[string]string{"O": "v"}}},
		Products: map[string]catalog.Product{"x": {ID: "x", Name: "X", Price: amount.Max,
			Options: []catalog.Option{{Name: "O", Values: []catalog.OptionValue{{Name: "v", PriceDelta: 1}}}}}},
		Shipping: pricing.Shipping{Method: "pickup"},
	})
	if !errors.Is(err, amount.ErrOutOfRange) {
		t.Fatalf("err %v", err)
	}
}
