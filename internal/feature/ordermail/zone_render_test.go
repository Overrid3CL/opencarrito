package ordermail_test

import (
	"strings"
	"testing"
)

// Escenario «Detalle en el panel» de specs/despacho-por-zona, parte del correo
// al comerciante: la zona y el peso van junto al envío cuando hay zona.
func TestRender_CorreoAlComercianteConZonaYPeso(t *testing.T) {
	st, o := dispatchFixture()
	o.ShippingZoneName = "Santiago"
	o.ShippingWeightGrams = 500
	buyer, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(merchant.HTML, "Zona Santiago · 500 g") {
		t.Fatalf("falta la zona en el correo al comerciante:\n%s", merchant.HTML)
	}
	ship, zone := strings.Index(merchant.HTML, "Envío"), strings.Index(merchant.HTML, "Zona Santiago")
	if !(ship >= 0 && ship < zone) {
		t.Fatalf("la zona no va después del envío (%d %d)", ship, zone)
	}
	if strings.Contains(buyer.HTML, "Zona Santiago") {
		t.Fatal("el correo al comprador no lleva la zona")
	}
}

func TestRender_CorreoAlComercianteSinZonaNoLaMuestra(t *testing.T) {
	st, o := dispatchFixture()
	o.ShippingWeightGrams = 500 // costo fijo: hay peso pero no zona
	_, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(merchant.HTML, "Zona ") {
		t.Fatalf("aparece la zona con costo fijo:\n%s", merchant.HTML)
	}
	// Sin zona el correo es el de siempre, byte a byte.
	assertGolden(t, "merchant_paid_dispatch.html", merchant.HTML)
}

func TestRender_ElNombreDeLaZonaSeEscapa(t *testing.T) {
	st, o := dispatchFixture()
	o.ShippingZoneName = `<b>X</b>`
	o.ShippingWeightGrams = 100
	_, merchant, err := newMailer().Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(merchant.HTML, "<b>X</b>") || !strings.Contains(merchant.HTML, "&lt;b&gt;X&lt;/b&gt;") {
		t.Fatalf("el nombre no se escapó:\n%s", merchant.HTML)
	}
}

func TestRender_PesoLegible(t *testing.T) {
	for grams, want := range map[int64]string{
		0: "0 g", 500: "500 g", 999: "999 g", 1000: "1 kg", 1250: "1,25 kg", 1500: "1,5 kg", 12345: "12,345 kg",
	} {
		st, o := dispatchFixture()
		o.ShippingZoneName = "Z"
		o.ShippingWeightGrams = grams
		_, merchant, err := newMailer().Render(st, o)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(merchant.HTML, "Zona Z · "+want) {
			t.Errorf("%d g: esperaba %q", grams, want)
		}
	}
}

// El bloque de zona y el de factura conviven en el correo al comerciante.
func TestRender_CorreoAlComercianteConZonaYFactura(t *testing.T) {
	st, o := dispatchFixture()
	o.ShippingZoneName = "Santiago"
	o.ShippingWeightGrams = 500
	o = withInvoice(o, "Comercial Los Aromos SpA")
	_, merchant, err := newMailer().Render(st, o)
	if err != nil || merchant == nil {
		t.Fatalf("render: %v %v", merchant, err)
	}
	for _, want := range []string{"Zona Santiago · 500 g", "Datos de factura", "Razón social: Comercial Los Aromos SpA"} {
		if !strings.Contains(merchant.HTML, want) {
			t.Fatalf("falta %q en:\n%s", want, merchant.HTML)
		}
	}
}
