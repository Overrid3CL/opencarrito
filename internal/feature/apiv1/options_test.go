package apiv1_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const polaronBody = `{"products":[{"id":"poleron-gris","name":"Polerón gris","price":24990,"options":[
	{"name":"Talla","values":[{"name":"S"},{"name":"M","price_delta":0},{"name":"XL","price_delta":2000}]}]}]}`

func putCatalog(e *catalogEnv, body string) (int, map[string]any) {
	res := e.call(http.MethodPut, "/api/v1/catalog", e.write, body)
	var payload map[string]any
	_ = json.Unmarshal(res.Body.Bytes(), &payload)
	return res.Code, payload
}

func syncCounts(t *testing.T, payload map[string]any) [4]float64 {
	t.Helper()
	d, _ := payload["data"].(map[string]any)
	return [4]float64{d["created"].(float64), d["updated"].(float64), d["unchanged"].(float64), d["archived"].(float64)}
}

func fieldsOf(payload map[string]any) map[string]any {
	errObj, _ := payload["error"].(map[string]any)
	fields, _ := errObj["fields"].(map[string]any)
	return fields
}

func readProducts(t *testing.T, e *catalogEnv) []map[string]any {
	t.Helper()
	res := e.call(http.MethodGet, "/api/v1/catalog", e.read, nil)
	var body struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Data
}

// Escenario «Producto con opciones».
func TestOpciones_ProductoConOpciones(t *testing.T) {
	e := newCatalogEnv(t)
	code, payload := putCatalog(e, polaronBody)
	if code != http.StatusOK {
		t.Fatalf("status %d %v", code, payload)
	}
	got := readProducts(t, e)[0]["options"]
	want := []any{map[string]any{"name": "Talla", "values": []any{
		map[string]any{"name": "S", "price_delta": float64(0)},
		map[string]any{"name": "M", "price_delta": float64(0)},
		map[string]any{"name": "XL", "price_delta": float64(2000)},
	}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options = %#v", got)
	}
}

func TestOpciones_SinOpcionesDevuelveArregloVacio(t *testing.T) {
	e := newCatalogEnv(t)
	putCatalog(e, twoProducts())
	res := e.call(http.MethodGet, "/api/v1/catalog", e.read, nil)
	if !strings.Contains(res.Body.String(), `"options":[]`) || strings.Contains(res.Body.String(), `"options":null`) {
		t.Fatalf("body %s", res.Body.String())
	}
}

// Las opciones declaradas con price_delta null o `options: null` valen «sin opciones».
func TestOpciones_NulosEquivalenAAusentes(t *testing.T) {
	e := newCatalogEnv(t)
	code, payload := putCatalog(e, `{"products":[{"id":"a","name":"A","price":1000,"options":null},
		{"id":"b","name":"B","price":1000,"options":[{"name":"Talla","values":[{"name":"S","price_delta":null}]}]}]}`)
	if code != http.StatusOK {
		t.Fatalf("status %d %v", code, payload)
	}
}

// Escenarios de validación: ruta del campo, 422 y el catálogo no cambia.
func TestOpciones_Validacion(t *testing.T) {
	long := strings.Repeat("x", 51)
	values := func(v string) string {
		return `{"products":[{"id":"a","name":"A","price":1000,"options":[{"name":"Talla","values":` + v + `}]}]}`
	}
	cases := []struct {
		name string
		body string
		key  string
	}{
		{"valor repetido", values(`[{"name":"S"},{"name":"M"},{"name":"M"}]`), "products[0].options[0].values[2].name"},
		{"valor repetido tras recortar", values(`[{"name":"M"},{"name":" M "}]`), "products[0].options[0].values[1].name"},
		{"precio en cero", `{"products":[{"id":"a","name":"A","price":1000,"options":[{"name":"T","values":[{"name":"S","price_delta":-1000}]}]}]}`, "products[0].options"},
		{"precio sobre el máximo", `{"products":[{"id":"a","name":"A","price":999999999999,"options":[{"name":"T","values":[{"name":"S","price_delta":1}]}]}]}`, "products[0].options"},
		{"el mínimo suma varias opciones", `{"products":[{"id":"a","name":"A","price":1500,"options":[
			{"name":"T","values":[{"name":"S","price_delta":-1000}]},{"name":"C","values":[{"name":"R","price_delta":-500}]}]}]}`, "products[0].options"},
		{"nombre de opción vacío", `{"products":[{"id":"a","name":"A","price":1000,"options":[{"name":"","values":[{"name":"S"}]}]}]}`, "products[0].options[0].name"},
		{"nombre de opción solo espacios", `{"products":[{"id":"a","name":"A","price":1000,"options":[{"name":"   ","values":[{"name":"S"}]}]}]}`, "products[0].options[0].name"},
		{"nombre de opción largo", `{"products":[{"id":"a","name":"A","price":1000,"options":[{"name":"` + long + `","values":[{"name":"S"}]}]}]}`, "products[0].options[0].name"},
		{"nombre de valor vacío", values(`[{"name":""}]`), "products[0].options[0].values[0].name"},
		{"nombre de valor largo", values(`[{"name":"` + long + `"}]`), "products[0].options[0].values[0].name"},
		{"nombre con carácter de control", values(`[{"name":"S\u0007"}]`), "products[0].options[0].values[0].name"},
		{"nombre de valor ausente", values(`[{"price_delta":1}]`), "products[0].options[0].values[0].name"},
		{"dos opciones con el mismo nombre", `{"products":[{"id":"a","name":"A","price":1000,"options":[
			{"name":"Talla","values":[{"name":"S"}]},{"name":"Talla","values":[{"name":"M"}]}]}]}`, "products[0].options[1].name"},
		{"seis opciones", `{"products":[{"id":"a","name":"A","price":1000,"options":[
			{"name":"1","values":[{"name":"a"}]},{"name":"2","values":[{"name":"a"}]},{"name":"3","values":[{"name":"a"}]},
			{"name":"4","values":[{"name":"a"}]},{"name":"5","values":[{"name":"a"}]},{"name":"6","values":[{"name":"a"}]}]}]}`, "products[0].options"},
		{"opción sin valores", values(`[]`), "products[0].options[0].values"},
		{"51 valores", values(manyValues(51)), "products[0].options[0].values"},
		{"price_delta decimal", values(`[{"name":"S","price_delta":1.5}]`), "products[0].options[0].values[0].price_delta"},
		{"price_delta texto", values(`[{"name":"S","price_delta":"100"}]`), "products[0].options[0].values[0].price_delta"},
		{"price_delta fuera de rango", values(`[{"name":"S","price_delta":1000000000000}]`), "products[0].options[0].values[0].price_delta"},
		{"price_delta muy negativo", values(`[{"name":"S","price_delta":-1000000000000}]`), "products[0].options[0].values[0].price_delta"},
		{"options no es arreglo", `{"products":[{"id":"a","name":"A","price":1000,"options":{"Talla":["S"]}}]}`, "products[0].options"},
		{"opción no es objeto", `{"products":[{"id":"a","name":"A","price":1000,"options":["Talla"]}]}`, "products[0].options[0]"},
		{"valor como cadena no se admite en la API", values(`["S","M"]`), "products[0].options[0].values[0]"},
		{"campo desconocido en la opción", `{"products":[{"id":"a","name":"A","price":1000,"options":[{"name":"T","values":[{"name":"S"}],"extra":1}]}]}`, "products[0].options[0]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newCatalogEnv(t)
			if code, p := putCatalog(e, twoProducts()); code != http.StatusOK {
				t.Fatalf("base: %d %v", code, p)
			}
			code, payload := putCatalog(e, tc.body)
			if code != http.StatusUnprocessableEntity {
				t.Fatalf("status %d %v", code, payload)
			}
			if _, ok := fieldsOf(payload)[tc.key]; !ok {
				t.Fatalf("falta %s en %v", tc.key, fieldsOf(payload))
			}
			if n := len(readProducts(t, e)); n != 2 {
				t.Fatalf("el catálogo cambió: %d productos", n)
			}
		})
	}
}

func TestOpciones_LimitesQueSiSeAceptan(t *testing.T) {
	e := newCatalogEnv(t)
	fifty := strings.Repeat("ñ", 50)
	body := `{"products":[
		{"id":"a","name":"A","price":999999999999,"options":[{"name":"` + fifty + `","values":[{"name":"` + fifty + `","price_delta":-999999999998},{"name":"x","price_delta":0}]}]},
		{"id":"b","name":"B","price":1000,"options":[{"name":"M","values":` + manyValues(50) + `}]},
		{"id":"c","name":"C","price":1000,"options":[
			{"name":"1","values":[{"name":"a"}]},{"name":"2","values":[{"name":"a"}]},{"name":"3","values":[{"name":"a"}]},
			{"name":"4","values":[{"name":"a"}]},{"name":"5","values":[{"name":"a"}]}]}
	]}`
	if code, p := putCatalog(e, body); code != http.StatusOK {
		t.Fatalf("status %d %v", code, p)
	}
}

func TestOpciones_RecortaLosNombres(t *testing.T) {
	e := newCatalogEnv(t)
	putCatalog(e, `{"products":[{"id":"a","name":"A","price":1000,"options":[{"name":" Talla ","values":[{"name":" S "}]}]}]}`)
	opts := readProducts(t, e)[0]["options"].([]any)
	opt := opts[0].(map[string]any)
	if opt["name"] != "Talla" || opt["values"].([]any)[0].(map[string]any)["name"] != "S" {
		t.Fatalf("opciones %#v", opts)
	}
}

// Escenario «Cambiar un modificador cuenta como actualización».
func TestOpciones_CambiarUnModificadorEsUpdated(t *testing.T) {
	e := newCatalogEnv(t)
	putCatalog(e, polaronBody)
	_, payload := putCatalog(e, strings.Replace(polaronBody, `"price_delta":2000`, `"price_delta":2500`, 1))
	if got := syncCounts(t, payload); got != [4]float64{0, 1, 0, 0} {
		t.Fatalf("created/updated/unchanged/archived = %v", got)
	}
}

// Escenario «Sin cambios».
func TestOpciones_SinCambios(t *testing.T) {
	e := newCatalogEnv(t)
	putCatalog(e, polaronBody)
	_, payload := putCatalog(e, polaronBody)
	if got := syncCounts(t, payload); got != [4]float64{0, 0, 1, 0} {
		t.Fatalf("created/updated/unchanged/archived = %v", got)
	}
}

// Reordenar valores es un cambio.
func TestOpciones_ReordenarCuentaComoActualizacion(t *testing.T) {
	e := newCatalogEnv(t)
	putCatalog(e, polaronBody)
	reordered := `{"products":[{"id":"poleron-gris","name":"Polerón gris","price":24990,"options":[
		{"name":"Talla","values":[{"name":"M"},{"name":"S"},{"name":"XL","price_delta":2000}]}]}]}`
	_, payload := putCatalog(e, reordered)
	if got := syncCounts(t, payload); got != [4]float64{0, 1, 0, 0} {
		t.Fatalf("created/updated/unchanged/archived = %v", got)
	}
	// Quitar todas las opciones también es un cambio.
	_, payload = putCatalog(e, `{"products":[{"id":"poleron-gris","name":"Polerón gris","price":24990}]}`)
	if got := syncCounts(t, payload); got != [4]float64{0, 1, 0, 0} {
		t.Fatalf("created/updated/unchanged/archived = %v", got)
	}
	if opts := readProducts(t, e)[0]["options"].([]any); len(opts) != 0 {
		t.Fatalf("opciones %v", opts)
	}
}

func manyValues(n int) string {
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"name":"v` + string(rune('a'+i/26)) + string(rune('a'+i%26)) + `"}`)
	}
	b.WriteString("]")
	return b.String()
}
