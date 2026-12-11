// Package pricing calcula líneas y totales de un pedido. No toca la base ni HTTP.
package pricing

import (
	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

type Line struct {
	ProductID string
	Quantity  int
}

type PricedLine struct {
	ProductID string
	Name      string
	UnitPrice amount.Minor
	Quantity  int
	Total     amount.Minor
	URL       string
	ImageURL  string
}

type Totals struct {
	Subtotal      amount.Minor
	DiscountTotal amount.Minor
	ShippingTotal amount.Minor
	Total         amount.Minor
	TaxIncluded   amount.Minor
}

type ItemProblem struct {
	ID          string
	Code        string // "not_found" | "duplicated" | "max_quantity_exceeded"
	MaxQuantity int    // solo con max_quantity_exceeded
}

type Shipping struct {
	Method   string       // "delivery" | "pickup"
	FlatCost amount.Minor // costo fijo de la tienda; se ignora con pickup
}

type Input struct {
	Lines    []Line
	Products map[string]catalog.Product // lo que devolvió FindActive
	Shipping Shipping
}

type Result struct {
	Lines  []PricedLine
	Totals Totals
}

// Compute valida el carrito y calcula líneas y totales. Si hay problemas de
// carrito devuelve los problemas y un Result vacío. error solo es
// amount.ErrOutOfRange.
func Compute(in Input) (Result, []ItemProblem, error) {
	priced, problems := checkCart(in.Lines, in.Products)
	if len(problems) > 0 {
		return Result{}, problems, nil
	}

	shipping := amount.Minor(0)
	if in.Shipping.Method == "delivery" {
		shipping = in.Shipping.FlatCost
	}

	totals, err := total(priced, shipping)
	if err != nil {
		return Result{}, nil, err
	}
	return Result{Lines: priced, Totals: totals}, nil, nil
}

// checkCart valida las líneas contra los productos que FindActive devolvió.
// Si hay problemas, las líneas devueltas son nil y los problemas siguen el
// orden del carrito. Un id repetido produce un solo problema duplicated, en
// la posición de su primera aparición, y no se evalúa nada más de ese id.
func checkCart(lines []Line, products map[string]catalog.Product) ([]PricedLine, []ItemProblem) {
	count := make(map[string]int, len(lines))
	for _, ln := range lines {
		count[ln.ProductID]++
	}

	problems := make([]ItemProblem, 0)
	priced := make([]PricedLine, 0, len(lines))
	seen := map[string]bool{}
	for _, ln := range lines {
		if seen[ln.ProductID] {
			continue
		}
		seen[ln.ProductID] = true
		if count[ln.ProductID] > 1 {
			problems = append(problems, ItemProblem{ID: ln.ProductID, Code: "duplicated"})
			continue
		}
		prod, ok := products[ln.ProductID]
		if !ok {
			problems = append(problems, ItemProblem{ID: ln.ProductID, Code: "not_found"})
			continue
		}
		if prod.MaxQuantity != nil && ln.Quantity > *prod.MaxQuantity {
			problems = append(problems, ItemProblem{
				ID: ln.ProductID, Code: "max_quantity_exceeded", MaxQuantity: *prod.MaxQuantity,
			})
			continue
		}
		lineTotal, err := prod.Price.Mul(ln.Quantity)
		if err != nil {
			// El desborde lo rechaza total. La línea igual sale para que el
			// llamador pueda llegar a ese paso.
			lineTotal = 0
		}
		priced = append(priced, PricedLine{
			ProductID: ln.ProductID,
			Name:      prod.Name,
			UnitPrice: prod.Price,
			Quantity:  ln.Quantity,
			Total:     lineTotal,
			URL:       prod.URL,
			ImageURL:  prod.ImageURL,
		})
	}
	if len(problems) > 0 {
		return nil, problems
	}
	return priced, nil
}

// total suma las líneas y el envío. shipping es el costo fijo del despacho, o 0
// si el pedido es retiro. Devuelve amount.ErrOutOfRange si alguna suma supera amount.Max.
// DiscountTotal es 0 hasta que existan los cupones.
func total(lines []PricedLine, shipping amount.Minor) (Totals, error) {
	parts := make([]amount.Minor, 0, len(lines))
	for _, ln := range lines {
		lineTotal, err := ln.UnitPrice.Mul(ln.Quantity)
		if err != nil {
			return Totals{}, err
		}
		parts = append(parts, lineTotal)
	}
	subtotal, err := amount.Sum(parts...)
	if err != nil {
		return Totals{}, err
	}
	// DiscountTotal es 0 hasta los cupones: total = subtotal − 0 + shipping.
	const discount amount.Minor = 0
	grand, err := amount.Sum(subtotal, shipping)
	if err != nil {
		return Totals{}, err
	}
	_, vat := amount.VATIncluded(grand)
	return Totals{
		Subtotal:      subtotal,
		DiscountTotal: discount,
		ShippingTotal: shipping,
		Total:         grand,
		TaxIncluded:   vat,
	}, nil
}
