package order_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// invoiceJSON es el objeto `invoice` del escenario «Pedido con factura» de las specs.
const invoiceJSON = `{
  "business_name": "Comercial Los Aromos SpA",
  "rut": "77.777.777-7",
  "activity": "Venta al por menor de prendas de vestir",
  "address": {"line1": "Av. Providencia 1234, of. 56", "comuna": "providencia", "region": "RM"}
}`

// bodyWithInvoice agrega `invoice` al pedido de ejemplo. Un invoice vacío deja el pedido sin factura.
func bodyWithInvoice(invoice string) string {
	if invoice == "" {
		return orderBody
	}
	return strings.Replace(orderBody, `"expected_total": 29970`, `"expected_total": 29970, "invoice": `+invoice, 1)
}

func (f fixture) enableInvoice(t *testing.T, on bool) {
	t.Helper()
	ctx, sc := f.owner()
	if _, err := f.stores.Update(ctx, sc, store.UpdateInput{
		PublicName: "Poleras Ñuñoa", DeliveryEnabled: true, ShippingFlatCost: "3990", PickupEnabled: false, InvoiceEnabled: on,
	}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) postOrder(body string) (code int, raw []byte) {
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	return rec.Code, rec.Body.Bytes()
}

// Escenario «Pedido con factura».
func TestDatosDeFactura_PedidoConFactura(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	code, raw := f.postOrder(bodyWithInvoice(invoiceJSON))
	if code != http.StatusCreated {
		t.Fatalf("status %d body %s", code, raw)
	}
	var stored string
	if err := f.db.QueryRow(`SELECT invoice::text FROM orders WHERE org_id = $1`, f.orgID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	var got order.Invoice
	if err := json.Unmarshal([]byte(stored), &got); err != nil {
		t.Fatal(err)
	}
	want := order.Invoice{
		BusinessName: "Comercial Los Aromos SpA",
		RUT:          "77777777-7",
		Activity:     "Venta al por menor de prendas de vestir",
		Address: order.InvoiceAddress{
			Line1: "Av. Providencia 1234, of. 56", Comuna: "Providencia", ComunaCode: "13123", Region: "RM",
		},
	}
	if got != want {
		t.Fatalf("guardado %+v, quiero %+v", got, want)
	}
	// Y se lee de vuelta por el servicio.
	var id string
	if err := f.db.QueryRow(`SELECT id FROM orders WHERE org_id = $1`, f.orgID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	read, err := f.svc.GetByID(t.Context(), f.orgID, id)
	if err != nil {
		t.Fatal(err)
	}
	if read.Invoice == nil || *read.Invoice != want {
		t.Fatalf("leído %+v", read.Invoice)
	}
}

// Escenario «Pedido sin factura».
func TestDatosDeFactura_PedidoSinFactura(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	for name, body := range map[string]string{
		"ausente": bodyWithInvoice(""),
		"null":    bodyWithInvoice("null"),
	} {
		code, raw := f.postOrder(body)
		if code != http.StatusCreated {
			t.Fatalf("%s: status %d body %s", name, code, raw)
		}
	}
	var withInvoice int
	if err := f.db.QueryRow(`SELECT count(*) FROM orders WHERE org_id = $1 AND invoice IS NOT NULL`, f.orgID).Scan(&withInvoice); err != nil {
		t.Fatal(err)
	}
	if withInvoice != 0 {
		t.Fatalf("%d pedidos con factura, quiero 0", withInvoice)
	}
}

// Escenario «Mismo total» (tarea 2.6): la factura no toca la calculadora.
func TestDatosDeFactura_MismoTotal(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	totals := func(body string) string {
		code, raw := f.postOrder(body)
		if code != http.StatusCreated {
			t.Fatalf("status %d body %s", code, raw)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		out := map[string]any{}
		for _, k := range []string{"subtotal", "discount_total", "shipping_total", "total", "tax_included"} {
			out[k] = got[k]
		}
		b, _ := json.Marshal(out)
		return string(b)
	}
	without, with := totals(bodyWithInvoice("")), totals(bodyWithInvoice(invoiceJSON))
	if without != with {
		t.Fatalf("sin factura %s, con factura %s", without, with)
	}
	// La misma regla a nivel de servicio: el mismo carrito con y sin Invoice.
	in := input("polera-negra", 2, "delivery", 29970)
	plain, _, err := f.svc.Create(t.Context(), f.principal(false), in)
	if err != nil {
		t.Fatal(err)
	}
	in.Invoice = &order.Invoice{BusinessName: "X", RUT: "77777777-7", Activity: "Y",
		Address: order.InvoiceAddress{Line1: "Z", Comuna: "Providencia", ComunaCode: "13123", Region: "RM"}}
	invoiced, _, err := f.svc.Create(t.Context(), f.principal(false), in)
	if err != nil {
		t.Fatal(err)
	}
	if plain.Totals != invoiced.Totals {
		t.Fatalf("totales %+v y %+v", plain.Totals, invoiced.Totals)
	}
}

// Escenario «La respuesta pública no expone los datos» (tarea 2.7).
func TestDatosDeFactura_LaRespuestaPublicaNoExponeLosDatos(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	code, raw := f.postOrder(bodyWithInvoice(invoiceJSON))
	if code != http.StatusCreated {
		t.Fatalf("status %d body %s", code, raw)
	}
	var created struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatal(err)
	}
	get := do(f.router(100), http.MethodGet, publicapi.Prefix+"/orders/"+created.Token, f.testKey, "")
	if get.Code != http.StatusOK {
		t.Fatalf("consulta %d %s", get.Code, get.Body.String())
	}
	for name, body := range map[string]string{"creación": string(raw), "consulta": get.Body.String()} {
		for _, secret := range []string{"Los Aromos", "77777777", "77.777.777", "prendas de vestir", "Av. Providencia", "business_name", "invoice"} {
			if strings.Contains(body, secret) {
				t.Fatalf("%s: la respuesta pública contiene %q: %s", name, secret, body)
			}
		}
	}
}

func invoiceFields(t *testing.T, f fixture, invoice string) (int, map[string]string) {
	t.Helper()
	code, raw := f.postOrder(bodyWithInvoice(invoice))
	if code == http.StatusCreated {
		return code, nil
	}
	return code, fieldsOf(t, raw)
}

// Escenario «RUT inválido».
func TestValidacionDeFactura_RutInvalido(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	code, fields := invoiceFields(t, f, strings.Replace(invoiceJSON, "77.777.777-7", "77.777.777-8", 1))
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", code)
	}
	if _, ok := fields["invoice.rut"]; !ok || len(fields) != 1 {
		t.Fatalf("campos %v", fields)
	}
	assertNoOrders(t, f)
}

// Escenario «Campos vacíos».
func TestValidacionDeFactura_CamposVacios(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	body := `{"business_name": "  ", "rut": "77.777.777-7", "activity": "",
	  "address": {"line1": "Av. Providencia 1234", "comuna": "Providencia", "region": "RM"}}`
	code, fields := invoiceFields(t, f, body)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", code)
	}
	_, a := fields["invoice.business_name"]
	_, b := fields["invoice.activity"]
	if !a || !b || len(fields) != 2 {
		t.Fatalf("campos %v", fields)
	}
	assertNoOrders(t, f)
}

func TestValidacionDeFactura_LargosYDireccion(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	body := `{"business_name": "` + strings.Repeat("a", 201) + `", "rut": "", "activity": "` + strings.Repeat("b", 101) + `",
	  "address": {"line1": "` + strings.Repeat("c", 201) + `", "comuna": "Providencia", "region": "XX"}}`
	code, fields := invoiceFields(t, f, body)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", code)
	}
	for _, key := range []string{
		"invoice.business_name", "invoice.rut", "invoice.activity", "invoice.address.line1", "invoice.address.region",
	} {
		if _, ok := fields[key]; !ok {
			t.Fatalf("falta %s en %v", key, fields)
		}
	}
	// Con la región inválida no hay contra qué comparar la comuna.
	if _, ok := fields["invoice.address.comuna"]; ok {
		t.Fatalf("no debe reportar la comuna sin región válida: %v", fields)
	}
	// Justo en el límite se acepta.
	ok := `{"business_name": "` + strings.Repeat("a", 200) + `", "rut": "77777777-7", "activity": "` + strings.Repeat("b", 100) + `",
	  "address": {"line1": "` + strings.Repeat("c", 200) + `", "comuna": "Providencia", "region": "RM"}}`
	if code, _ := invoiceFields(t, f, ok); code != http.StatusCreated {
		t.Fatalf("límite: status %d", code)
	}
}

// Escenario «Comuna de otra región».
func TestValidacionDeFactura_ComunaDeOtraRegion(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	code, fields := invoiceFields(t, f, strings.Replace(invoiceJSON, `"comuna": "providencia"`, `"comuna": "Arica"`, 1))
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", code)
	}
	if msg := fields["invoice.address.comuna"]; msg != "La comuna no pertenece a la región." || len(fields) != 1 {
		t.Fatalf("campos %v", fields)
	}
	assertNoOrders(t, f)
}

// Escenario «Campo desconocido».
func TestValidacionDeFactura_CampoDesconocido(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	for name, body := range map[string]string{
		"en invoice":          strings.Replace(invoiceJSON, `"activity"`, `"extra": 1, "activity"`, 1),
		"en invoice.address":  strings.Replace(invoiceJSON, `"region": "RM"`, `"region": "RM", "line2": "x"`, 1),
		"comuna_code enviado": strings.Replace(invoiceJSON, `"region": "RM"`, `"region": "RM", "comuna_code": "13123"`, 1),
	} {
		code, raw := f.postOrder(bodyWithInvoice(body))
		if code != http.StatusUnprocessableEntity || !strings.Contains(string(raw), "validation_failed") {
			t.Fatalf("%s: status %d body %s", name, code, raw)
		}
	}
	assertNoOrders(t, f)
}

// Escenario «La tienda no ofrece factura».
func TestValidacionDeFactura_LaTiendaNoOfreceFactura(t *testing.T) {
	f := newFixture(t) // por defecto la tienda no ofrece factura
	code, fields := invoiceFields(t, f, invoiceJSON)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", code)
	}
	if msg := fields["invoice"]; msg != "La tienda no ofrece factura." || len(fields) != 1 {
		t.Fatalf("campos %v", fields)
	}
	assertNoOrders(t, f)

	// Sin invoice el pedido se crea igual.
	if code, _ := invoiceFields(t, f, ""); code != http.StatusCreated {
		t.Fatalf("sin invoice: status %d", code)
	}
}

// La comprobación de formato va antes que la de la tienda: un RUT malo se dice aunque la tienda no ofrezca factura.
func TestValidacionDeFactura_ElFormatoVaAntesQueLaTienda(t *testing.T) {
	f := newFixture(t)
	code, fields := invoiceFields(t, f, strings.Replace(invoiceJSON, "77.777.777-7", "1", 1))
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", code)
	}
	if _, ok := fields["invoice.rut"]; !ok {
		t.Fatalf("campos %v", fields)
	}
	if _, ok := fields["invoice"]; ok {
		t.Fatalf("el formato debía fallar antes que la tienda: %v", fields)
	}
}

func TestValidacionDeFactura_LaCotizacionNoRecibeInvoice(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	body := `{"items": [{"id": "polera-negra", "quantity": 2}], "shipping": {"method": "delivery"}, "invoice": ` + invoiceJSON + `}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

// Escenario «Registros» (tarea 2.8): ni la creación fallida ni la correcta escriben los datos en el log.
func TestPrivacidadDeFactura_LosRegistrosNoLlevanLosDatos(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	// Una creación fallida (RUT inválido, total distinto, tienda sin factura) y una correcta.
	bad := strings.Replace(invoiceJSON, "77.777.777-7", "77.777.777-8", 1)
	if code, _ := f.postOrder(bodyWithInvoice(bad)); code != http.StatusUnprocessableEntity {
		t.Fatalf("rut inválido: %d", code)
	}
	changed := strings.Replace(bodyWithInvoice(invoiceJSON), `"expected_total": 29970`, `"expected_total": 1`, 1)
	if code, _ := f.postOrder(changed); code != http.StatusConflict {
		t.Fatalf("total distinto: %d", code)
	}
	f.enableInvoice(t, false)
	if code, _ := f.postOrder(bodyWithInvoice(invoiceJSON)); code != http.StatusUnprocessableEntity {
		t.Fatalf("tienda sin factura: %d", code)
	}
	f.enableInvoice(t, true)
	if code, raw := f.postOrder(bodyWithInvoice(invoiceJSON)); code != http.StatusCreated {
		t.Fatalf("correcta: %d %s", code, raw)
	}

	log := buf.String()
	for _, secret := range []string{"Los Aromos", "77777777", "77.777.777", "prendas de vestir", "Av. Providencia", "business_name"} {
		if strings.Contains(log, secret) {
			t.Fatalf("el registro contiene %q:\n%s", secret, log)
		}
	}
}

// Escenarios «Detalle» y «Pedido sin factura» del panel.
func TestPanelFactura_DetalleConYSinFactura(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	in := input("polera-negra", 2, "delivery", 29970)
	in.Invoice = &order.Invoice{
		BusinessName: "Comercial Los Aromos SpA", RUT: "77777777-7", Activity: "Venta al por menor de prendas de vestir",
		Address: order.InvoiceAddress{Line1: "Av. Providencia 1234, of. 56", Comuna: "Providencia", ComunaCode: "13123", Region: "RM"},
	}
	with, _, err := f.svc.Create(t.Context(), f.principal(false), in)
	if err != nil {
		t.Fatal(err)
	}
	in.Invoice = nil
	without, _, err := f.svc.Create(t.Context(), f.principal(false), in)
	if err != nil {
		t.Fatal(err)
	}
	h := ordersRouter(f, orgctx.RoleMember, nil)

	rec := serve(h, http.MethodGet, "/orders/"+with.ID, f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	inv, _ := decodeProps(t, rec)["order"].(map[string]any)["invoice"].(map[string]any)
	if inv == nil {
		t.Fatalf("el detalle no trae invoice: %s", rec.Body.String())
	}
	want := map[string]any{
		"businessName": "Comercial Los Aromos SpA", "rut": "77777777-7",
		"activity": "Venta al por menor de prendas de vestir", "line1": "Av. Providencia 1234, of. 56",
		"comuna": "Providencia", "region": "RM", "regionName": "Metropolitana de Santiago",
	}
	for k, v := range want {
		if inv[k] != v {
			t.Fatalf("invoice[%s] = %v, quiero %v (%v)", k, inv[k], v, inv)
		}
	}

	rec = serve(h, http.MethodGet, "/orders/"+without.ID, f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if got := decodeProps(t, rec)["order"].(map[string]any)["invoice"]; got != nil {
		t.Fatalf("un pedido sin factura trae invoice: %v", got)
	}
}

// Escenario «Filtro»: tres pedidos, uno con factura; el filtro se combina con los demás.
func TestPanelFactura_FiltroConFactura(t *testing.T) {
	f := newFixture(t)
	f.enableInvoice(t, true)
	mk := func(withInvoice bool) order.Order {
		in := input("polera-negra", 1, "delivery", 16980)
		if withInvoice {
			in.Invoice = &order.Invoice{BusinessName: "Aromos", RUT: "77777777-7", Activity: "Venta",
				Address: order.InvoiceAddress{Line1: "Calle 1", Comuna: "Providencia", ComunaCode: "13123", Region: "RM"}}
		}
		o, _, err := f.svc.Create(t.Context(), f.principal(true), in)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	mk(false)
	invoiced := mk(true)
	mk(false)
	// Uno de prueba con factura no debe aparecer en la lista real.
	in := input("polera-negra", 1, "delivery", 16980)
	in.Invoice = &order.Invoice{BusinessName: "Prueba", RUT: "77777777-7", Activity: "Venta",
		Address: order.InvoiceAddress{Line1: "Calle 1", Comuna: "Providencia", ComunaCode: "13123", Region: "RM"}}
	if _, _, err := f.svc.Create(t.Context(), f.principal(false), in); err != nil {
		t.Fatal(err)
	}

	h := ordersRouter(f, orgctx.RoleMember, nil)
	rec := serve(h, http.MethodGet, "/orders", f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if rows := decodeProps(t, rec)["orders"].([]any); len(rows) != 3 {
		t.Fatalf("sin filtro: %d filas", len(rows))
	}

	rec = serve(h, http.MethodGet, "/orders?invoice=1", f.orgID)
	props := decodeProps(t, rec)
	rows := props["orders"].([]any)
	if len(rows) != 1 {
		t.Fatalf("con factura: %d filas: %s", len(rows), rec.Body.String())
	}
	row := rows[0].(map[string]any)
	if row["id"] != invoiced.ID || row["hasInvoice"] != true {
		t.Fatalf("fila %v", row)
	}
	if props["filters"].(map[string]any)["invoice"] != true {
		t.Fatalf("filters = %v", props["filters"])
	}
	if pag := props["pagination"].(map[string]any); pag["total"] != float64(1) {
		t.Fatalf("paginación %v", pag)
	}

	// Combinado con otro filtro: el pedido con factura sigue pendiente, así que «pagado» deja la lista vacía.
	rec = serve(h, http.MethodGet, "/orders?invoice=1&status=paid", f.orgID)
	if rows := decodeProps(t, rec)["orders"].([]any); len(rows) != 0 {
		t.Fatalf("con factura y pagado: %d filas", len(rows))
	}
	rec = serve(h, http.MethodGet, "/orders?invoice=1&status=pending_payment", f.orgID)
	if rows := decodeProps(t, rec)["orders"].([]any); len(rows) != 1 {
		t.Fatalf("con factura y pendiente: %d filas", len(rows))
	}
	// Las filas sin factura marcan hasInvoice en falso.
	rec = serve(h, http.MethodGet, "/orders", f.orgID)
	n := 0
	for _, r := range decodeProps(t, rec)["orders"].([]any) {
		if r.(map[string]any)["hasInvoice"] == true {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d filas con la marca, quiero 1", n)
	}
	// Búsqueda por texto combinada: el pedido de factura existe pero no coincide con otro cliente.
	rows2, total, err := f.svc.List(t.Context(), f.orgID, order.ListFilter{Livemode: true, Invoice: true, Query: "nadie@example.com"})
	if err != nil || total != 0 || len(rows2) != 0 {
		t.Fatalf("filtro combinado con búsqueda: %v %d %v", err, total, rows2)
	}
}

// Escenario «Otra organización»: el detalle de un pedido con factura de A responde 404 para B.
func TestPanelFactura_OtraOrganizacion(t *testing.T) {
	a := newFixture(t)
	b := newFixture(t)
	a.enableInvoice(t, true)
	in := input("polera-negra", 2, "delivery", 29970)
	in.Invoice = &order.Invoice{BusinessName: "Secreta SpA", RUT: "77777777-7", Activity: "Venta",
		Address: order.InvoiceAddress{Line1: "Calle 1", Comuna: "Providencia", ComunaCode: "13123", Region: "RM"}}
	o, _, err := a.svc.Create(t.Context(), a.principal(true), in)
	if err != nil {
		t.Fatal(err)
	}
	rec := serve(ordersRouter(b, orgctx.RoleMember, nil), http.MethodGet, "/orders/"+o.ID, b.orgID)
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "Secreta") {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	// Ni el listado de B ni el filtro de factura muestran el pedido de A.
	rec = serve(ordersRouter(b, orgctx.RoleMember, nil), http.MethodGet, "/orders?invoice=1", b.orgID)
	if strings.Contains(rec.Body.String(), o.ID) || strings.Contains(rec.Body.String(), "Secreta") {
		t.Fatalf("la lista de B muestra el pedido de A: %s", rec.Body.String())
	}
	rows, total, err := b.svc.List(t.Context(), b.orgID, order.ListFilter{Livemode: true, Invoice: true})
	if err != nil || total != 0 || len(rows) != 0 {
		t.Fatalf("lista de B: %v %d %v", err, total, rows)
	}
}
