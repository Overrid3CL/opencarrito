package ordermail

import (
	"strconv"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
	"github.com/Overrid3CL/opencarrito/internal/platform/rut"
)

// lineView es una fila de la tabla del correo. Las plantillas no ven el dominio.
type lineView struct {
	Name     string
	Options  string // «Talla: XL · Estampado: Con estampado»; vacío sin opciones
	Quantity int
	Total    amount.Minor
}

// invoiceView son los datos de factura ya resueltos para las plantillas.
type invoiceView struct {
	BusinessName string
	RUT          string // con puntos y guion: 77.777.777-7
	Activity     string
	Address      string // «Av. Providencia 1234, Providencia»
	RegionName   string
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
	ShippingZone    string // zona cobrada; vacía con costo fijo o retiro
	ShippingWeight  string // «500 g»; solo junto a ShippingZone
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
	Invoice         *invoiceView // nil si el pedido no pidió factura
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
	if o.Invoice != nil {
		street, region := formatInvoiceAddress(o.Invoice.Address)
		v.Invoice = &invoiceView{
			BusinessName: o.Invoice.BusinessName,
			RUT:          rut.Format(o.Invoice.RUT),
			Activity:     o.Invoice.Activity,
			Address:      street,
			RegionName:   region,
		}
	}
	if v.Pickup {
		v.Instructions = st.PickupInstructions
		return v
	}
	if o.ShippingZoneName != "" {
		v.ShippingZone = o.ShippingZoneName
		v.ShippingWeight = formatWeight(o.ShippingWeightGrams)
	}
	if o.Address != nil {
		v.Address, v.RegionName = formatAddress(o.Address)
	}
	return v
}

// formatWeight escribe un peso en gramos: «500 g», «1 kg», «1,25 kg».
func formatWeight(grams int64) string {
	if grams < 1000 {
		return strconv.FormatInt(grams, 10) + " g"
	}
	kg := strconv.FormatFloat(float64(grams)/1000, 'f', 3, 64)
	kg = strings.TrimRight(strings.TrimRight(kg, "0"), ".")
	return strings.Replace(kg, ".", ",", 1) + " kg"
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

func formatInvoiceAddress(a order.InvoiceAddress) (street, region string) {
	return formatAddress(&order.Address{Line1: a.Line1, Comuna: a.Comuna, Region: a.Region})
}

// optionsText junta lo elegido en una línea. El escapado lo hace html/template.
func optionsText(opts []pricing.ChosenOption) string {
	parts := make([]string, len(opts))
	for i, o := range opts {
		parts[i] = o.Name + ": " + o.Value
	}
	return strings.Join(parts, " · ")
}
