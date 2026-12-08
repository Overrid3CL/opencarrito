package order

import (
	"errors"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
)

var (
	ErrNotFound            = errors.New("order: not found")
	ErrNotPayable          = errors.New("order: not payable")
	ErrShippingUnavailable = errors.New("order: shipping method unavailable")
)

type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "order: validation" }

type CartError struct {
	Items []pricing.ItemProblem
}

func (e *CartError) Error() string { return "order: cart invalid" }

type TotalChangedError struct {
	Lines  []pricing.PricedLine
	Totals pricing.Totals
}

func (e *TotalChangedError) Error() string { return "order: total changed" }
