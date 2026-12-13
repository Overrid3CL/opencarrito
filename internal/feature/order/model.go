package order

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const (
	StatusPendingPayment = "pending_payment"
	StatusPaid           = "paid"
	StatusExpired        = "expired"
	StatusCancelled      = "cancelled"

	FulfillmentUnfulfilled = "unfulfilled"
	FulfillmentFulfilled   = "fulfilled"

	ShippingDelivery = "delivery"
	ShippingPickup   = "pickup"

	// TTL es cuánto puede pagarse un pedido sin pagar.
	TTL = 2 * time.Hour
)

type Customer struct {
	Email string
	Name  string
	Phone string
	RUT   string
}

type Address struct {
	Line1  string `json:"line1"`
	Line2  string `json:"line2"`
	Comuna string `json:"comuna"`
	// ComunaCode es el Código Único Territorial de la comuna; vacío en los
	// pedidos anteriores a f1b-09.
	ComunaCode string `json:"comuna_code"`
	Region     string `json:"region"`
}

type Order struct {
	ID                string
	OrgID             string
	Livemode          bool
	Number            int64
	Status            string
	Currency          string
	Totals            pricing.Totals
	Customer          Customer
	ShippingMethod    string
	Address           *Address
	OriginHost        string
	Items             []pricing.PricedLine
	CreatedAt         time.Time
	UpdatedAt         time.Time
	ExpiresAt         time.Time
	PaidAt            *time.Time
	NeedsReview       bool
	ReviewReason      string
	FulfillmentStatus string
	FulfilledAt       *time.Time
	TrackingCarrier   string
	TrackingNumber    string
	TrackingURL       string
	CancelledAt       *time.Time
	CancelReason      string
	// CouponID y CouponCode son del cupón aplicado; vacíos si no hubo. El
	// descuento está en Totals.DiscountTotal.
	CouponID   string
	CouponCode string
	// ShippingWeightGrams es el peso con que se calculó el despacho (0 con
	// retiro). ShippingZoneName es la zona cobrada: vacía con costo fijo y con retiro.
	ShippingWeightGrams int64
	ShippingZoneName    string
	// Invoice son los datos de factura; nil si el comprador no la pidió.
	Invoice *Invoice
}

// Payable dice si ahora se puede iniciar un pago.
func (o Order) Payable(now time.Time) bool {
	return o.Status == StatusPendingPayment && now.Before(o.ExpiresAt)
}

// CreateInput es un pedido ya validado en formato.
type CreateInput struct {
	Items          []pricing.Line
	Customer       Customer
	ShippingMethod string
	Address        *Address
	ExpectedTotal  amount.Minor
	Coupon         *string // código normalizado; nil si no se envió
	// Invoice son los datos de factura ya validados; nil si no la pidió.
	Invoice *Invoice
}

// Destination es el destino de un despacho: región y código de la comuna. Con
// retiro va vacío.
type Destination struct {
	Region     string
	ComunaCode string
}

// QuoteInput es una cotización ya validada en formato.
type QuoteInput struct {
	Items          []pricing.Line
	ShippingMethod string
	Destination    Destination // obligatorio con delivery
	Coupon         *string     // código normalizado; nil si no se envió
}
