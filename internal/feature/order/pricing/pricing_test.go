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
	_, problems := pricing.CheckCart([]pricing.Line{
		{ProductID: "polera-roja", Quantity: 1},
		{ProductID: "polera-negra", Quantity: 6},
	}, products())
	if len(problems) != 2 {
		t.Fatalf("problemas %+v", problems)
	}
	if problems[0].ID != "polera-roja" || problems[0].Code != "not_found" || problems[0].MaxQuantity != 0 {
		t.Fatalf("primero %+v", problems[0])
	}
	if problems[1].ID != "polera-negra" || problems[1].Code != "max_quantity_exceeded" || problems[1].MaxQuantity != 5 {
		t.Fatalf("segundo %+v", problems[1])
	}
}

func TestValidacionDelCarrito_ProductoRepetido(t *testing.T) {
	lines, problems := pricing.CheckCart([]pricing.Line{
		{ProductID: "polera-negra", Quantity: 1},
		{ProductID: "polera-negra", Quantity: 1},
	}, products())
	if lines != nil {
		t.Fatal("con problemas no hay líneas")
	}
	if len(problems) != 1 || problems[0].ID != "polera-negra" || problems[0].Code != "duplicated" {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestValidacionDelCarrito_RepetidoNoEvaluaNadaMas(t *testing.T) {
	// El id no existe, pero está repetido: un solo duplicated, en la primera aparición.
	_, problems := pricing.CheckCart([]pricing.Line{
		{ProductID: "polera-roja", Quantity: 1},
		{ProductID: "polera-negra", Quantity: 9},
		{ProductID: "polera-roja", Quantity: 2},
	}, products())
	if len(problems) != 2 {
		t.Fatalf("problemas %+v", problems)
	}
	if problems[0].Code != "duplicated" || problems[0].ID != "polera-roja" {
		t.Fatalf("primero %+v", problems[0])
	}
	if problems[1].Code != "max_quantity_exceeded" || problems[1].ID != "polera-negra" {
		t.Fatalf("segundo %+v", problems[1])
	}
}

func TestValidacionDelCarrito_ProductoArchivado(t *testing.T) {
	// FindActive ya excluye archivados: el mapa no trae el id.
	_, problems := pricing.CheckCart([]pricing.Line{{ProductID: "polera-negra", Quantity: 1}}, map[string]catalog.Product{})
	if len(problems) != 1 || problems[0].Code != "not_found" || problems[0].ID != "polera-negra" {
		t.Fatalf("problemas %+v", problems)
	}
}

func TestPedidoValido_Totales(t *testing.T) {
	lines, problems := pricing.CheckCart([]pricing.Line{{ProductID: "polera-negra", Quantity: 2}}, products())
	if len(problems) != 0 || len(lines) != 1 {
		t.Fatalf("lines %+v problems %+v", lines, problems)
	}
	if lines[0].Name != "Polera negra" || lines[0].UnitPrice != 12990 || lines[0].Quantity != 2 || lines[0].Total != 25980 {
		t.Fatalf("línea %+v", lines[0])
	}
	got, err := pricing.Total(lines, 3990)
	if err != nil {
		t.Fatal(err)
	}
	if got.Subtotal != 25980 || got.ShippingTotal != 3990 || got.Total != 29970 || got.TaxIncluded != 4785 {
		t.Fatalf("totales %+v", got)
	}
}

func TestRetiroHabilitado_Totales(t *testing.T) {
	lines, problems := pricing.CheckCart([]pricing.Line{{ProductID: "polera-blanca", Quantity: 1}}, products())
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	got, err := pricing.Total(lines, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.ShippingTotal != 0 || got.Total != 11990 || got.Subtotal != 11990 {
		t.Fatalf("totales %+v", got)
	}
}

func TestTotal_Desbordamiento(t *testing.T) {
	_, err := pricing.Total([]pricing.PricedLine{{
		ProductID: "gigante",
		UnitPrice: amount.Max,
		Quantity:  999,
	}}, 0)
	if !errors.Is(err, amount.ErrOutOfRange) {
		t.Fatalf("err %v", err)
	}
}
