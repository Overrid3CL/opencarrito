package ordermail_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/ordermail"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const (
	appBase = "http://localhost:8080"
	orderID = "6f0c9a2e-7b14-4d3a-8e55-1c2b3a4d5e6f"
)

var update = flag.Bool("update", false, "reescribe los HTML esperados en testdata")

func newMailer() *ordermail.Service {
	return ordermail.New(nil, nil, appBase)
}

func dispatchFixture() (store.Store, order.Order) {
	_, vat := amount.VATIncluded(29970)
	st := store.Store{
		PublicName:        "Poleras Ñuñoa",
		NotificationEmail: "ventas@polerasnunoa.cl",
	}
	o := order.Order{
		ID:       orderID,
		OrgID:    "org-1",
		Livemode: true,
		Number:   12,
		Totals: pricing.Totals{
			Subtotal:      25980,
			ShippingTotal: 3990,
			Total:         29970,
			TaxIncluded:   vat,
		},
		Customer: order.Customer{
			Email: "ana@example.com",
			Name:  "Ana Rojas",
			Phone: "+56912345678",
			RUT:   "12345678-5",
		},
		ShippingMethod: "delivery",
		Address: &order.Address{
			Line1:  "Av. Siempre Viva 742",
			Comuna: "Ñuñoa",
			Region: "RM",
		},
		Items: []pricing.PricedLine{{
			ProductID: "polera-negra",
			Name:      "Polera negra",
			UnitPrice: 12990,
			Quantity:  2,
			Total:     25980,
		}},
	}
	return st, o
}

func renderDispatch(t *testing.T) (*ordermail.Mail, *ordermail.Mail) {
	t.Helper()
	st, o := dispatchFixture()
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if buyer == nil || merchant == nil {
		t.Fatalf("buyer=%v merchant=%v", buyer, merchant)
	}
	return buyer, merchant
}

func TestRender_PedidoConDespacho(t *testing.T) {
	buyer, merchant := renderDispatch(t)
	if buyer.To != "ana@example.com" {
		t.Fatalf("destinatario %q", buyer.To)
	}
	if buyer.Subject != "Recibimos tu pago - Pedido 12 de Poleras Ñuñoa" {
		t.Fatalf("asunto %q", buyer.Subject)
	}
	for _, want := range []string{
		"Polera negra",
		"2",
		"$25.980",
		"$3.990",
		"$29.970",
		"IVA incluido: $4.785",
		"Av. Siempre Viva 742, Ñuñoa",
		"Metropolitana de Santiago",
	} {
		if !strings.Contains(buyer.HTML, want) {
			t.Fatalf("falta %q en:\n%s", want, buyer.HTML)
		}
	}
	assertGolden(t, "buyer_paid_dispatch.html", buyer.HTML)
	assertGolden(t, "merchant_paid_dispatch.html", merchant.HTML)
}

func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("leer %s: %v (go test ./internal/feature/ordermail -update)", path, err)
	}
	if !bytes.Equal(want, []byte(got)) {
		t.Fatalf("%s no coincide byte a byte; regenera con go test ./internal/feature/ordermail -update", name)
	}
}

func TestRender_PedidoConRetiro(t *testing.T) {
	st, o := dispatchFixture()
	o.ShippingMethod = "pickup"
	o.Address = &order.Address{Line1: "Calle Que No Debe Salir 999", Comuna: "Providencia", Region: "RM"}
	st.PickupInstructions = "Lunes a viernes de 10 a 18"
	buyer, _, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buyer.HTML, "Retiro en tienda") || !strings.Contains(buyer.HTML, "Lunes a viernes de 10 a 18") {
		t.Fatalf("retiro incompleto:\n%s", buyer.HTML)
	}
	if strings.Contains(buyer.HTML, "Calle Que No Debe Salir 999") || strings.Contains(buyer.HTML, "Providencia") {
		t.Fatalf("contiene una dirección de despacho:\n%s", buyer.HTML)
	}
}

func TestRender_TiendaConCorreoDeAvisos(t *testing.T) {
	_, merchant := renderDispatch(t)
	if merchant.To != "ventas@polerasnunoa.cl" {
		t.Fatalf("destinatario %q", merchant.To)
	}
	if merchant.Subject != "Nuevo pedido pagado - 12 ($29.970)" {
		t.Fatalf("asunto %q", merchant.Subject)
	}
	for _, want := range []string{
		"Ana Rojas",
		"ana@example.com",
		"&#43;56912345678",
		"/orders/" + orderID,
	} {
		if !strings.Contains(merchant.HTML, want) {
			t.Fatalf("falta %q en:\n%s", want, merchant.HTML)
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(panelHref(t, merchant.HTML)), "/orders/"+orderID) {
		t.Fatalf("el enlace no termina en /orders/%s:\n%s", orderID, merchant.HTML)
	}
}

func panelHref(t *testing.T, html string) string {
	t.Helper()
	const mark = `href="`
	i := strings.Index(html, mark)
	if i < 0 {
		t.Fatalf("sin enlace:\n%s", html)
	}
	rest := html[i+len(mark):]
	j := strings.Index(rest, `"`)
	if j < 0 {
		t.Fatal("href sin cierre")
	}
	return rest[:j]
}

func TestRender_TiendaSinCorreoDeAvisos(t *testing.T) {
	st, o := dispatchFixture()
	st.NotificationEmail = "  "
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if merchant != nil {
		t.Fatalf("hay correo de comerciante: %+v", merchant)
	}
	if buyer == nil || buyer.To != o.Customer.Email {
		t.Fatalf("falta el mensaje del comprador: %+v", buyer)
	}
}

func TestRender_PedidoDePrueba(t *testing.T) {
	st, o := dispatchFixture()
	o.Livemode = false
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []*ordermail.Mail{buyer, merchant} {
		if !strings.HasPrefix(m.Subject, "[PRUEBA] ") {
			t.Fatalf("asunto %q", m.Subject)
		}
		if !strings.Contains(m.HTML, "Este es un pedido de prueba") {
			t.Fatalf("sin aviso de prueba:\n%s", m.HTML)
		}
	}
}

func TestRender_NombreConHTML(t *testing.T) {
	st, o := dispatchFixture()
	o.Customer.Name = "<script>alert(1)</script>"
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []*ordermail.Mail{buyer, merchant} {
		if !strings.Contains(m.HTML, "&lt;script&gt;") {
			t.Fatalf("no escapó el nombre:\n%s", m.HTML)
		}
		if strings.Contains(m.HTML, "<script") {
			t.Fatalf("el cuerpo contiene <script:\n%s", m.HTML)
		}
	}
}

func TestRender_SinRecursosExternosNiToken(t *testing.T) {
	token, _, err := order.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	buyer, merchant := renderDispatch(t)
	for _, m := range []*ordermail.Mail{buyer, merchant} {
		lower := strings.ToLower(m.HTML)
		for _, bad := range []string{"<img", "<link", "<script", token} {
			if strings.Contains(lower, strings.ToLower(bad)) || strings.Contains(m.HTML, bad) {
				t.Fatalf("el cuerpo contiene %q:\n%s", bad, m.HTML)
			}
		}
	}
}

func TestRender_CamposOpcionalesVacios(t *testing.T) {
	st, o := dispatchFixture()
	o.Customer.Phone = ""
	o.Customer.RUT = ""
	o.Address.Line2 = ""
	st.PickupInstructions = ""
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if buyer == nil || merchant == nil || buyer.HTML == "" || merchant.HTML == "" {
		t.Fatal("un campo opcional vacío impidió el correo")
	}
	if strings.Contains(buyer.HTML, "<no value>") || strings.Contains(merchant.HTML, "<no value>") {
		t.Fatal("la plantilla imprimió un valor vacío")
	}
}

func TestRender_NombresDe120Caracteres(t *testing.T) {
	st, o := dispatchFixture()
	long := strings.Repeat("Ñ", 120)
	st.PublicName = long
	o.Customer.Name = long
	o.Items[0].Name = long
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buyer.Subject, long) || !strings.Contains(buyer.HTML, long) {
		t.Fatal("el nombre largo no sobrevivió el correo del comprador")
	}
	if merchant == nil || !strings.Contains(merchant.HTML, long) {
		t.Fatal("el nombre largo no sobrevivió el correo del comerciante")
	}
}

func optionsFixture(value string) (store.Store, order.Order) {
	st, o := dispatchFixture()
	o.Items[0].ProductID = "poleron-gris"
	o.Items[0].Name = "Polerón gris"
	o.Items[0].Options = []pricing.ChosenOption{
		{Name: "Talla", Value: value, PriceDelta: 2000},
		{Name: "Estampado", Value: "Con estampado", PriceDelta: 3000},
	}
	return st, o
}

// Escenario «Correos»: ambos correos muestran lo elegido bajo la línea.
func TestRender_CorreosMuestranLoElegido(t *testing.T) {
	st, o := optionsFixture("XL")
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	for name, html := range map[string]string{"comprador": buyer.HTML, "comerciante": merchant.HTML} {
		if !strings.Contains(html, "Talla: XL · Estampado: Con estampado") {
			t.Fatalf("correo al %s sin lo elegido:\n%s", name, html)
		}
	}
}

// Escenario «Nombre con HTML»: el valor se muestra tal cual, sin interpretarse.
func TestRender_OpcionesConHTMLVanEscapadas(t *testing.T) {
	st, o := optionsFixture("<b>XL</b>")
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	for name, html := range map[string]string{"comprador": buyer.HTML, "comerciante": merchant.HTML} {
		if strings.Contains(html, "<b>XL</b>") {
			t.Fatalf("correo al %s dejó HTML sin escapar:\n%s", name, html)
		}
		if !strings.Contains(html, "Talla: &lt;b&gt;XL&lt;/b&gt; · Estampado: Con estampado") {
			t.Fatalf("correo al %s sin el valor escapado:\n%s", name, html)
		}
	}
}

func TestRender_SinOpcionesNoAgregaNada(t *testing.T) {
	buyer, _ := renderDispatch(t)
	if strings.Contains(buyer.HTML, "<br><span") {
		t.Fatalf("una línea sin opciones no lleva el bloque de opciones:\n%s", buyer.HTML)
	}
}
