package ordermail_test

import (
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/ordermail"
)

func TestCorreoDePedidoDespachado_AvisoConSeguimiento(t *testing.T) {
	st, o := dispatchFixture()
	st.PublicName = "Tienda Demo"
	o.Number = 12
	o.TrackingCarrier = "Starken"
	o.TrackingNumber = "123456"
	o.TrackingURL = "https://www.starken.cl/seguimiento?codigo=123456"
	mail, err := newMailer().RenderFulfilled(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if mail.Subject != "Tu pedido 12 de Tienda Demo va en camino" {
		t.Fatalf("asunto %q", mail.Subject)
	}
	if !strings.Contains(mail.HTML, "123456") {
		t.Fatalf("sin número:\n%s", mail.HTML)
	}
	assertGolden(t, "buyer_fulfilled_tracking.html", mail.HTML)
}

func TestCorreoDePedidoCancelado_PedidoSinPagarConMotivo(t *testing.T) {
	st, o := dispatchFixture()
	st.PublicName = "Tienda Demo"
	o.Number = 12
	o.CancelReason = "Sin stock"
	mail, err := newMailer().RenderCancelled(st, o, false)
	if err != nil {
		t.Fatal(err)
	}
	if mail.Subject != "Cancelamos tu pedido 12 de Tienda Demo" {
		t.Fatalf("asunto %q", mail.Subject)
	}
	if !strings.Contains(mail.HTML, "Sin stock") {
		t.Fatalf("sin motivo:\n%s", mail.HTML)
	}
	if strings.Contains(mail.HTML, "devolución") {
		t.Fatalf("menciona devolución:\n%s", mail.HTML)
	}
	assertGolden(t, "buyer_cancelled_unpaid.html", mail.HTML)
}

func TestCorreoDePedidoCancelado_PedidoPagado(t *testing.T) {
	st, o := dispatchFixture()
	st.PublicName = "Tienda Demo"
	mail, err := newMailer().RenderCancelled(st, o, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(mail.HTML, "se pondrá en contacto contigo por la devolución") {
		t.Fatalf("sin frase de devolución:\n%s", mail.HTML)
	}
	assertGolden(t, "buyer_cancelled_paid.html", mail.HTML)
}

func TestReglasComunesDeLosCorreosNuevos_MotivoConHTML(t *testing.T) {
	st, o := dispatchFixture()
	o.CancelReason = "<script>alert(1)</script>"
	mail, err := newMailer().RenderCancelled(st, o, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(mail.HTML, "&lt;script&gt;") || strings.Contains(mail.HTML, "<script") {
		t.Fatalf("no escapó el motivo:\n%s", mail.HTML)
	}
}

func TestReglasComunesDeLosCorreosNuevos_PedidoDePrueba(t *testing.T) {
	st, o := dispatchFixture()
	o.Livemode = false
	mail, err := newMailer().RenderFulfilled(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(mail.Subject, "[PRUEBA] ") {
		t.Fatalf("asunto %q", mail.Subject)
	}
}

func TestReglasComunesDeLosCorreosNuevos_SinRecursosExternosNiToken(t *testing.T) {
	token, _, err := order.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	st, o := dispatchFixture()
	o.TrackingURL = "https://www.starken.cl/seguimiento?codigo=123456"
	fulfilled, err := newMailer().RenderFulfilled(st, o)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := newMailer().RenderCancelled(st, o, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []*ordermail.Mail{fulfilled, cancelled} {
		lower := strings.ToLower(m.HTML)
		for _, bad := range []string{"<img", "<link", "<script", token} {
			if strings.Contains(lower, strings.ToLower(bad)) || strings.Contains(m.HTML, bad) {
				t.Fatalf("contiene %q:\n%s", bad, m.HTML)
			}
		}
	}
}
