package order

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

type orderItemDTO struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	UnitPrice amount.Minor `json:"unit_price"`
	Quantity  int          `json:"quantity"`
	Total     amount.Minor `json:"total"`
	ImageURL  string       `json:"image_url"`
	URL       string       `json:"url"`
	Options   []optionDTO  `json:"options"`
}

type optionDTO struct {
	Name       string `json:"name"`
	Value      string `json:"value"`
	PriceDelta int64  `json:"price_delta"`
}

type orderDTO struct {
	Currency          string          `json:"currency"`
	Subtotal          amount.Minor    `json:"subtotal"`
	DiscountTotal     amount.Minor    `json:"discount_total"`
	ShippingTotal     amount.Minor    `json:"shipping_total"`
	Total             amount.Minor    `json:"total"`
	TaxIncluded       amount.Minor    `json:"tax_included"`
	Number            int64           `json:"number"`
	Status            string          `json:"status"`
	Livemode          bool            `json:"livemode"`
	Items             []orderItemDTO  `json:"items"`
	ShippingMethod    string          `json:"shipping_method"`
	CreatedAt         string          `json:"created_at"`
	ExpiresAt         string          `json:"expires_at"`
	PaidAt            *string         `json:"paid_at,omitempty"`
	LastPaymentStatus string          `json:"last_payment_status,omitempty"`
	Coupon            *orderCouponDTO `json:"coupon"`
}

// orderCouponDTO es el cupón de un pedido: solo el código; el monto está en discount_total.
type orderCouponDTO struct {
	Code string `json:"code"`
}

// quoteCouponDTO es lo que pasó con el cupón de una cotización.
type quoteCouponDTO struct {
	Code        string       `json:"code"`
	Applied     bool         `json:"applied"`
	Reason      string       `json:"reason,omitempty"`
	MinSubtotal amount.Minor `json:"min_subtotal,omitempty"`
}

type createdOrderDTO struct {
	orderDTO
	Token string `json:"token"`
}

type quoteDTO struct {
	Currency      string          `json:"currency"`
	Subtotal      amount.Minor    `json:"subtotal"`
	DiscountTotal amount.Minor    `json:"discount_total"`
	ShippingTotal amount.Minor    `json:"shipping_total"`
	Total         amount.Minor    `json:"total"`
	TaxIncluded   amount.Minor    `json:"tax_included"`
	Items         []orderItemDTO  `json:"items"`
	Coupon        *quoteCouponDTO `json:"coupon"`
}

type previewDTO struct {
	Currency      string          `json:"currency"`
	Subtotal      amount.Minor    `json:"subtotal"`
	DiscountTotal amount.Minor    `json:"discount_total"`
	ShippingTotal amount.Minor    `json:"shipping_total"`
	Total         amount.Minor    `json:"total"`
	TaxIncluded   amount.Minor    `json:"tax_included"`
	Items         []orderItemDTO  `json:"items"`
	Coupon        *quoteCouponDTO `json:"coupon"`
}

type itemProblemDTO struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	MaxQuantity int    `json:"max_quantity,omitempty"`
	Index       int    `json:"index"`
}

func toOrderDTO(o Order, lastPayment string, hasLast bool) orderDTO {
	items := make([]orderItemDTO, len(o.Items))
	for i, ln := range o.Items {
		items[i] = toItemDTO(ln)
	}
	out := orderDTO{
		Currency: o.Currency, Subtotal: o.Totals.Subtotal, DiscountTotal: o.Totals.DiscountTotal,
		ShippingTotal: o.Totals.ShippingTotal, Total: o.Totals.Total, TaxIncluded: o.Totals.TaxIncluded,
		Number: o.Number, Status: o.Status, Livemode: o.Livemode,
		Items: items, ShippingMethod: o.ShippingMethod,
		CreatedAt: o.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt: o.ExpiresAt.UTC().Format(time.RFC3339),
	}
	if o.CouponCode != "" {
		out.Coupon = &orderCouponDTO{Code: o.CouponCode}
	}
	if o.PaidAt != nil {
		s := o.PaidAt.UTC().Format(time.RFC3339)
		out.PaidAt = &s
	}
	if hasLast {
		out.LastPaymentStatus = lastPayment
	}
	return out
}

func toItemDTO(ln pricing.PricedLine) orderItemDTO {
	return orderItemDTO{
		ID: ln.ProductID, Name: ln.Name, UnitPrice: ln.UnitPrice,
		Quantity: ln.Quantity, Total: ln.Total, ImageURL: ln.ImageURL, URL: ln.URL,
		Options: toOptionDTOs(ln.Options),
	}
}

// toOptionDTOs nunca devuelve nil: el contrato siempre trae `options`.
func toOptionDTOs(in []pricing.ChosenOption) []optionDTO {
	out := make([]optionDTO, len(in))
	for i, o := range in {
		out[i] = optionDTO{Name: o.Name, Value: o.Value, PriceDelta: o.PriceDelta}
	}
	return out
}

func toPreview(e *TotalChangedError) previewDTO {
	items := make([]orderItemDTO, len(e.Lines))
	for i, ln := range e.Lines {
		items[i] = toItemDTO(ln)
	}
	return previewDTO{
		Currency: "CLP", Subtotal: e.Totals.Subtotal, DiscountTotal: e.Totals.DiscountTotal,
		ShippingTotal: e.Totals.ShippingTotal, Total: e.Totals.Total, TaxIncluded: e.Totals.TaxIncluded,
		Items: items, Coupon: toQuoteCoupon(e.Coupon),
	}
}

func toQuoteDTO(result pricing.Result) quoteDTO {
	items := make([]orderItemDTO, len(result.Lines))
	for i, ln := range result.Lines {
		items[i] = toItemDTO(ln)
	}
	return quoteDTO{
		Currency: "CLP", Subtotal: result.Totals.Subtotal, DiscountTotal: result.Totals.DiscountTotal,
		ShippingTotal: result.Totals.ShippingTotal, Total: result.Totals.Total, TaxIncluded: result.Totals.TaxIncluded,
		Items: items, Coupon: toQuoteCoupon(result.Coupon),
	}
}

func toQuoteCoupon(c *pricing.CouponResult) *quoteCouponDTO {
	if c == nil {
		return nil
	}
	return &quoteCouponDTO{Code: c.Code, Applied: c.Applied, Reason: c.Reason, MinSubtotal: c.MinSubtotal}
}
