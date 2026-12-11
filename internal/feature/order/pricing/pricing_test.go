package pricing_test

import (
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

func maxPtr(n int) *int { return &n }

func products() map[string]catalog.Product {
	return map[string]catalog.Product{
		"polera-negra":  {ID: "polera-negra", Name: "Polera negra", Price: 12990, MaxQuantity: maxPtr(5)},
		"polera-blanca": {ID: "polera-blanca", Name: "Polera blanca", Price: 11990},
	}
}

func TestValidacionDelCarrito_ProductoInexistenteYCantidadExcedida(t *testing.T) {
	_, problems, err := pricing.Compute(pricing.Input{
		Lines: []pricing.Line{
			{ProductID: "polera-roja", Quantity: 1},
			{ProductID: "polera-negra", Quantity: 6},
		},
		Products: products(),
		Shipping: pricing.Shipping{Method: "delivery", FlatCost: 3990},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 2 {
		t.Fatalf("problemas %+v", problems)
	}
	if problems[0].ID != "polera-roja" || problems[0].Code != "not_found" || problems[0].MaxQuantity != 0 || problems[0].Index != 0 {
		t.Fatalf("primero %+v", problems[0])
	}
	if problems[1].ID != "polera-negra" || problems[1].Code != "max_quantity_exceeded" || problems[1].MaxQuantity != 5 || problems[1].Index != 1 {
		t.Fatalf("segundo %+v", problems[1])
	}
}

func TestValidacionDelCarrito_ProductoRepetido(t *testing.T) {
	result, problems, err := pricing.Compute(pricing.Input{
		Lines: []pricing.Line{
			{ProductID: "polera-negra", Quantity: 1},
			{ProductID: "polera-negra", Quantity: 1},
		},
		Products: products(),
		Shipping: pricing.Shipping{Method: "delivery", FlatCost: 3990},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Lines != nil || result.Totals.Total != 0 {
		t.Fatal("con problemas no hay resultado")
	}
	if len(problems) != 1 || problems[0].ID != "polera-negra" || problems[0].Code != "duplicated" || problems[0].Index != 0 {
		t.Fatalf("problemas %+v", problems)
	}
}

// Con variantes un producto inexistente se informa como not_found aunque venga
// repetido (antes salía duplicated): el catálogo se consulta primero.
func TestValidacionDelCarrito_InexistenteRepetidoEsNotFound(t *testing.T) {
	_, problems, err := pricing.Compute(pricing.Input{
		Lines: []pricing.Line{
			{ProductID: "polera-roja", Quantity: 1},
			{ProductID: "polera-negra", Quantity: 9},
			{ProductID: "polera-roja", Quantity: 2},
		},
		Products: products(),
		Shipping: pricing.Shipping{Method: "delivery", FlatCost: 3990},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 2 {
		t.Fatalf("problemas %+v", problems)
	}
	if problems[0].Code != "not_found" || problems[0].ID != "polera-roja" || problems[0].Index != 0 {
		t.Fatalf("primero %+v", problems[0])
	}
	if problems[1].Code != "max_quantity_exceeded" || problems[1].ID != "polera-negra" || problems[1].Index != 1 {
		t.Fatalf("segundo %+v", problems[1])
	}
}

func TestValidacionDelCarrito_ProductoArchivado(t *testing.T) {
	// FindActive ya excluye archivados: el mapa no trae el id.
	_, problems, err := pricing.Compute(pricing.Input{
		Lines:    []pricing.Line{{ProductID: "polera-negra", Quantity: 1}},
		Products: map[string]catalog.Product{},
		Shipping: pricing.Shipping{Method: "delivery", FlatCost: 3990},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || problems[0].Code != "not_found" || problems[0].ID != "polera-negra" || problems[0].Index != 0 {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestPedidoValido_Totales(t *testing.T) {
	result, problems, err := pricing.Compute(pricing.Input{
		Lines:    []pricing.Line{{ProductID: "polera-negra", Quantity: 2}},
		Products: products(),
		Shipping: pricing.Shipping{Method: "delivery", FlatCost: 3990},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 || len(result.Lines) != 1 {
		t.Fatalf("lines %+v problems %+v", result.Lines, problems)
	}
	line := result.Lines[0]
	if line.Name != "Polera negra" || line.UnitPrice != 12990 || line.Quantity != 2 || line.Total != 25980 {
		t.Fatalf("línea %+v", line)
	}
	got := result.Totals
	if got.Subtotal != 25980 || got.DiscountTotal != 0 || got.ShippingTotal != 3990 || got.Total != 29970 || got.TaxIncluded != 4785 {
		t.Fatalf("totales %+v", got)
	}
}

func TestRetiroHabilitado_Totales(t *testing.T) {
	result, problems, err := pricing.Compute(pricing.Input{
		Lines:    []pricing.Line{{ProductID: "polera-blanca", Quantity: 1}},
		Products: products(),
		Shipping: pricing.Shipping{Method: "pickup", FlatCost: 3990},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	got := result.Totals
	if got.DiscountTotal != 0 || got.ShippingTotal != 0 || got.Total != 11990 || got.Subtotal != 11990 {
		t.Fatalf("totales %+v", got)
	}
}

func TestTotal_Desbordamiento(t *testing.T) {
	_, _, err := pricing.Compute(pricing.Input{
		Lines: []pricing.Line{{ProductID: "gigante", Quantity: 999}},
		Products: map[string]catalog.Product{
			"gigante": {ID: "gigante", Name: "Gigante", Price: amount.Max},
		},
		Shipping: pricing.Shipping{Method: "pickup"},
	})
	if !errors.Is(err, amount.ErrOutOfRange) {
		t.Fatalf("err %v", err)
	}
}
