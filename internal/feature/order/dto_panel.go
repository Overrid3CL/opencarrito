package order

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
)

// PanelEvent es una línea de la bitácora que sí puede ver el panel.
// El detalle crudo de la pasarela no viaja al navegador.
type PanelEvent struct {
	Source         string `json:"source"`
	Kind           string `json:"kind"`
	FromStatus     string `json:"fromStatus"`
	ToStatus       string `json:"toStatus"`
	ProviderStatus string `json:"providerStatus"`
	CreatedAt      string `json:"createdAt"`
}

// PanelPayment es un intento de pago, plano, para el detalle del pedido.
type PanelPayment struct {
	ID            string       `json:"id"`
	Attempt       int          `json:"attempt"`
	Gateway       string       `json:"gateway"`
	Status        string       `json:"status"`
	Amount        amount.Minor `json:"amount"`
	Currency      string       `json:"currency"`
	FailureReason string       `json:"failureReason"`
	ProviderRef   string       `json:"providerRef"`
	CreatedAt     string       `json:"createdAt"`
	UpdatedAt     string       `json:"updatedAt"`
	ExpiresAt     string       `json:"expiresAt"`
	PaidAt        string       `json:"paidAt,omitempty"`
	Events        []PanelEvent `json:"events"`
}

type orderListDTO struct {
	ID                string       `json:"id"`
	Number            int64        `json:"number"`
	Status            string       `json:"status"`
	Total             amount.Minor `json:"total"`
	CustomerName      string       `json:"customerName"`
	CustomerEmail     string       `json:"customerEmail"`
	NeedsReview       bool         `json:"needsReview"`
	CreatedAt         string       `json:"createdAt"`
	FulfillmentStatus string       `json:"fulfillmentStatus"`
	ShippingMethod    string       `json:"shippingMethod"`
	HasInvoice        bool         `json:"hasInvoice"`
}

type orderFiltersDTO struct {
	Mode        string `json:"mode"`
	Status      string `json:"status"`
	Fulfillment string `json:"fulfillment"`
	Review      bool   `json:"review"`
	Invoice     bool   `json:"invoice"`
	Q           string `json:"q"`
}

type orderPaginationDTO struct {
	Page    int `json:"page"`
	PerPage int `json:"perPage"`
	Total   int `json:"total"`
}

type panelCustomerDTO struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	RUT   string `json:"rut"`
}

type panelAddressDTO struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	Comuna     string `json:"comuna"`
	Region     string `json:"region"`
	RegionName string `json:"regionName"`
}

// panelInvoiceDTO son los datos de factura del detalle. El RUT va normalizado
// (77777777-7); la pantalla lo muestra con puntos.
type panelInvoiceDTO struct {
	BusinessName string `json:"businessName"`
	RUT          string `json:"rut"`
	Activity     string `json:"activity"`
	Line1        string `json:"line1"`
	Comuna       string `json:"comuna"`
	Region       string `json:"region"`
	RegionName   string `json:"regionName"`
}

type panelItemDTO struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	UnitPrice amount.Minor     `json:"unitPrice"`
	Quantity  int              `json:"quantity"`
	Total     amount.Minor     `json:"total"`
	ImageURL  string           `json:"imageUrl"`
	URL       string           `json:"url"`
	Options   []panelOptionDTO `json:"options"`
}

type panelOptionDTO struct {
	Name       string `json:"name"`
	Value      string `json:"value"`
	PriceDelta int64  `json:"priceDelta"`
}

type panelTrackingDTO struct {
	Carrier string `json:"carrier"`
	Number  string `json:"number"`
	URL     string `json:"url"`
}

type panelOrderCanDTO struct {
	Cancel       bool `json:"cancel"`
	Fulfill      bool `json:"fulfill"`
	EditTracking bool `json:"editTracking"`
}

type panelOrderDTO struct {
	ID                string            `json:"id"`
	Number            int64             `json:"number"`
	Status            string            `json:"status"`
	Livemode          bool              `json:"livemode"`
	Currency          string            `json:"currency"`
	Subtotal          amount.Minor      `json:"subtotal"`
	DiscountTotal     amount.Minor      `json:"discountTotal"`
	CouponCode        string            `json:"couponCode"`
	ShippingTotal     amount.Minor      `json:"shippingTotal"`
	ShippingZone      string            `json:"shippingZone"` // "" con costo fijo o retiro
	ShippingGrams     int64             `json:"shippingWeightGrams"`
	Total             amount.Minor      `json:"total"`
	TaxIncluded       amount.Minor      `json:"taxIncluded"`
	Items             []panelItemDTO    `json:"items"`
	ShippingMethod    string            `json:"shippingMethod"`
	CreatedAt         string            `json:"createdAt"`
	ExpiresAt         string            `json:"expiresAt"`
	PaidAt            string            `json:"paidAt,omitempty"`
	LastPaymentStatus string            `json:"lastPaymentStatus,omitempty"`
	Customer          panelCustomerDTO  `json:"customer"`
	Address           *panelAddressDTO  `json:"address,omitempty"`
	Invoice           *panelInvoiceDTO  `json:"invoice"`
	OriginHost        string            `json:"originHost"`
	NeedsReview       bool              `json:"needsReview"`
	ReviewReason      string            `json:"reviewReason,omitempty"`
	FulfillmentStatus string            `json:"fulfillmentStatus"`
	FulfilledAt       string            `json:"fulfilledAt,omitempty"`
	Tracking          *panelTrackingDTO `json:"tracking"`
	CancelledAt       string            `json:"cancelledAt,omitempty"`
	CancelReason      string            `json:"cancelReason,omitempty"`
	Can               panelOrderCanDTO  `json:"can"`
}

func toOrderListDTO(rows []ListRow) []orderListDTO {
	out := make([]orderListDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, orderListDTO{
			ID: row.ID, Number: row.Number, Status: row.Status, Total: row.Total,
			CustomerName: row.CustomerName, CustomerEmail: row.CustomerEmail,
			NeedsReview: row.NeedsReview, CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339),
			FulfillmentStatus: row.FulfillmentStatus, ShippingMethod: row.ShippingMethod,
			HasInvoice: row.HasInvoice,
		})
	}
	return out
}

func toPanelOrder(o Order, payments []PanelPayment, canManage bool) panelOrderDTO {
	items := make([]panelItemDTO, 0, len(o.Items))
	for _, ln := range o.Items {
		items = append(items, panelItemDTO{
			ID: ln.ProductID, Name: ln.Name, UnitPrice: ln.UnitPrice,
			Quantity: ln.Quantity, Total: ln.Total, ImageURL: ln.ImageURL, URL: ln.URL,
			Options: toPanelOptions(ln.Options),
		})
	}
	out := panelOrderDTO{
		ID: o.ID, Number: o.Number, Status: o.Status, Livemode: o.Livemode, Currency: o.Currency,
		Subtotal: o.Totals.Subtotal, DiscountTotal: o.Totals.DiscountTotal,
		ShippingTotal: o.Totals.ShippingTotal, Total: o.Totals.Total, TaxIncluded: o.Totals.TaxIncluded,
		Items: items, ShippingMethod: o.ShippingMethod,
		CreatedAt: o.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt: o.ExpiresAt.UTC().Format(time.RFC3339),
		Customer: panelCustomerDTO{
			Email: o.Customer.Email, Name: o.Customer.Name, Phone: o.Customer.Phone, RUT: o.Customer.RUT,
		},
		CouponCode:   o.CouponCode,
		ShippingZone: o.ShippingZoneName, ShippingGrams: o.ShippingWeightGrams,
		OriginHost: o.OriginHost, NeedsReview: o.NeedsReview, ReviewReason: o.ReviewReason,
		FulfillmentStatus: o.FulfillmentStatus, CancelReason: o.CancelReason,
		Can: panelActions(o, canManage),
	}
	if o.PaidAt != nil {
		out.PaidAt = o.PaidAt.UTC().Format(time.RFC3339)
	}
	if o.FulfilledAt != nil {
		out.FulfilledAt = o.FulfilledAt.UTC().Format(time.RFC3339)
	}
	if o.CancelledAt != nil {
		out.CancelledAt = o.CancelledAt.UTC().Format(time.RFC3339)
	}
	if o.TrackingCarrier != "" || o.TrackingNumber != "" || o.TrackingURL != "" {
		out.Tracking = &panelTrackingDTO{
			Carrier: o.TrackingCarrier, Number: o.TrackingNumber, URL: o.TrackingURL,
		}
	}
	if o.Address != nil {
		name, ok := regioncl.Name(o.Address.Region)
		if !ok {
			name = o.Address.Region
		}
		out.Address = &panelAddressDTO{
			Line1: o.Address.Line1, Line2: o.Address.Line2, Comuna: o.Address.Comuna,
			Region: o.Address.Region, RegionName: name,
		}
	}
	if o.Invoice != nil {
		name, ok := regioncl.Name(o.Invoice.Address.Region)
		if !ok {
			name = o.Invoice.Address.Region
		}
		out.Invoice = &panelInvoiceDTO{
			BusinessName: o.Invoice.BusinessName, RUT: o.Invoice.RUT, Activity: o.Invoice.Activity,
			Line1: o.Invoice.Address.Line1, Comuna: o.Invoice.Address.Comuna,
			Region: o.Invoice.Address.Region, RegionName: name,
		}
	}
	if len(payments) > 0 {
		out.LastPaymentStatus = payments[0].Status
	}
	return out
}

func toPanelOptions(in []pricing.ChosenOption) []panelOptionDTO {
	out := make([]panelOptionDTO, len(in))
	for i, o := range in {
		out[i] = panelOptionDTO{Name: o.Name, Value: o.Value, PriceDelta: o.PriceDelta}
	}
	return out
}

func panelActions(o Order, canManage bool) panelOrderCanDTO {
	if !canManage {
		return panelOrderCanDTO{}
	}
	return panelOrderCanDTO{
		Cancel: (o.Status == StatusPendingPayment || o.Status == StatusPaid) &&
			o.FulfillmentStatus == FulfillmentUnfulfilled,
		Fulfill: o.Status == StatusPaid && o.FulfillmentStatus == FulfillmentUnfulfilled,
		EditTracking: o.Status == StatusPaid && o.FulfillmentStatus == FulfillmentFulfilled &&
			o.ShippingMethod == ShippingDelivery,
	}
}
