package ordermail_test

import (
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
)

func withInvoice(o order.Order, name string) order.Order {
	o.Invoice = &order.Invoice{
		BusinessName: name,
		RUT:          "77777777-7",
		Activity:     "Venta al por menor de prendas de vestir",
		Address: order.InvoiceAddress{
			Line1: "Av. Providencia 1234, of. 56", Comuna: "Providencia", ComunaCode: "13123", Region: "RM",
		},
	}
	return o
}

// Escenario «Correo al comerciante»: el bloque «Datos de factura» con todos los campos.
func TestRender_CorreoAlComercianteConFactura(t *testing.T) {
	st, o := dispatchFixture()
	o = withInvoice(o, "Comercial Los Aromos SpA")
	_, merchant, err := newMailer().Render(st, o)
	if err != nil || merchant == nil {
		t.Fatalf("render: %v %v", merchant, err)
	}
	for _, want := range []string{
		"Datos de factura",
		"Razón social: Comercial Los Aromos SpA",
		"RUT: 77.777.777-7",
		"Giro: Venta al por menor de prendas de vestir",
		"Dirección: Av. Providencia 1234, of. 56, Providencia",
		"Región: Metropolitana de Santiago",
	} {
		if !strings.Contains(merchant.HTML, want) {
			t.Fatalf("falta %q en:\n%s", want, merchant.HTML)
		}
	}
	assertGolden(t, "merchant_paid_invoice.html", merchant.HTML)
}

// Escenario «Correo al comprador»: una línea con la razón social y el RUT.
func TestRender_CorreoAlCompradorConFactura(t *testing.T) {
	st, o := dispatchFixture()
	o = withInvoice(o, "Comercial Los Aromos SpA")
	buyer, _, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	want := "Pediste factura a nombre de Comercial Los Aromos SpA (RUT 77.777.777-7)."
	if !strings.Contains(buyer.HTML, want) {
		t.Fatalf("falta %q en:\n%s", want, buyer.HTML)
	}
	// El comprador no recibe el bloque completo.
	for _, not := range []string{"Datos de factura", "Giro:", "Av. Providencia 1234"} {
		if strings.Contains(buyer.HTML, not) {
			t.Fatalf("el correo al comprador no debe traer %q", not)
		}
	}
	assertGolden(t, "buyer_paid_invoice.html", buyer.HTML)
}

// Un pedido sin factura no cambia los correos: ni bloque ni línea.
func TestRender_CorreosSinFacturaNoTienenElBloque(t *testing.T) {
	buyer, merchant := renderDispatch(t)
	for name, mail := range map[string]string{"comprador": buyer.HTML, "comerciante": merchant.HTML} {
		for _, not := range []string{"factura", "Factura", "Giro"} {
			if strings.Contains(mail, not) {
				t.Fatalf("%s: aparece %q:\n%s", name, not, mail)
			}
		}
	}
}

// Escenario «Texto con HTML» de los correos (tarea 5.3): todo lo que escribió el comprador se escapa.
func TestRender_LaFacturaSeEscapaEnAmbosCorreos(t *testing.T) {
	st, o := dispatchFixture()
	o = withInvoice(o, `<script>alert(1)</script>`)
	o.Invoice.Activity = `<img src=x onerror=alert(2)>`
	o.Invoice.Address.Line1 = `"><b>calle</b>`
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil || merchant == nil {
		t.Fatalf("render: %v", err)
	}
	for name, html := range map[string]string{"comprador": buyer.HTML, "comerciante": merchant.HTML} {
		for _, raw := range []string{"<script>alert(1)</script>", "<img src=x", "<b>calle</b>"} {
			if strings.Contains(html, raw) {
				t.Fatalf("%s: el texto no se escapó (%q):\n%s", name, raw, html)
			}
		}
		if !strings.Contains(html, "&lt;script&gt;alert(1)&lt;/script&gt;") {
			t.Fatalf("%s: falta la razón social escapada:\n%s", name, html)
		}
	}
	if !strings.Contains(merchant.HTML, "&lt;img src=x onerror=alert(2)&gt;") ||
		!strings.Contains(merchant.HTML, "&#34;&gt;&lt;b&gt;calle&lt;/b&gt;") {
		t.Fatalf("el comerciante no muestra giro y dirección escapados:\n%s", merchant.HTML)
	}
}
