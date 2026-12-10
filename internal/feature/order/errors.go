package order

import (
	"errors"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
)

var (
	ErrNotFound            = errors.New("order: not found")
	ErrNotPayable          = errors.New("order: not payable")
	ErrShippingUnavailable = errors.New("order: shipping method unavailable")
	ErrNotCancellable      = errors.New("order: not cancellable")
	ErrNotFulfillable      = errors.New("order: not fulfillable")
	ErrNoTracking          = errors.New("order: tracking not editable")
	ErrStale               = errors.New("order: changed since it was read")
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
