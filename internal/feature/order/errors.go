package order

import (
	"errors"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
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

// ShippingDestinationError es un destino sin despacho: Reason es
// pricing.ReasonNoZone o pricing.ReasonTooHeavy.
type ShippingDestinationError struct{ Reason string }

func (e *ShippingDestinationError) Error() string { return "order: shipping destination unavailable" }

// CouponError es un cupón que no se puede aplicar al crear el pedido.
type CouponError struct {
	Reason      string // pricing.ReasonInvalid | pricing.ReasonMinSubtotal
	MinSubtotal amount.Minor
}

func (e *CouponError) Error() string { return "order: coupon invalid" }

type TotalChangedError struct {
	Lines  []pricing.PricedLine
	Totals pricing.Totals
	Coupon *pricing.CouponResult
}

func (e *TotalChangedError) Error() string { return "order: total changed" }
