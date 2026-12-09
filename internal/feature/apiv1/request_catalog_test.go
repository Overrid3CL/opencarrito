package apiv1

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

func parse(t *testing.T, body string) (int, string, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/catalog", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h := &Handler{catalog: fakeCatalog{}}
	h.PutCatalog(rec, req)
	var payload map[string]any
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	}
	return rec.Code, rec.Body.String(), payload
}

func fieldKeys(t *testing.T, body string) map[string]any {
	t.Helper()
	code, raw, payload := parse(t, body)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422: %s", code, raw)
	}
	errObj, _ := payload["error"].(map[string]any)
	if errObj["code"] != "validation_failed" {
		t.Fatalf("code = %v (%s)", errObj["code"], raw)
	}
	fields, _ := errObj["fields"].(map[string]any)
	return fields
}

func TestValidacionTodoONada_UnProductoInvalidoEntreVariosValidos(t *testing.T) {
	fields := fieldKeys(t, `{"products":[
		{"id":"a","name":"A","price":1000},
		{"id":"b","name":"B","price":"12.990"},
		{"id":"c","name":"C","price":1000}
	]}`)
	if _, ok := fields["products[1].price"]; !ok {
		t.Fatalf("falta products[1].price: %v", fields)
	}
}

func TestValidacionTodoONada_ReglasDeCadaCampo(t *testing.T) {
	cases := []struct {
		name string
		body string
		key  string
	}{
		{"id vacío", `{"products":[{"id":"","name":"A","price":1000}]}`, "products[0].id"},
		{"id largo", `{"products":[{"id":"` + strings.Repeat("a", 101) + `","name":"A","price":1000}]}`, "products[0].id"},
		{"id con espacio", `{"products":[{"id":"no vale","name":"A","price":1000}]}`, "products[0].id"},
		{"name vacío", `{"products":[{"id":"a","name":"","price":1000}]}`, "products[0].name"},
		{"name largo", `{"products":[{"id":"a","name":"` + strings.Repeat("n", 201) + `","price":1000}]}`, "products[0].name"},
		{"price menor que 1", `{"products":[{"id":"a","name":"A","price":0}]}`, "products[0].price"},
		{"price no entero", `{"products":[{"id":"a","name":"A","price":12.5}]}`, "products[0].price"},
		{"price demasiado grande", `{"products":[{"id":"a","name":"A","price":1000000000000}]}`, "products[0].price"},
		{"url relativa", `{"products":[{"id":"a","name":"A","price":1000,"url":"/p"}]}`, "products[0].url"},
		{"image_url con esquema raro", `{"products":[{"id":"a","name":"A","price":1000,"image_url":"ftp://x"}]}`, "products[0].image_url"},
		{"description larga", `{"products":[{"id":"a","name":"A","price":1000,"description":"` + strings.Repeat("d", 1001) + `"}]}`, "products[0].description"},
		{"max_quantity 0", `{"products":[{"id":"a","name":"A","price":1000,"max_quantity":0}]}`, "products[0].max_quantity"},
		{"max_quantity 1000", `{"products":[{"id":"a","name":"A","price":1000,"max_quantity":1000}]}`, "products[0].max_quantity"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fields := fieldKeys(t, tc.body)
			if _, ok := fields[tc.key]; !ok {
				t.Fatalf("falta %s en %v", tc.key, fields)
			}
		})
	}
}

func TestValidacionTodoONada_IdentificadoresRepetidos(t *testing.T) {
	fields := fieldKeys(t, `{"products":[
		{"id":"polera","name":"Una","price":1000},
		{"id":"polera","name":"Otra","price":2000}
	]}`)
	if _, ok := fields["products[1].id"]; !ok {
		t.Fatalf("falta el id repetido: %v", fields)
	}
}

func TestValidacionTodoONada_CampoDesconocido(t *testing.T) {
	code, raw, payload := parse(t, `{"products":[{"id":"a","name":"A","price":1000,"precio":1}]}`)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d: %s", code, raw)
	}
	errObj, _ := payload["error"].(map[string]any)
	if errObj["code"] != "validation_failed" {
		t.Fatalf("code = %v", errObj["code"])
	}
}

func TestLimites_ListaVacia(t *testing.T) {
	fields := fieldKeys(t, `{"products":[]}`)
	if _, ok := fields["products"]; !ok {
		t.Fatalf("fields = %v", fields)
	}
}

func TestLimites_DemasiadosProductos(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"products":[`)
	for i := 0; i < 5001; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"id":"p`)
		b.WriteString(itoaReq(i))
		b.WriteString(`","name":"N","price":1000}`)
	}
	b.WriteString(`]}`)
	fields := fieldKeys(t, b.String())
	if _, ok := fields["products"]; !ok {
		t.Fatalf("fields = %v", fields)
	}
}

func TestLimites_CuerpoDemasiadoGrande(t *testing.T) {
	body := `{"products":[{"id":"a","name":"` + strings.Repeat("x", (5<<20)+100) + `","price":1000}]}`
	code, raw, payload := parse(t, body)
	if code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d, want 413: %s", code, raw)
	}
	errObj, _ := payload["error"].(map[string]any)
	if errObj["code"] != "payload_too_large" {
		t.Fatalf("code = %v", errObj["code"])
	}
}

type fakeCatalog struct{}

func (f fakeCatalog) Sync(context.Context, scope.Scope, []catalog.Product) (catalog.SyncResult, error) {
	return catalog.SyncResult{}, nil
}

func (f fakeCatalog) List(context.Context, string, bool) ([]catalog.Product, error) {
	return nil, nil
}

func itoaReq(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
