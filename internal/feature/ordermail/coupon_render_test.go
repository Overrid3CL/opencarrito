package ordermail_test

import (
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

// couponFixture es el pedido de dispatchFixture con VERANO10: 25980 − 2598 + 3990 = 27372.
func renderWithCoupon(t *testing.T) (buyer, merchant string) {
	t.Helper()
	st, o := dispatchFixture()
	_, vat := amount.VATIncluded(27372)
	o.Totals.DiscountTotal = 2598
	o.Totals.Total = 27372
	o.Totals.TaxIncluded = vat
	o.CouponCode = "VERANO10"
	b, m, err := newMailer().Render(st, o)
	if err != nil || b == nil || m == nil {
		t.Fatalf("render: %v %v %v", b, m, err)
	}
	return b.HTML, m.HTML
}

// Escenario «Correos» de specs/cupones: los dos correos muestran la fila y el total con descuento.
func TestRender_CorreosConDescuento(t *testing.T) {
	buyer, merchant := renderWithCoupon(t)
	for name, html := range map[string]string{"comprador": buyer, "comerciante": merchant} {
		for _, want := range []string{"Descuento (VERANO10)", "−$2.598", "$27.372"} {
			if !strings.Contains(html, want) {
				t.Fatalf("%s: falta %q en:\n%s", name, want, html)
			}
		}
		// Entre el subtotal y el envío.
		sub, desc, ship := strings.Index(html, "Subtotal"), strings.Index(html, "Descuento ("), strings.Index(html, "Envío")
		if !(sub < desc && desc < ship) {
			t.Fatalf("%s: la fila no está entre el subtotal y el envío (%d %d %d)", name, sub, desc, ship)
		}
	}
	assertGolden(t, "buyer_paid_coupon.html", buyer)
	assertGolden(t, "merchant_paid_coupon.html", merchant)
}

func TestRender_CorreosSinDescuentoNoTienenLaFila(t *testing.T) {
	buyer, merchant := renderDispatch(t)
	for name, mail := range map[string]string{"comprador": buyer.HTML, "comerciante": merchant.HTML} {
		if strings.Contains(mail, "Descuento") {
			t.Fatalf("%s: aparece la fila Descuento:\n%s", name, mail)
		}
	}
}

func TestRender_ElCodigoDelCuponSeEscapa(t *testing.T) {
	st, o := dispatchFixture()
	o.Totals.DiscountTotal = 100
	o.Totals.Total = 29870
	o.CouponCode = `<b>X</b>`
	b, _, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.HTML, "<b>X</b>") || !strings.Contains(b.HTML, "&lt;b&gt;X&lt;/b&gt;") {
		t.Fatalf("el código no se escapó:\n%s", b.HTML)
	}
}
