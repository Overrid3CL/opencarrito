package apiv1_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

type syncResult struct {
	Created   int `json:"created"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
}

func (e *catalogEnv) put(t *testing.T, body string) (int, string) {
	t.Helper()
	res := e.call(http.MethodPut, "/api/v1/catalog", e.write, body)
	return res.Code, res.Body.String()
}

func (e *catalogEnv) weightOf(t *testing.T, id string) any {
	t.Helper()
	res := e.call(http.MethodGet, "/api/v1/catalog", e.read, nil)
	var body struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, p := range body.Data {
		if p["id"] == id {
			return p["weight_grams"]
		}
	}
	t.Fatalf("no está %s en %s", id, res.Body.String())
	return nil
}

// Escenarios «Producto con peso» y «Producto sin peso».
func TestPeso_ConPesoYSinPeso(t *testing.T) {
	e := newCatalogEnv(t)
	code, raw := e.put(t, `{"products":[
		{"id":"polera","name":"Polera","price":1000,"weight_grams":250},
		{"id":"gorro","name":"Gorro","price":1000},
		{"id":"taza","name":"Taza","price":1000,"weight_grams":null}
	]}`)
	if code != http.StatusOK {
		t.Fatalf("status %d %s", code, raw)
	}
	if got := e.weightOf(t, "polera"); got != float64(250) {
		t.Fatalf("polera pesa %v", got)
	}
	for _, id := range []string{"gorro", "taza"} {
		if got := e.weightOf(t, id); got != float64(0) {
			t.Fatalf("%s pesa %v, quería 0", id, got)
		}
	}
}

// Escenario «Peso inválido».
func TestPeso_Invalido(t *testing.T) {
	e := newCatalogEnv(t)
	for _, v := range []string{`-1`, `1000001`, `"250"`, `2.5`, `true`} {
		code, raw := e.put(t, `{"products":[{"id":"a","name":"A","price":1000,"weight_grams":`+v+`}]}`)
		if code != http.StatusUnprocessableEntity || !strings.Contains(raw, `products[0].weight_grams`) {
			t.Fatalf("peso %s: status %d %s", v, code, raw)
		}
	}
	if code, _ := e.put(t, `{"products":[{"id":"a","name":"A","price":1000,"weight_grams":1000000}]}`); code != http.StatusOK {
		t.Fatalf("1 000 000 debe valer: %d", code)
	}
	if code, _ := e.put(t, `{"products":[{"id":"b","name":"B","price":1000,"weight_grams":0}]}`); code != http.StatusOK {
		t.Fatalf("0 debe valer: %d", code)
	}
}

// Escenario «Cambiar el peso cuenta como actualización».
func TestPeso_CambiarElPesoCuentaComoActualizacion(t *testing.T) {
	e := newCatalogEnv(t)
	if code, raw := e.put(t, `{"products":[{"id":"a","name":"A","price":1000,"weight_grams":250}]}`); code != http.StatusOK {
		t.Fatal(raw)
	}
	run := func(w string) syncResult {
		code, raw := e.put(t, `{"products":[{"id":"a","name":"A","price":1000,"weight_grams":`+w+`}]}`)
		if code != http.StatusOK {
			t.Fatal(raw)
		}
		var env struct {
			Data syncResult `json:"data"`
		}
		if err := json.Unmarshal([]byte(raw), &env); err != nil {
			t.Fatal(err)
		}
		return env.Data
	}
	if r := run("250"); r.Updated != 0 || r.Unchanged != 1 {
		t.Fatalf("mismo peso: %+v", r)
	}
	if r := run("300"); r.Updated != 1 {
		t.Fatalf("otro peso: %+v", r)
	}
	if got := e.weightOf(t, "a"); got != float64(300) {
		t.Fatalf("pesa %v", got)
	}
}
