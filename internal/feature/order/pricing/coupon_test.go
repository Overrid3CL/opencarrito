package pricing_test

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

func percent(code string, value int64) *pricing.Coupon {
	return &pricing.Coupon{Code: code, Kind: "percent", Value: value}
}

func fixed(code string, value int64) *pricing.Coupon {
	return &pricing.Coupon{Code: code, Kind: "fixed", Value: value}
}

// TestDescuentoDelCupon cubre «Descuento del cupón» y «Cupón que no se aplica»
// de specs/cupones, más los bordes que pide tasks.md (1 %, 100 % con despacho, subtotal 1).
func TestDescuentoDelCupon(t *testing.T) {
	cases := []struct {
		name         string
		product      string
		qty          int
		method       string
		coupon       *pricing.Coupon
		wantApplied  bool
		wantReason   string
		wantMin      amount.Minor
		wantDiscount amount.Minor
		wantTotal    amount.Minor
		wantTax      amount.Minor
	}{
		{"Diez por ciento", "polera-negra", 2, "delivery", percent("VERANO10", 10), true, "", 0, 2598, 27372, 4370},
		{"Redondeo hacia abajo", "polera-negra", 1, "pickup", percent("QUINCE", 15), true, "", 0, 1948, 11042, 1763},
		{"Monto fijo", "polera-negra", 2, "delivery", fixed("CINCO", 5000), true, "", 0, 5000, 24970, 3987},
		{"Monto fijo mayor que el subtotal", "polera-negra", 2, "delivery", fixed("GRANDE", 50000), true, "", 0, 25980, 3990, 637},
		{"Cien por ciento con despacho deja solo el despacho", "polera-negra", 2, "delivery", percent("TODO", 100), true, "", 0, 25980, 3990, 637},
		{"Total en cero", "polera-negra", 1, "pickup", percent("TODO", 100), false, pricing.ReasonInvalid, 0, 0, 12990, 2074},
		{"Monto fijo igual al subtotal con retiro", "polera-negra", 1, "pickup", fixed("IGUAL", 12990), false, pricing.ReasonInvalid, 0, 0, 12990, 2074},
		{"Uno por ciento", "polera-negra", 1, "pickup", percent("UNO", 1), true, "", 0, 129, 12861, 2053},
		{"Subtotal 1 con porcentaje descuenta 0", "uno", 1, "pickup", percent("DIEZ", 10), true, "", 0, 0, 1, 0},
		{"Subtotal 1 con monto fijo no deja total 0", "uno", 1, "pickup", fixed("PESO", 1), false, pricing.ReasonInvalid, 0, 0, 1, 0},
		{"Subtotal 1 con despacho y monto fijo", "uno", 1, "delivery", fixed("PESO", 1), true, "", 0, 1, 3990, 637},
		{
			"Compra mínima", "polera-negra", 2, "delivery",
			&pricing.Coupon{Code: "VERANO10", Kind: "percent", Value: 10, MinSubtotal: 30000},
			false, pricing.ReasonMinSubtotal, 30000, 0, 29970, 4785,
		},
		{
			"Compra mínima alcanzada justo", "polera-negra", 2, "delivery",
			&pricing.Coupon{Code: "VERANO10", Kind: "percent", Value: 10, MinSubtotal: 25980},
			true, "", 0, 2598, 27372, 4370,
		},
	}
	prods := products()
	prods["uno"] = catalog.Product{ID: "uno", Name: "Un peso", Price: 1}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, problems, err := pricing.Compute(pricing.Input{
				Lines:    []pricing.Line{{ProductID: tc.product, Quantity: tc.qty}},
				Products: prods,
				Shipping: pricing.Shipping{Method: tc.method, FlatCost: 3990},
				Coupon:   tc.coupon,
			})
			if err != nil || len(problems) != 0 {
				t.Fatalf("err %v problemas %+v", err, problems)
			}
			if result.Coupon == nil || result.Coupon.Code != tc.coupon.Code {
				t.Fatalf("cupón %+v", result.Coupon)
			}
			got := result.Coupon
			if got.Applied != tc.wantApplied || got.Reason != tc.wantReason || got.MinSubtotal != tc.wantMin {
				t.Fatalf("resultado del cupón %+v", got)
			}
			tot := result.Totals
			if tot.DiscountTotal != tc.wantDiscount || tot.Total != tc.wantTotal || tot.TaxIncluded != tc.wantTax {
				t.Fatalf("totales %+v", tot)
			}
			if tot.Total != tot.Subtotal-tot.DiscountTotal+tot.ShippingTotal {
				t.Fatalf("total no cuadra %+v", tot)
			}
		})
	}
}

func TestSinCupon_ResultadoSinCupon(t *testing.T) {
	result, _, err := pricing.Compute(pricing.Input{
		Lines:    []pricing.Line{{ProductID: "polera-negra", Quantity: 1}},
		Products: products(),
		Shipping: pricing.Shipping{Method: "pickup"},
	})
	if err != nil || result.Coupon != nil || result.Totals.DiscountTotal != 0 {
		t.Fatalf("err %v cupón %+v totales %+v", err, result.Coupon, result.Totals)
	}
}

func TestCupon_EnElLimiteDeMonto(t *testing.T) {
	// 999 × amount.Max/999 no desborda: el porcentaje se calcula en int64.
	prods := map[string]catalog.Product{"caro": {ID: "caro", Name: "Caro", Price: amount.Max}}
	result, _, err := pricing.Compute(pricing.Input{
		Lines:    []pricing.Line{{ProductID: "caro", Quantity: 1}},
		Products: prods,
		Shipping: pricing.Shipping{Method: "pickup"},
		Coupon:   percent("MITAD", 50),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Totals.DiscountTotal != 499_999_999_999 || result.Totals.Total != 500_000_000_000 {
		t.Fatalf("totales %+v", result.Totals)
	}
}
