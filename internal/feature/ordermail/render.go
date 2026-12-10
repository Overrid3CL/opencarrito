package ordermail

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

//go:embed templates/*.html
var templateFS embed.FS

var mailTemplates = template.Must(template.New("ordermail").Funcs(template.FuncMap{
	"clp": func(v amount.Minor) string { return v.Format() },
}).ParseFS(templateFS, "templates/*.html"))

// Render builds both messages without touching the database (for tests).
// merchant es nil cuando la tienda no tiene correo de avisos.
func (s *Service) Render(st store.Store, o order.Order) (buyer, merchant *Mail, err error) {
	base := strings.TrimRight(strings.TrimSpace(s.appBaseURL), "/")
	v := buildView(st, o, base+"/orders/"+o.ID)
	buyerHTML, err := renderTemplate("buyer_paid.html", v)
	if err != nil {
		return nil, nil, err
	}
	buyer = &Mail{
		To:      o.Customer.Email,
		Subject: withTestPrefix(o, fmt.Sprintf("Recibimos tu pago - Pedido %d de %s", o.Number, st.PublicName)),
		HTML:    buyerHTML,
	}
	if strings.TrimSpace(st.NotificationEmail) == "" {
		return buyer, nil, nil
	}
	merchantHTML, err := renderTemplate("merchant_paid.html", v)
	if err != nil {
		return nil, nil, err
	}
	merchant = &Mail{
		To:      strings.TrimSpace(st.NotificationEmail),
		Subject: withTestPrefix(o, fmt.Sprintf("Nuevo pedido pagado - %d (%s)", o.Number, o.Totals.Total.Format())),
		HTML:    merchantHTML,
	}
	return buyer, merchant, nil
}

// RenderFulfilled arma el correo de pedido despachado.
func (s *Service) RenderFulfilled(st store.Store, o order.Order) (*Mail, error) {
	v := buildView(st, o, "")
	html, err := renderTemplate("buyer_fulfilled.html", v)
	if err != nil {
		return nil, err
	}
	return &Mail{
		To:      o.Customer.Email,
		Subject: withTestPrefix(o, fmt.Sprintf("Tu pedido %d de %s va en camino", o.Number, st.PublicName)),
		HTML:    html,
	}, nil
}

// RenderCancelled arma el correo de pedido cancelado.
func (s *Service) RenderCancelled(st store.Store, o order.Order, wasPaid bool) (*Mail, error) {
	v := buildView(st, o, "")
	v.WasPaid = wasPaid
	html, err := renderTemplate("buyer_cancelled.html", v)
	if err != nil {
		return nil, err
	}
	return &Mail{
		To:      o.Customer.Email,
		Subject: withTestPrefix(o, fmt.Sprintf("Cancelamos tu pedido %d de %s", o.Number, st.PublicName)),
		HTML:    html,
	}, nil
}

func withTestPrefix(o order.Order, subject string) string {
	if o.Livemode {
		return subject
	}
	return "[PRUEBA] " + subject
}

func renderTemplate(name string, v view) (string, error) {
	var buf bytes.Buffer
	if err := mailTemplates.ExecuteTemplate(&buf, name, v); err != nil {
		return "", err
	}
	return buf.String(), nil
}
