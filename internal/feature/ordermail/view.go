package ordermail

import (
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
)

// lineView es una fila de la tabla del correo. Las plantillas no ven el dominio.
type lineView struct {
	Name     string
	Options  string // «Talla: XL · Estampado: Con estampado»; vacío sin opciones
	Quantity int
	Total    amount.Minor
}

// view es el dato que reciben las plantillas. Solo campos ya resueltos.
type view struct {
	StoreName       string
	Number          int64
	Test            bool
	BuyerName       string
	BuyerEmail      string
	BuyerPhone      string
	BuyerRUT        string
	Lines           []lineView
	Subtotal        amount.Minor
	DiscountTotal   amount.Minor
	CouponCode      string // del cupón aplicado; vacío sin cupón
	Shipping        amount.Minor
	Total           amount.Minor
	TaxIncluded     amount.Minor
	Pickup          bool
	Address         string
	RegionName      string
	Instructions    string
	PanelURL        string
	TrackingCarrier string
	TrackingNumber  string
	TrackingURL     string
	CancelReason    string
	WasPaid         bool
}

func buildView(st store.Store, o order.Order, panelURL string) view {
	lines := make([]lineView, len(o.Items))
	for i, ln := range o.Items {
		lines[i] = lineView{Name: ln.Name, Options: optionsText(ln.Options), Quantity: ln.Quantity, Total: ln.Total}
	}
	v := view{
		StoreName:       st.PublicName,
		Number:          o.Number,
		Test:            !o.Livemode,
		BuyerName:       o.Customer.Name,
		BuyerEmail:      o.Customer.Email,
		BuyerPhone:      strings.TrimSpace(o.Customer.Phone),
		BuyerRUT:        strings.TrimSpace(o.Customer.RUT),
		Lines:           lines,
		Subtotal:        o.Totals.Subtotal,
		DiscountTotal:   o.Totals.DiscountTotal,
		CouponCode:      o.CouponCode,
		Shipping:        o.Totals.ShippingTotal,
		Total:           o.Totals.Total,
		TaxIncluded:     o.Totals.TaxIncluded,
		Pickup:          o.ShippingMethod == "pickup",
		PanelURL:        panelURL,
		TrackingCarrier: strings.TrimSpace(o.TrackingCarrier),
		TrackingNumber:  strings.TrimSpace(o.TrackingNumber),
		TrackingURL:     strings.TrimSpace(o.TrackingURL),
		CancelReason:    strings.TrimSpace(o.CancelReason),
	}
	if v.Pickup {
		v.Instructions = st.PickupInstructions
		return v
	}
	if o.Address != nil {
		v.Address, v.RegionName = formatAddress(o.Address)
	}
	return v
}

func formatAddress(a *order.Address) (street, region string) {
	parts := make([]string, 0, 3)
	for _, p := range []string{a.Line1, a.Line2, a.Comuna} {
		p = strings.TrimSpace(p)
		if p != "" {
			parts = append(parts, p)
		}
	}
	if name, ok := regioncl.Name(strings.TrimSpace(a.Region)); ok {
		region = name
	} else {
		region = strings.TrimSpace(a.Region)
	}
	return strings.Join(parts, ", "), region
}

// optionsText junta lo elegido en una línea. El escapado lo hace html/template.
func optionsText(opts []pricing.ChosenOption) string {
	parts := make([]string, len(opts))
	for i, o := range opts {
		parts[i] = o.Name + ": " + o.Value
	}
	return strings.Join(parts, " · ")
}
