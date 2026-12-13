package webhook

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/google/uuid"
)

const (
	TypeOrderPaid   = "order.paid"
	TypeWebhookTest = "webhook.test"

	maxEventBody = 200 * 1024
)

// Envelope es el sobre común de todos los eventos salientes.
type Envelope struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
	Livemode  bool   `json:"livemode"`
	Data      any    `json:"data"`
}

type orderPaidData struct {
	Order orderPaidOrder `json:"order"`
}

type orderPaidOrder struct {
	ID              string            `json:"id"`
	Number          int64             `json:"number"`
	Status          string            `json:"status"`
	Currency        string            `json:"currency"`
	Subtotal        amount.Minor      `json:"subtotal"`
	ShippingTotal   amount.Minor      `json:"shipping_total"`
	DiscountTotal   amount.Minor      `json:"discount_total"`
	Total           amount.Minor      `json:"total"`
	TaxIncluded     amount.Minor      `json:"tax_included"`
	Coupon          *orderPaidCoupon  `json:"coupon"`
	CreatedAt       string            `json:"created_at"`
	PaidAt          string            `json:"paid_at"`
	Customer        orderPaidCustomer `json:"customer"`
	Invoice         *orderPaidInvoice `json:"invoice"`
	ShippingMethod  string            `json:"shipping_method"`
	ShippingAddress *orderPaidAddress `json:"shipping_address"`
	Items           []orderPaidItem   `json:"items"`
	Payment         orderPaidPayment  `json:"payment"`

	// ShippingZone es la zona cobrada ("" con costo fijo o retiro) y
	// ShippingWeightGrams el peso del cálculo (0 con retiro).
	ShippingZone        string `json:"shipping_zone"`
	ShippingWeightGrams int64  `json:"shipping_weight_grams"`
}

// orderPaidCoupon es el cupón del pedido; el monto está en discount_total.
type orderPaidCoupon struct {
	Code string `json:"code"`
}

type orderPaidCustomer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	RUT   string `json:"rut"`
}

// orderPaidInvoice son los datos de factura tal como se guardaron; el pedido
// que no la pidió lleva null.
type orderPaidInvoice struct {
	BusinessName string               `json:"business_name"`
	RUT          string               `json:"rut"`
	Activity     string               `json:"activity"`
	Address      orderPaidInvoiceAddr `json:"address"`
}

type orderPaidInvoiceAddr struct {
	Line1      string `json:"line1"`
	Comuna     string `json:"comuna"`
	ComunaCode string `json:"comuna_code"`
	Region     string `json:"region"`
}

type orderPaidAddress struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	Comuna     string `json:"comuna"`
	ComunaCode string `json:"comuna_code"`
	Region     string `json:"region"`
}

type orderPaidItem struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	UnitPrice amount.Minor      `json:"unit_price"`
	Quantity  int               `json:"quantity"`
	Options   []orderPaidOption `json:"options"`
	Total     amount.Minor      `json:"total"`
	URL       string            `json:"url"`
	ImageURL  string            `json:"image_url"`
}

// orderPaidOption es lo elegido en una línea, igual que en la API pública.
type orderPaidOption struct {
	Name       string `json:"name"`
	Value      string `json:"value"`
	PriceDelta int64  `json:"price_delta"`
}

type orderPaidPayment struct {
	ID      string       `json:"id"`
	Gateway string       `json:"gateway"`
	Amount  amount.Minor `json:"amount"`
}

// NewEventID genera un identificador evt_ + UUID v4 sin guiones.
func NewEventID() string {
	return "evt_" + strings.ReplaceAll(uuid.NewString(), "-", "")
}

// NewOrderPaid arma el cuerpo de order.paid. Si supera 200 KiB, vacía url e
// image_url de todas las líneas y vuelve a serializar.
func NewOrderPaid(o order.Order, items []pricing.PricedLine, p payment.Payment, now time.Time) (id string, body []byte, err error) {
	id = NewEventID()
	payload := buildOrderPaid(o, items, p, now, id, false)
	body, err = json.Marshal(payload)
	if err != nil {
		return "", nil, err
	}
	if len(body) <= maxEventBody {
		return id, body, nil
	}
	payload = buildOrderPaid(o, items, p, now, id, true)
	body, err = json.Marshal(payload)
	if err != nil {
		return "", nil, err
	}
	return id, body, nil
}

// NewTestEvent arma un evento webhook.test con data vacío.
func NewTestEvent(livemode bool, now time.Time) (id string, body []byte, err error) {
	id = NewEventID()
	env := Envelope{
		ID:        id,
		Type:      TypeWebhookTest,
		CreatedAt: now.UTC().Format(time.RFC3339),
		Livemode:  livemode,
		Data:      map[string]any{},
	}
	body, err = json.Marshal(env)
	return id, body, err
}

func buildOrderPaid(o order.Order, items []pricing.PricedLine, p payment.Payment, now time.Time, id string, stripURLs bool) Envelope {
	paidAt := now.UTC()
	if o.PaidAt != nil {
		paidAt = o.PaidAt.UTC()
	}
	lines := make([]orderPaidItem, len(items))
	for i, ln := range items {
		url, image := ln.URL, ln.ImageURL
		if stripURLs {
			url, image = "", ""
		}
		opts := make([]orderPaidOption, len(ln.Options))
		for j, o := range ln.Options {
			opts[j] = orderPaidOption{Name: o.Name, Value: o.Value, PriceDelta: o.PriceDelta}
		}
		lines[i] = orderPaidItem{
			ID: ln.ProductID, Name: ln.Name, UnitPrice: ln.UnitPrice,
			Quantity: ln.Quantity, Options: opts, Total: ln.Total, URL: url, ImageURL: image,
		}
	}
	var addr *orderPaidAddress
	if o.Address != nil {
		addr = &orderPaidAddress{
			Line1: o.Address.Line1, Line2: o.Address.Line2,
			Comuna: o.Address.Comuna, ComunaCode: o.Address.ComunaCode, Region: o.Address.Region,
		}
	}
	var invoice *orderPaidInvoice
	if o.Invoice != nil {
		invoice = &orderPaidInvoice{
			BusinessName: o.Invoice.BusinessName, RUT: o.Invoice.RUT, Activity: o.Invoice.Activity,
			Address: orderPaidInvoiceAddr{
				Line1: o.Invoice.Address.Line1, Comuna: o.Invoice.Address.Comuna,
				ComunaCode: o.Invoice.Address.ComunaCode, Region: o.Invoice.Address.Region,
			},
		}
	}
	var coupon *orderPaidCoupon
	if o.CouponCode != "" {
		coupon = &orderPaidCoupon{Code: o.CouponCode}
	}
	return Envelope{
		ID:        id,
		Type:      TypeOrderPaid,
		CreatedAt: now.UTC().Format(time.RFC3339),
		Livemode:  o.Livemode,
		Data: orderPaidData{
			Order: orderPaidOrder{
				ID: o.ID, Number: o.Number, Status: o.Status, Currency: o.Currency,
				Subtotal: o.Totals.Subtotal, ShippingTotal: o.Totals.ShippingTotal,
				DiscountTotal: o.Totals.DiscountTotal, Total: o.Totals.Total, TaxIncluded: o.Totals.TaxIncluded,
				Coupon:    coupon,
				CreatedAt: o.CreatedAt.UTC().Format(time.RFC3339),
				PaidAt:    paidAt.Format(time.RFC3339),
				Customer: orderPaidCustomer{
					Name: o.Customer.Name, Email: o.Customer.Email,
					Phone: o.Customer.Phone, RUT: o.Customer.RUT,
				},
				Invoice:         invoice,
				ShippingMethod:  o.ShippingMethod,
				ShippingAddress: addr,
				Items:           lines,
				Payment: orderPaidPayment{
					ID: p.ID, Gateway: p.Gateway, Amount: p.Amount,
				},
				ShippingZone: o.ShippingZoneName, ShippingWeightGrams: o.ShippingWeightGrams,
			},
		},
	}
}
