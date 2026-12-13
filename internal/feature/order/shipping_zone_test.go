package order_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
)

// zoneFixture es el fixture de pedidos con la lectura de zonas conectada y la
// tienda en modo por zonas. Las zonas son las del diseño: Santiago (toda la RM:
// $2.990 hasta 1000 g y $4.990 hasta 5000 g), Providencia (solo esa comuna:
// $1.990 hasta 5000 g) y Regiones (Valparaíso: $4.990 hasta 1000 g y $9.990
// sin límite). polera-negra pesa 250 g.
type zoneFixture struct {
	fixture
	zones *shipping.Service
}

func newZoneFixture(t *testing.T) zoneFixture {
	t.Helper()
	f := newFixture(t)
	zones := shipping.NewService(shipping.NewPostgresRepository(f.db), f.stores)
	f.svc.SetZones(zones)
	zf := zoneFixture{fixture: f, zones: zones}
	zf.setProducts(t, 250)
	zf.addZone(t, "Santiago", []string{"RM"}, nil, [][2]string{{"1000", "2990"}, {"5000", "4990"}})
	zf.addZone(t, "Providencia", nil, []string{"13123"}, [][2]string{{"5000", "1990"}})
	zf.addZone(t, "Regiones", []string{"VS"}, nil, [][2]string{{"1000", "4990"}, {"", "9990"}})
	zf.setMode(t, store.ShippingModeZones)
	return zf
}

func (f zoneFixture) setProducts(t *testing.T, negraGrams int) {
	t.Helper()
	n := negra()
	n.WeightGrams = negraGrams
	f.sync(t, n, blanca(), catalog.Product{ID: "pesada", Name: "Pesada", Price: 50000, WeightGrams: 10000})
}

func (f zoneFixture) addZone(t *testing.T, name string, regions, comunas []string, rates [][2]string) {
	t.Helper()
	ctx, sc := f.owner()
	in := shipping.Input{Name: name, Regions: regions, Comunas: comunas}
	for _, r := range rates {
		in.Rates = append(in.Rates, shipping.RateInput{MaxWeightGrams: r[0], Price: r[1]})
	}
	if _, err := f.zones.Create(ctx, sc, in); err != nil {
		t.Fatalf("crear zona %s: %v", name, err)
	}
}

func (f zoneFixture) setMode(t *testing.T, mode string) {
	t.Helper()
	ctx, sc := f.owner()
	if err := f.zones.SetMode(ctx, sc, mode); err != nil {
		t.Fatal(err)
	}
}

func quoteTo(items, method, region, comuna string) string {
	addr := ""
	if region != "" {
		addr = `, "address": {"region": "` + region + `", "comuna": "` + comuna + `"}`
	}
	return `{"items": ` + items + `, "shipping": {"method": "` + method + `"` + addr + `}}`
}

func (f zoneFixture) quote(body string) *httptest.ResponseRecorder {
	return do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, body)
}

type quoteTotals struct {
	ShippingTotal int64 `json:"shipping_total"`
	Total         int64 `json:"total"`
	TaxIncluded   int64 `json:"tax_included"`
}

func totalsOf(t *testing.T, rec *httptest.ResponseRecorder) quoteTotals {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var out quoteTotals
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func reasonOf(t *testing.T, rec *httptest.ResponseRecorder) (code, reason string) {
	t.Helper()
	var got struct {
		Error struct {
			Code   string `json:"code"`
			Reason string `json:"reason"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got.Error.Code, got.Error.Reason
}

func nNegras(n int) string {
	return `[{"id": "polera-negra", "quantity": ` + itoaTest(n) + `}]`
}

func itoaTest(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// --- specs/despacho-por-zona: Tarifa por peso ---

// Escenario «Primer tramo».
func TestTarifaPorPeso_PrimerTramo(t *testing.T) {
	f := newZoneFixture(t)
	got := totalsOf(t, f.quote(quoteTo(nNegras(2), "delivery", "RM", "Maipú")))
	if got.ShippingTotal != 2990 || got.Total != 28970 || got.TaxIncluded != 4625 {
		t.Fatalf("totales %+v", got)
	}
}

// Escenario «Justo en el límite»: 4 unidades pesan 1000 g y caben en el primer tramo.
func TestTarifaPorPeso_JustoEnElLimite(t *testing.T) {
	f := newZoneFixture(t)
	if got := totalsOf(t, f.quote(quoteTo(nNegras(4), "delivery", "RM", "Maipú"))); got.ShippingTotal != 2990 {
		t.Fatalf("shipping_total %d", got.ShippingTotal)
	}
}

// Escenario «Segundo tramo»: 5 unidades pesan 1250 g.
func TestTarifaPorPeso_SegundoTramo(t *testing.T) {
	f := newZoneFixture(t)
	if got := totalsOf(t, f.quote(quoteTo(nNegras(5), "delivery", "RM", "Maipú"))); got.ShippingTotal != 4990 {
		t.Fatalf("shipping_total %d", got.ShippingTotal)
	}
}

// Escenario «Demasiado pesado».
func TestTarifaPorPeso_DemasiadoPesado(t *testing.T) {
	f := newZoneFixture(t)
	rec := f.quote(quoteTo(`[{"id": "pesada", "quantity": 1}]`, "delivery", "RM", "Maipú"))
	code, reason := reasonOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || code != "shipping_destination_unavailable" || reason != "too_heavy" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

// Escenario «Tarifa sin límite».
func TestTarifaPorPeso_TarifaSinLimite(t *testing.T) {
	f := newZoneFixture(t)
	got := totalsOf(t, f.quote(quoteTo(`[{"id": "pesada", "quantity": 1}]`, "delivery", "VS", "Valparaíso")))
	if got.ShippingTotal != 9990 {
		t.Fatalf("shipping_total %d", got.ShippingTotal)
	}
}

// Escenario «Producto sin peso».
func TestTarifaPorPeso_ProductoSinPeso(t *testing.T) {
	f := newZoneFixture(t)
	if got := totalsOf(t, f.quote(quoteTo(`[{"id": "polera-blanca", "quantity": 1}]`, "delivery", "RM", "Maipú"))); got.ShippingTotal != 2990 {
		t.Fatalf("shipping_total %d", got.ShippingTotal)
	}
}

// Escenario «Tarifa gratis».
func TestTarifaPorPeso_TarifaGratis(t *testing.T) {
	f := newZoneFixture(t)
	f.addZone(t, "Gratis", []string{"BI"}, nil, [][2]string{{"", "0"}})
	got := totalsOf(t, f.quote(quoteTo(nNegras(2), "delivery", "BI", "Concepción")))
	if got.ShippingTotal != 0 || got.Total != 25980 {
		t.Fatalf("totales %+v", got)
	}
}

// Escenario «Retiro»: no se evalúa ninguna zona, ni siquiera con un destino sin zona.
func TestTarifaPorPeso_Retiro(t *testing.T) {
	f := newZoneFixture(t)
	f.configureStore(t, true, "3990", true)
	got := totalsOf(t, f.quote(quoteTo(nNegras(2), "pickup", "", "")))
	if got.ShippingTotal != 0 || got.Total != 25980 {
		t.Fatalf("totales %+v", got)
	}
}

// --- specs/despacho-por-zona: Zona de un destino (a través de la cotización) ---

// Escenario «La comuna manda sobre la región».
func TestZonaDeUnDestino_LaComunaMandaSobreLaRegion(t *testing.T) {
	f := newZoneFixture(t)
	if got := totalsOf(t, f.quote(quoteTo(nNegras(2), "delivery", "RM", "Providencia"))); got.ShippingTotal != 1990 {
		t.Fatalf("shipping_total %d", got.ShippingTotal)
	}
}

// Escenario «Resto de la región».
func TestZonaDeUnDestino_RestoDeLaRegion(t *testing.T) {
	f := newZoneFixture(t)
	if got := totalsOf(t, f.quote(quoteTo(nNegras(2), "delivery", "RM", "Maipú"))); got.ShippingTotal != 2990 {
		t.Fatalf("shipping_total %d", got.ShippingTotal)
	}
}

// Escenario «Sin zona»: la cotización y el pedido responden 422 y no se crea ningún pedido.
func TestZonaDeUnDestino_SinZona(t *testing.T) {
	f := newZoneFixture(t)
	rec := f.quote(quoteTo(nNegras(2), "delivery", "AP", "Arica"))
	code, reason := reasonOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || code != "shipping_destination_unavailable" || reason != "no_zone" {
		t.Fatalf("cotización %d %s", rec.Code, rec.Body.String())
	}
	body := bodyWithComuna("AP", "Arica")
	rec = do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	code, reason = reasonOf(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || code != "shipping_destination_unavailable" || reason != "no_zone" {
		t.Fatalf("pedido %d %s", rec.Code, rec.Body.String())
	}
	assertNoOrders(t, f.fixture)
}

// --- specs/pedidos: Método de entrega disponible ---

// Escenario «Por zona»: el pedido cobra la tarifa de la zona.
func TestMetodoDeEntrega_PorZona(t *testing.T) {
	f := newZoneFixture(t)
	body := bodyWithComuna("RM", "Maipú")
	body = strings.Replace(body, `"expected_total": 29970`, `"expected_total": 28970`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var got quoteTotals
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ShippingTotal != 2990 || got.Total != 28970 {
		t.Fatalf("totales %+v", got)
	}
}

// Escenario «Costo fijo» (modo flat): cualquier comuna paga el costo de la tienda.
func TestMetodoDeEntrega_CostoFijoEnModoFlat(t *testing.T) {
	f := newZoneFixture(t)
	f.setMode(t, store.ShippingModeFlat)
	for _, c := range [][2]string{{"RM", "Maipú"}, {"AP", "Arica"}} {
		rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, bodyWithComuna(c[0], c[1]))
		if rec.Code != http.StatusCreated {
			t.Fatalf("%s: status %d body %s", c[1], rec.Code, rec.Body.String())
		}
		var got quoteTotals
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.ShippingTotal != 3990 {
			t.Fatalf("%s: shipping_total %d", c[1], got.ShippingTotal)
		}
	}
}

// --- specs/pedidos: Orden de las validaciones ---

// Escenario «Carrito inválido y destino sin despacho».
func TestOrdenDeLasValidaciones_CarritoAntesQueDestino(t *testing.T) {
	f := newZoneFixture(t)
	body := strings.Replace(bodyWithComuna("AP", "Arica"), `"id": "polera-negra"`, `"id": "no-existe"`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "cart_invalid" {
		t.Fatalf("pedido %d %s", rec.Code, rec.Body.String())
	}
	rec = f.quote(quoteTo(`[{"id": "no-existe", "quantity": 1}]`, "delivery", "AP", "Arica"))
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "cart_invalid" {
		t.Fatalf("cotización %d %s", rec.Code, rec.Body.String())
	}
}

// Escenario «Destino sin despacho y cupón inválido».
func TestOrdenDeLasValidaciones_DestinoAntesQueCupon(t *testing.T) {
	f := newZoneFixture(t)
	body := strings.Replace(bodyWithComuna("AP", "Arica"), `"expected_total": 29970`, `"expected_total": 1, "coupon": "NOEXISTE"`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "shipping_destination_unavailable" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

// El destino también va antes que el total esperado distinto.
func TestOrdenDeLasValidaciones_DestinoAntesQueTotalEsperado(t *testing.T) {
	f := newZoneFixture(t)
	body := strings.Replace(bodyWithComuna("AP", "Arica"), `"expected_total": 29970`, `"expected_total": 1`, 1)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "shipping_destination_unavailable" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

// Con cupón disponible y destino sin despacho gana el destino; con destino válido el cupón se aplica.
func TestCotizacion_CuponConDespachoPorZona(t *testing.T) {
	f := newZoneFixture(t)
	f.newCoupon(t, pct("VERANO10", 10))
	rec := f.quote(`{"items": ` + nNegras(2) + `, "shipping": {"method": "delivery", "address": {"region": "AP", "comuna": "Arica"}}, "coupon": "VERANO10"}`)
	if code, _ := reasonOf(t, rec); rec.Code != http.StatusUnprocessableEntity || code != "shipping_destination_unavailable" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	rec = f.quote(`{"items": ` + nNegras(2) + `, "shipping": {"method": "delivery", "address": {"region": "RM", "comuna": "Maipú"}}, "coupon": "VERANO10"}`)
	// subtotal 25980 − 10 % (2598) + envío 2990.
	if got := totalsOf(t, rec); got.ShippingTotal != 2990 || got.Total != 26372 {
		t.Fatalf("totales %+v", got)
	}
}

// --- specs/despacho-por-zona: El pedido guarda la zona y el peso ---

func TestElPedidoGuardaLaZonaYElPeso(t *testing.T) {
	f := newZoneFixture(t)
	in := input("polera-negra", 2, "delivery", 28970)
	in.Address = &order.Address{Line1: "Av. 1", Comuna: "Maipú", ComunaCode: "13119", Region: "RM"}
	got, _, err := f.svc.Create(context.Background(), f.principal(false), in)
	if err != nil {
		t.Fatal(err)
	}
	if got.ShippingZoneName != "Santiago" || got.ShippingWeightGrams != 500 {
		t.Fatalf("pedido %q %d g", got.ShippingZoneName, got.ShippingWeightGrams)
	}
	read, err := f.svc.GetByID(context.Background(), f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.ShippingZoneName != "Santiago" || read.ShippingWeightGrams != 500 {
		t.Fatalf("lectura %q %d g", read.ShippingZoneName, read.ShippingWeightGrams)
	}
}

// Escenario «La tarifa cambia después» y «Eliminar una zona» (pedidos anteriores).
func TestElPedidoNoCambiaSiLaZonaCambiaOSeElimina(t *testing.T) {
	f := newZoneFixture(t)
	in := input("polera-negra", 2, "delivery", 28970)
	in.Address = &order.Address{Line1: "Av. 1", Comuna: "Maipú", ComunaCode: "13119", Region: "RM"}
	got, _, err := f.svc.Create(context.Background(), f.principal(false), in)
	if err != nil {
		t.Fatal(err)
	}
	ctx, sc := f.owner()
	zones, err := f.zones.List(ctx, sc)
	if err != nil {
		t.Fatal(err)
	}
	var santiago shipping.Zone
	for _, z := range zones {
		if z.Name == "Santiago" {
			santiago = z
		}
	}
	// La tarifa sube a $3.990.
	if _, err := f.zones.Update(ctx, sc, santiago.ID, shipping.Input{
		Name: "Santiago", Regions: []string{"RM"},
		Rates: []shipping.RateInput{{MaxWeightGrams: "1000", Price: "3990"}, {MaxWeightGrams: "5000", Price: "4990"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.zones.Delete(ctx, sc, santiago.ID); err != nil {
		t.Fatal(err)
	}
	read, err := f.svc.GetByID(context.Background(), f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.Totals.ShippingTotal != 2990 || read.Totals.Total != 28970 || read.ShippingZoneName != "Santiago" {
		t.Fatalf("el pedido cambió: %+v zona %q", read.Totals, read.ShippingZoneName)
	}
}

// Escenario «Costo fijo» de «El pedido guarda la zona y el peso»: guarda el peso y deja la zona vacía.
func TestElPedidoConCostoFijoGuardaElPesoSinZona(t *testing.T) {
	f := newZoneFixture(t)
	f.setMode(t, store.ShippingModeFlat)
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "delivery", 29970))
	if err != nil {
		t.Fatal(err)
	}
	if got.ShippingZoneName != "" || got.ShippingWeightGrams != 500 {
		t.Fatalf("pedido %q %d g", got.ShippingZoneName, got.ShippingWeightGrams)
	}
}

// Con retiro el peso no se guarda.
func TestElPedidoConRetiroNoGuardaPeso(t *testing.T) {
	f := newZoneFixture(t)
	f.configureStore(t, true, "3990", true)
	got, _, err := f.svc.Create(context.Background(), f.principal(false), input("polera-negra", 2, "pickup", 25980))
	if err != nil {
		t.Fatal(err)
	}
	if got.ShippingZoneName != "" || got.ShippingWeightGrams != 0 {
		t.Fatalf("pedido %q %d g", got.ShippingZoneName, got.ShippingWeightGrams)
	}
}

// El total de una cotización es el del pedido con los mismos datos (ADR-0013, punto 2).
func TestCotizacionYPedidoCoincidenPorZona(t *testing.T) {
	f := newZoneFixture(t)
	for _, c := range []struct{ region, comuna, code string }{
		{"RM", "Providencia", "13123"}, {"RM", "Maipú", "13119"}, {"VS", "Valparaíso", "05101"},
	} {
		quote, err := f.svc.Quote(context.Background(), f.principal(false), order.QuoteInput{
			Items: input("polera-negra", 5, "delivery", 0).Items, ShippingMethod: "delivery",
			Destination: order.Destination{Region: c.region, ComunaCode: c.code},
		})
		if err != nil {
			t.Fatalf("%s: %v", c.comuna, err)
		}
		in := input("polera-negra", 5, "delivery", int64(quote.Totals.Total))
		in.Address = &order.Address{Line1: "Av. 1", Comuna: c.comuna, ComunaCode: c.code, Region: c.region}
		created, _, err := f.svc.Create(context.Background(), f.principal(false), in)
		if err != nil {
			t.Fatalf("%s: %v", c.comuna, err)
		}
		if created.Totals != quote.Totals {
			t.Fatalf("%s: pedido %+v cotización %+v", c.comuna, created.Totals, quote.Totals)
		}
	}
}

// Sin la lectura de zonas conectada, una tienda por zonas no despacha a ningún destino.
func TestSinLecturaDeZonasNoHayDespacho(t *testing.T) {
	f := newZoneFixture(t)
	f.svc.SetZones(nil)
	_, err := f.svc.Quote(context.Background(), f.principal(false), order.QuoteInput{
		Items: input("polera-negra", 1, "delivery", 0).Items, ShippingMethod: "delivery",
		Destination: order.Destination{Region: "RM", ComunaCode: "13119"},
	})
	var noShip *order.ShippingDestinationError
	if !errors.As(err, &noShip) || noShip.Reason != "no_zone" {
		t.Fatalf("err %v", err)
	}
}

// --- specs/despacho-por-zona: Auditoría y aislamiento ---

// Escenario «Tarifas de otra tienda».
func TestAislamiento_TarifasDeOtraTienda(t *testing.T) {
	a := newZoneFixture(t)
	b := newZoneFixture(t)
	// B no tiene zona para Maipú: solo una zona de la RM sin esa comuna.
	ctx, sc := b.owner()
	zones, err := b.zones.List(ctx, sc)
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range zones {
		if z.Name == "Santiago" {
			if err := b.zones.Delete(ctx, sc, z.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if got := totalsOf(t, a.quote(quoteTo(nNegras(2), "delivery", "RM", "Maipú"))); got.ShippingTotal != 2990 {
		t.Fatalf("A cobra %d", got.ShippingTotal)
	}
	rec := b.quote(quoteTo(nNegras(2), "delivery", "RM", "Maipú"))
	if code, reason := reasonOf(t, rec); rec.Code != http.StatusUnprocessableEntity || code != "shipping_destination_unavailable" || reason != "no_zone" {
		t.Fatalf("B %d %s", rec.Code, rec.Body.String())
	}
}

// --- specs/comunas: la regla de la comuna también vale para la cotización ---

func quoteWithComuna(region, comuna string) string {
	return quoteTo(dosNegras, "delivery", region, comuna)
}

// Escenario «Comuna válida escrita distinto» (cotización): se cotiza igual.
func TestComunaDeUnDespacho_CotizacionConComunaEscritaDistinto(t *testing.T) {
	f := newZoneFixture(t)
	if got := totalsOf(t, f.quote(quoteWithComuna("RM", " providencia "))); got.ShippingTotal != 1990 {
		t.Fatalf("shipping_total %d", got.ShippingTotal)
	}
}

// Escenario «Comuna de otra región» (cotización).
func TestComunaDeUnDespacho_CotizacionConComunaDeOtraRegion(t *testing.T) {
	f := newZoneFixture(t)
	rec := f.quote(quoteWithComuna("RM", "Arica"))
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldsOf(t, rec.Body.Bytes())["shipping.address.comuna"]; !ok {
		t.Fatalf("campos %v", fieldsOf(t, rec.Body.Bytes()))
	}
}

// Escenario «Texto libre» (cotización).
func TestComunaDeUnDespacho_CotizacionConTextoLibre(t *testing.T) {
	f := newZoneFixture(t)
	rec := f.quote(quoteWithComuna("RM", "Stgo Centro"))
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldsOf(t, rec.Body.Bytes())["shipping.address.comuna"]; !ok {
		t.Fatalf("campos %v", fieldsOf(t, rec.Body.Bytes()))
	}
}

// Una región inválida en la cotización se marca en su propio campo.
func TestComunaDeUnDespacho_CotizacionConRegionInvalida(t *testing.T) {
	f := newZoneFixture(t)
	rec := f.quote(quoteWithComuna("XX", "Maipú"))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldsOf(t, rec.Body.Bytes())["shipping.address.region"]; !ok {
		t.Fatalf("campos %v", fieldsOf(t, rec.Body.Bytes()))
	}
}

// Escenario «Cotización sin dirección».
func TestComunaDeUnDespacho_CotizacionSinDireccion(t *testing.T) {
	f := newZoneFixture(t)
	rec := f.quote(`{"items": ` + dosNegras + `, "shipping": {"method": "delivery"}}`)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldsOf(t, rec.Body.Bytes())["shipping.address"]; !ok {
		t.Fatalf("campos %v", fieldsOf(t, rec.Body.Bytes()))
	}
}

// La cotización no acepta calle: el destino lleva solo región y comuna.
func TestComunaDeUnDespacho_CotizacionNoAceptaCalle(t *testing.T) {
	f := newZoneFixture(t)
	rec := f.quote(`{"items": ` + dosNegras + `, "shipping": {"method": "delivery", "address": {"line1": "Av. 1", "region": "RM", "comuna": "Maipú"}}}`)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

// Escenario «Retiro» de comunas (cotización): no se exige comuna ni se valida una que venga.
func TestComunaDeUnDespacho_CotizacionConRetiroNoExigeComuna(t *testing.T) {
	f := newZoneFixture(t)
	f.configureStore(t, true, "3990", true)
	if got := totalsOf(t, f.quote(quoteTo(dosNegras, "pickup", "", ""))); got.ShippingTotal != 0 {
		t.Fatalf("shipping_total %d", got.ShippingTotal)
	}
	if got := totalsOf(t, f.quote(quoteTo(dosNegras, "pickup", "RM", "Arica"))); got.ShippingTotal != 0 {
		t.Fatalf("con comuna ignorada: shipping_total %d", got.ShippingTotal)
	}
}

// Despacho por zona y factura a la vez: el pedido guarda la zona, el peso y la
// factura, y el total es el mismo que sin factura.
func TestElPedidoConZonaYFacturaGuardaLasTresCosas(t *testing.T) {
	f := newZoneFixture(t)
	f.enableInvoice(t, true)
	withoutInvoice := strings.Replace(orderBody, `"expected_total": 29970`, `"expected_total": 28970`, 1)
	withInvoice := strings.Replace(bodyWithInvoice(invoiceJSON), `"expected_total": 29970`, `"expected_total": 28970`, 1)

	code, raw := f.postOrder(withoutInvoice)
	if code != http.StatusCreated {
		t.Fatalf("sin factura: status %d body %s", code, raw)
	}
	code, raw = f.postOrder(withInvoice)
	if code != http.StatusCreated {
		t.Fatalf("con factura: status %d body %s", code, raw)
	}

	type stored struct {
		Total      int64
		Zone       string
		Weight     int
		Invoice    sql.NullString
		ShippingTx int64
	}
	read := func(withInv bool) stored {
		var s stored
		cond := "invoice IS NULL"
		if withInv {
			cond = "invoice IS NOT NULL"
		}
		err := f.db.QueryRow(`SELECT total, shipping_zone_name, shipping_weight_grams, invoice::text, shipping_total
			FROM orders WHERE org_id = $1 AND `+cond, f.orgID).Scan(&s.Total, &s.Zone, &s.Weight, &s.Invoice, &s.ShippingTx)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	plain, inv := read(false), read(true)
	if inv.Zone != "Santiago" || inv.Weight != 500 || inv.ShippingTx != 2990 {
		t.Fatalf("con factura: zona %q, peso %d g, despacho %d", inv.Zone, inv.Weight, inv.ShippingTx)
	}
	if !inv.Invoice.Valid || !strings.Contains(inv.Invoice.String, "Comercial Los Aromos SpA") {
		t.Fatalf("la factura no se guardó: %+v", inv.Invoice)
	}
	if inv.Total != 28970 || inv.Total != plain.Total {
		t.Fatalf("total con factura %d, sin factura %d, quiero 28970 en ambos", inv.Total, plain.Total)
	}
	if plain.Zone != inv.Zone || plain.Weight != inv.Weight || plain.ShippingTx != inv.ShippingTx {
		t.Fatalf("la factura cambió el despacho: %+v vs %+v", plain, inv)
	}
}
