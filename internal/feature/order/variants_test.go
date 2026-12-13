package order_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

func poleron() catalog.Product {
	return catalog.Product{
		ID: "poleron-gris", Name: "Polerón gris", Price: 24990, MaxQuantity: maxPtr(5),
		Options: []catalog.Option{
			{Name: "Talla", Values: []catalog.OptionValue{{Name: "S"}, {Name: "M"}, {Name: "XL", PriceDelta: 2000}}},
			{Name: "Estampado", Values: []catalog.OptionValue{{Name: "Sin estampado"}, {Name: "Con estampado", PriceDelta: 3000}}},
		},
	}
}

func variantFixture(t *testing.T) fixture {
	t.Helper()
	f := newFixture(t)
	f.sync(t, negra(), blanca(), poleron())
	return f
}

func quoteReq(items string) string {
	return `{"items":` + items + `,"shipping":{"method":"delivery","address":{"region":"RM","comuna":"Ñuñoa"}}}`
}

func createReq(items string, total int64) string {
	return `{"items":` + items + `,
	  "customer":{"email":"ana@example.com","name":"Ana Rojas"},
	  "shipping":{"method":"delivery","address":{"line1":"Av. 1","comuna":"Ñuñoa","region":"RM"}},
	  "expected_total":` + itoa64(total) + `}`
}

func itoa64(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

type itemsError struct {
	Error struct {
		Code   string         `json:"code"`
		Items  []problemShape `json:"items"`
		Fields map[string]any `json:"fields"`
	} `json:"error"`
}

type problemShape struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	MaxQuantity int    `json:"max_quantity"`
	Index       int    `json:"index"`
}

func decodeErr(t *testing.T, body []byte) itemsError {
	t.Helper()
	var e itemsError
	if err := json.Unmarshal(body, &e); err != nil {
		t.Fatal(err)
	}
	return e
}

// Escenario «Producto inexistente y cantidad excedida»: error.items con index.
func TestValidacionDelCarrito_ConIndice(t *testing.T) {
	f := variantFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey,
		createReq(`[{"id":"polera-roja","quantity":1},{"id":"polera-negra","quantity":6}]`, 1))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	e := decodeErr(t, rec.Body.Bytes())
	want := []problemShape{
		{ID: "polera-roja", Code: "not_found", Index: 0},
		{ID: "polera-negra", Code: "max_quantity_exceeded", MaxQuantity: 5, Index: 1},
	}
	if e.Error.Code != "cart_invalid" || !reflect.DeepEqual(e.Error.Items, want) {
		t.Fatalf("items %+v\n%s", e.Error.Items, rec.Body.String())
	}
	// index 0 se escribe aunque sea cero.
	if !strings.Contains(rec.Body.String(), `"index":0`) {
		t.Fatalf("falta index 0: %s", rec.Body.String())
	}
}

// Escenario «Producto repetido».
func TestValidacionDelCarrito_ProductoRepetidoConIndice(t *testing.T) {
	f := variantFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey,
		createReq(`[{"id":"polera-negra","quantity":1},{"id":"polera-negra","quantity":1}]`, 1))
	e := decodeErr(t, rec.Body.Bytes())
	want := []problemShape{{ID: "polera-negra", Code: "duplicated", Index: 0}}
	if rec.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(e.Error.Items, want) {
		t.Fatalf("status %d items %+v", rec.Code, e.Error.Items)
	}
}

// Escenario «Mismo producto con opciones distintas».
func TestMismoProductoConOpcionesDistintas_CreaDosLineas(t *testing.T) {
	f := variantFixture(t)
	items := `[{"id":"poleron-gris","quantity":1,"options":{"Talla":"M","Estampado":"Sin estampado"}},
	            {"id":"poleron-gris","quantity":1,"options":{"Talla":"XL","Estampado":"Sin estampado"}}]`
	// 24990 + 26990 + 3990
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, createReq(items, 55970))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 {
		t.Fatalf("líneas %d", len(got.Items))
	}
}

// Escenario «Misma combinación dos veces» (el orden de las claves no importa).
func TestMismaCombinacionDosVeces_Duplicated(t *testing.T) {
	f := variantFixture(t)
	items := `[{"id":"poleron-gris","quantity":1,"options":{"Talla":"M","Estampado":"Sin estampado"}},
	            {"id":"poleron-gris","quantity":2,"options":{"Estampado":"Sin estampado","Talla":"M"}}]`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, createReq(items, 1))
	e := decodeErr(t, rec.Body.Bytes())
	want := []problemShape{{ID: "poleron-gris", Code: "duplicated", Index: 0}}
	if rec.Code != http.StatusUnprocessableEntity || e.Error.Code != "cart_invalid" || !reflect.DeepEqual(e.Error.Items, want) {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

// Escenarios «Falta elegir una opción», «Valor que no existe» y «Opciones en
// un producto que no las tiene».
func TestOptionsInvalid_JSON(t *testing.T) {
	f := variantFixture(t)
	cases := map[string]string{
		"falta elegir":      `[{"id":"poleron-gris","quantity":1,"options":{"Talla":"M"}}]`,
		"valor inexistente": `[{"id":"poleron-gris","quantity":1,"options":{"Talla":"XXL","Estampado":"Sin estampado"}}]`,
		"sin opciones":      `[{"id":"polera-negra","quantity":1,"options":{"Talla":"M"}}]`,
	}
	ids := map[string]string{"falta elegir": "poleron-gris", "valor inexistente": "poleron-gris", "sin opciones": "polera-negra"}
	for name, items := range cases {
		t.Run(name, func(t *testing.T) {
			rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, createReq(items, 1))
			e := decodeErr(t, rec.Body.Bytes())
			want := []problemShape{{ID: ids[name], Code: "options_invalid", Index: 0}}
			if rec.Code != http.StatusUnprocessableEntity || e.Error.Code != "cart_invalid" || !reflect.DeepEqual(e.Error.Items, want) {
				t.Fatalf("status %d %s", rec.Code, rec.Body.String())
			}
		})
	}
}

// Escenario «Máximo sumado entre líneas».
func TestMaximoSumadoEntreLineas_JSON(t *testing.T) {
	f := variantFixture(t)
	items := `[{"id":"poleron-gris","quantity":3,"options":{"Talla":"M","Estampado":"Sin estampado"}},
	            {"id":"poleron-gris","quantity":3,"options":{"Talla":"XL","Estampado":"Sin estampado"}}]`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteReq(items))
	e := decodeErr(t, rec.Body.Bytes())
	want := []problemShape{{ID: "poleron-gris", Code: "max_quantity_exceeded", MaxQuantity: 5, Index: 0}}
	if rec.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(e.Error.Items, want) {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
}

// Escenario «Forma inválida de las opciones».
func TestFormaInvalidaDeLasOpciones(t *testing.T) {
	f := variantFixture(t)
	bad := map[string]string{
		"arreglo":              `["Talla","M"]`,
		"valor no cadena":      `{"Talla":3}`,
		"valor nulo":           `{"Talla":null}`,
		"valor anidado":        `{"Talla":{"a":"b"}}`,
		"seis opciones":        `{"a":"1","b":"1","c":"1","d":"1","e":"1","f":"1"}`,
		"valor muy largo":      `{"Talla":"` + strings.Repeat("x", 51) + `"}`,
		"nombre muy largo":     `{"` + strings.Repeat("x", 51) + `":"M"}`,
		"cadena en vez de obj": `"Talla"`,
	}
	for name, opts := range bad {
		for _, path := range []string{"/quotes", "/orders"} {
			t.Run(name+path, func(t *testing.T) {
				item := `[{"id":"poleron-gris","quantity":1,"options":` + opts + `}]`
				body := quoteReq(item)
				if path == "/orders" {
					body = createReq(item, 1)
				}
				rec := do(f.router(100), http.MethodPost, publicapi.Prefix+path, f.testKey, body)
				e := decodeErr(t, rec.Body.Bytes())
				if rec.Code != http.StatusUnprocessableEntity || e.Error.Code != "validation_failed" {
					t.Fatalf("status %d %s", rec.Code, rec.Body.String())
				}
				if _, ok := e.Error.Fields["items[0].options"]; !ok {
					t.Fatalf("fields %v", e.Error.Fields)
				}
			})
		}
	}
}

func TestOpcionesNulasOAusentesEsSinOpciones(t *testing.T) {
	f := variantFixture(t)
	for _, items := range []string{
		`[{"id":"polera-negra","quantity":1,"options":null}]`,
		`[{"id":"polera-negra","quantity":1,"options":{}}]`,
		`[{"id":"polera-negra","quantity":1}]`,
	} {
		rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteReq(items))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d %s", items, rec.Code, rec.Body.String())
		}
	}
}

// Escenario «Cotización con opciones», por HTTP, con el despacho de 3990.
func TestCotizacionConOpciones_JSON(t *testing.T) {
	f := variantFixture(t)
	items := `[{"id":"poleron-gris","quantity":2,"options":{"Talla":"XL","Estampado":"Con estampado"}}]`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteReq(items))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Subtotal, ShippingTotal, Total, TaxIncluded int64
		Items                                       []struct {
			UnitPrice int64 `json:"unit_price"`
			Total     int64 `json:"total"`
			Options   []struct {
				Name       string `json:"name"`
				Value      string `json:"value"`
				PriceDelta int64  `json:"price_delta"`
			} `json:"options"`
		} `json:"items"`
	}
	raw := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &raw)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	ln := got.Items[0]
	if ln.UnitPrice != 29990 || ln.Total != 59980 || len(ln.Options) != 2 ||
		ln.Options[0].Name != "Talla" || ln.Options[0].PriceDelta != 2000 || ln.Options[1].PriceDelta != 3000 {
		t.Fatalf("línea %+v", ln)
	}
	if raw["subtotal"] != float64(59980) || raw["shipping_total"] != float64(3990) || raw["total"] != float64(63970) || raw["tax_included"] != float64(10214) {
		t.Fatalf("totales %v", raw)
	}
	// «Un pedido con expected_total igual al total de la cotización se crea».
	rec = do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, createReq(items, 63970))
	if rec.Code != http.StatusCreated {
		t.Fatalf("pedido: status %d %s", rec.Code, rec.Body.String())
	}
}

// Escenario «El botón miente»: aunque el cliente mande un modificador, manda el catálogo.
func TestElBotonMiente_ManejaElCatalogo(t *testing.T) {
	f := variantFixture(t)
	item := `[{"id":"poleron-gris","quantity":1,"options":{"Talla":"XL","Estampado":"Sin estampado"},"price_delta":0}]`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteReq(item))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("un campo de precio en el ítem se rechaza: status %d", rec.Code)
	}
	item = `[{"id":"poleron-gris","quantity":1,"options":{"Talla":"XL","Estampado":"Sin estampado"}}]`
	rec = do(f.router(100), http.MethodPost, publicapi.Prefix+"/quotes", f.testKey, quoteReq(item))
	var got struct {
		Items []struct {
			UnitPrice int64 `json:"unit_price"`
		} `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got.Items[0].UnitPrice != 26990 {
		t.Fatalf("unit_price %d (%s)", got.Items[0].UnitPrice, rec.Body.String())
	}
}

// Escenario «Línea del pedido» y «Producto sin opciones», en la creación y la consulta.
func TestElPedidoGuardaLoElegido(t *testing.T) {
	f := variantFixture(t)
	items := `[{"id":"poleron-gris","quantity":1,"options":{"Talla":"XL","Estampado":"Sin estampado"}},
	            {"id":"polera-negra","quantity":1}]`
	// 26990 + 12990 + 3990
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, createReq(items, 43970))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Token string `json:"token"`
		Items []struct {
			UnitPrice int64             `json:"unit_price"`
			Options   []json.RawMessage `json:"options"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	wantOpts := `[{"name":"Talla","value":"XL","price_delta":2000},{"name":"Estampado","value":"Sin estampado","price_delta":0}]`
	var gotOpts strings.Builder
	gotOpts.WriteString("[")
	for i, o := range created.Items[0].Options {
		if i > 0 {
			gotOpts.WriteString(",")
		}
		gotOpts.Write(o)
	}
	gotOpts.WriteString("]")
	if gotOpts.String() != wantOpts || created.Items[0].UnitPrice != 26990 {
		t.Fatalf("línea 0: %s unit %d", gotOpts.String(), created.Items[0].UnitPrice)
	}
	if !strings.Contains(rec.Body.String(), `"options":[]`) || len(created.Items[1].Options) != 0 {
		t.Fatalf("la línea sin opciones debe traer options []: %s", rec.Body.String())
	}

	// La consulta pública devuelve lo mismo.
	got := do(f.router(100), http.MethodGet, publicapi.Prefix+"/orders/"+created.Token, f.testKey, "")
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"options":[{"name":"Talla","value":"XL","price_delta":2000}`) ||
		!strings.Contains(got.Body.String(), `"options":[]`) {
		t.Fatalf("GET: %d %s", got.Code, got.Body.String())
	}
}

// Escenario «El catálogo cambia después».
func TestElCatalogoCambiaDespues_ElPedidoNoCambia(t *testing.T) {
	f := variantFixture(t)
	created, _, err := f.svc.Create(context.Background(), f.principal(false), order.CreateInput{
		Items: []pricing.Line{{ProductID: "poleron-gris", Quantity: 1,
			Options: map[string]string{"Talla": "XL", "Estampado": "Sin estampado"}}},
		Customer:       order.Customer{Email: "ana@example.com", Name: "Ana Rojas"},
		ShippingMethod: "delivery",
		Address:        &order.Address{Line1: "Av. 1", Comuna: "Ñuñoa", Region: "RM"},
		ExpectedTotal:  30980,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Una sincronización quita la opción «Talla» y cambia el precio.
	changed := poleron()
	changed.Price = 30000
	changed.Options = changed.Options[1:]
	f.sync(t, negra(), blanca(), changed)

	again, err := f.svc.GetByID(context.Background(), f.orgID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	ln := again.Items[0]
	want := []pricing.ChosenOption{
		{Name: "Talla", Value: "XL", PriceDelta: 2000},
		{Name: "Estampado", Value: "Sin estampado", PriceDelta: 0},
	}
	if !reflect.DeepEqual(ln.Options, want) || ln.UnitPrice != 26990 || again.Totals.Total != 30980 {
		t.Fatalf("el pedido cambió: %+v %+v", ln, again.Totals)
	}
}

// error.preview (total_changed) también trae options.
func TestTotalChanged_PreviewTraeOpciones(t *testing.T) {
	f := variantFixture(t)
	items := `[{"id":"poleron-gris","quantity":1,"options":{"Talla":"M","Estampado":"Con estampado"}}]`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, createReq(items, 1))
	if rec.Code != http.StatusConflict {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Error struct {
			Preview struct {
				Items []struct {
					UnitPrice int64 `json:"unit_price"`
					Options   []struct {
						Name       string `json:"name"`
						Value      string `json:"value"`
						PriceDelta int64  `json:"price_delta"`
					} `json:"options"`
				} `json:"items"`
			} `json:"preview"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	ln := got.Error.Preview.Items[0]
	if ln.UnitPrice != 27990 || len(ln.Options) != 2 || ln.Options[1].Value != "Con estampado" || ln.Options[1].PriceDelta != 3000 {
		t.Fatalf("preview %+v", ln)
	}
}

// Escenario «Panel» (variantes): el detalle del pedido recibe lo elegido por línea.
func TestPanelDetalleDelPedido_TraeLasOpciones(t *testing.T) {
	f := variantFixture(t)
	o, _, err := f.svc.Create(context.Background(), f.principal(true), order.CreateInput{
		Items: []pricing.Line{
			{ProductID: "poleron-gris", Quantity: 1, Options: map[string]string{"Talla": "XL", "Estampado": "Con estampado"}},
			{ProductID: "polera-negra", Quantity: 1},
		},
		Customer:       order.Customer{Email: "ana@example.com", Name: "Ana Rojas"},
		ShippingMethod: "delivery",
		Address:        &order.Address{Line1: "Av. 1", Comuna: "Ñuñoa", Region: "RM"},
		ExpectedTotal:  46970,
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := serve(ordersRouter(f, orgctx.RoleMember, nil), http.MethodGet, "/orders/"+o.ID, f.orgID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	items := decodeProps(t, rec)["order"].(map[string]any)["items"].([]any)
	opts := items[0].(map[string]any)["options"].([]any)
	first := opts[0].(map[string]any)
	if len(opts) != 2 || first["name"] != "Talla" || first["value"] != "XL" || first["priceDelta"] != float64(2000) ||
		opts[1].(map[string]any)["value"] != "Con estampado" {
		t.Fatalf("opciones %#v", opts)
	}
	if plain := items[1].(map[string]any)["options"].([]any); len(plain) != 0 {
		t.Fatalf("línea sin opciones: %#v", plain)
	}
}
