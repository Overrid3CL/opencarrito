package publicapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestConfiguracionPublicaDeLaTienda_RespuestaCompleta(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	ctx, sc := ready.ctx()
	if _, err := ready.svc.Update(ctx, sc, store.UpdateInput{
		PublicName:       "Poleras Ñuñoa",
		DeliveryEnabled:  true,
		ShippingFlatCost: "3990",
		PickupEnabled:    false,
	}); err != nil {
		t.Fatal(err)
	}
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control %q", rec.Header().Get("Cache-Control"))
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	storeObj, _ := body["store"].(map[string]any)
	if storeObj["name"] != "Poleras Ñuñoa" {
		t.Fatalf("store.name = %v", storeObj["name"])
	}
	if body["livemode"] != false || body["currency"] != "CLP" {
		t.Fatalf("livemode/currency = %v %v", body["livemode"], body["currency"])
	}
	shipping, _ := body["shipping"].(map[string]any)
	delivery, _ := shipping["delivery"].(map[string]any)
	pickup, _ := shipping["pickup"].(map[string]any)
	if delivery["enabled"] != true || delivery["cost"] != float64(3990) || delivery["mode"] != "flat" {
		t.Fatalf("delivery = %v", delivery)
	}
	if pickup["enabled"] != false {
		t.Fatalf("pickup = %v", pickup)
	}
	raw := rec.Body.String()
	if !strings.Contains(raw, `"gateways":[]`) {
		t.Fatalf("gateways no es []: %s", raw)
	}
	if strings.Contains(raw, `"gateways":null`) {
		t.Fatal("gateways es null")
	}
}

func TestDatosYMetodosDeEntrega_GuardarUnaConfiguracionValida(t *testing.T) {
	ready := openReadyStore(t, "Otra")
	ctx, sc := ready.ctx()
	if _, err := ready.svc.Update(ctx, sc, store.UpdateInput{
		PublicName:         "Poleras Ñuñoa",
		NotificationEmail:  "ventas@polerasnunoa.cl",
		DeliveryEnabled:    true,
		ShippingFlatCost:   "3990",
		PickupEnabled:      true,
		PickupInstructions: "Lunes a viernes de 10 a 18",
	}); err != nil {
		t.Fatal(err)
	}
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Store struct {
			Name string `json:"name"`
		} `json:"store"`
		Shipping struct {
			Delivery struct {
				Enabled bool `json:"enabled"`
				Cost    int  `json:"cost"`
			} `json:"delivery"`
			Pickup struct {
				Enabled      bool   `json:"enabled"`
				Instructions string `json:"instructions"`
			} `json:"pickup"`
		} `json:"shipping"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Store.Name != "Poleras Ñuñoa" || !body.Shipping.Delivery.Enabled || body.Shipping.Delivery.Cost != 3990 ||
		!body.Shipping.Pickup.Enabled || body.Shipping.Pickup.Instructions != "Lunes a viernes de 10 a 18" {
		t.Fatalf("%+v", body)
	}
}

func TestConfiguracionPublicaDeLaTienda_NoExponeDatosPrivados(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	ctx, sc := ready.ctx()
	if _, err := ready.svc.Update(ctx, sc, store.UpdateInput{
		PublicName: "Poleras Ñuñoa", NotificationEmail: "avisos-secretos@example.com",
		DeliveryEnabled: true, ShippingFlatCost: "0",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ready.svc.AddDomain(ctx, sc, "secreto-dominio.cl"); err != nil {
		t.Fatal(err)
	}
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	raw := rec.Body.String()
	for _, secret := range []string{"avisos-secretos@example.com", "secreto-dominio.cl", "notification", "domains"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("el cuerpo expone %q: %s", secret, raw)
		}
	}
}

func TestLaClaveDecideElModo_ModoSegunLaClave(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	testRec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "", nil)
	liveRec := do(h, http.MethodGet, Prefix+"/config", ready.liveKey, "", nil)
	if testRec.Code != http.StatusOK || liveRec.Code != http.StatusOK {
		t.Fatalf("test %d live %d", testRec.Code, liveRec.Code)
	}
	var testBody, liveBody struct {
		Livemode bool `json:"livemode"`
	}
	if err := json.Unmarshal(testRec.Body.Bytes(), &testBody); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(liveRec.Body.Bytes(), &liveBody); err != nil {
		t.Fatal(err)
	}
	if testBody.Livemode || !liveBody.Livemode {
		t.Fatalf("test livemode=%v live livemode=%v", testBody.Livemode, liveBody.Livemode)
	}
}

func invoiceEnabledOf(t *testing.T, raw []byte) (value any, present bool, shape string) {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	inv, ok := body["invoice"].(map[string]any)
	if !ok {
		return nil, false, ""
	}
	b, _ := json.Marshal(inv)
	return inv["enabled"], true, string(b)
}

// Escenarios «Tienda que no factura» y «Tienda que factura» de specs/api-publica.
func TestConfiguracionPublica_InformaSiLaTiendaOfreceFactura(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	ctx, sc := ready.ctx()
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})

	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if v, present, shape := invoiceEnabledOf(t, rec.Body.Bytes()); !present || v != false || shape != `{"enabled":false}` {
		t.Fatalf("tienda que no factura: invoice = %s (presente %v)", shape, present)
	}

	if _, err := ready.svc.Update(ctx, sc, store.UpdateInput{
		PublicName: "Poleras Ñuñoa", DeliveryEnabled: true, ShippingFlatCost: "0", InvoiceEnabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	rec = do(h, http.MethodGet, Prefix+"/config", ready.testKey, "", nil)
	if v, present, shape := invoiceEnabledOf(t, rec.Body.Bytes()); !present || v != true || shape != `{"enabled":true}` {
		t.Fatalf("tienda que factura: invoice = %s (presente %v)", shape, present)
	}
}

// Escenario «Despacho por zonas»: el modo va en el cuerpo, el costo es null y
// no se filtran nombres de zona ni tarifas.
func TestConfiguracionPublicaDeLaTienda_DespachoPorZonas(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	ctx, sc := ready.ctx()
	if _, err := ready.svc.Update(ctx, sc, store.UpdateInput{
		PublicName: "Poleras Ñuñoa", DeliveryEnabled: true, ShippingFlatCost: "3990",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ready.db.Exec(`UPDATE stores SET shipping_mode = 'zones' WHERE org_id = $1`, ready.orgID); err != nil {
		t.Fatal(err)
	}
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"delivery":{"enabled":true,"mode":"zones","cost":null}`) {
		t.Fatalf("delivery inesperado: %s", rec.Body.String())
	}
	for _, leak := range []string{"rates", "3990", "weight", "tiers"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Fatalf("el cuerpo expone %q: %s", leak, rec.Body.String())
		}
	}
}
