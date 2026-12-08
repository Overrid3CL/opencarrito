package order_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

func TestValidacionDelComprador(t *testing.T) {
	f := newFixture(t)
	h := f.router(100)
	cases := []struct {
		name string
		body string
		keys []string
	}{
		{
			name: "Campos inválidos",
			body: `{
			  "items": [{"id": "polera-negra", "quantity": 0}],
			  "customer": {"email": "ana@", "name": ""},
			  "shipping": {"method": "delivery", "address": {"line1": "Av. 1", "comuna": "Ñuñoa", "region": "RM"}},
			  "expected_total": 1
			}`,
			keys: []string{"customer.email", "customer.name", "items[0].quantity"},
		},
		{
			name: "Despacho sin dirección",
			body: `{
			  "items": [{"id": "polera-negra", "quantity": 1}],
			  "customer": {"email": "ana@example.com", "name": "Ana Rojas"},
			  "shipping": {"method": "delivery"},
			  "expected_total": 1
			}`,
			keys: []string{"shipping.address"},
		},
		{
			name: "Región inexistente",
			body: `{
			  "items": [{"id": "polera-negra", "quantity": 1}],
			  "customer": {"email": "ana@example.com", "name": "Ana Rojas"},
			  "shipping": {"method": "delivery", "address": {"line1": "Av. 1", "comuna": "Ñuñoa", "region": "XX"}},
			  "expected_total": 1
			}`,
			keys: []string{"shipping.address.region"},
		},
		{
			name: "RUT inválido",
			body: `{
			  "items": [{"id": "polera-negra", "quantity": 1}],
			  "customer": {"email": "ana@example.com", "name": "Ana Rojas", "rut": "12.345.678-9"},
			  "shipping": {"method": "delivery", "address": {"line1": "Av. 1", "comuna": "Ñuñoa", "region": "RM"}},
			  "expected_total": 1
			}`,
			keys: []string{"customer.rut"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, tc.body)
			if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
				t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
			}
			var got struct {
				Error struct {
					Fields map[string]string `json:"fields"`
				} `json:"error"`
			}
			if err := jsonUnmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			for _, key := range tc.keys {
				if _, ok := got.Error.Fields[key]; !ok {
					t.Fatalf("falta %s en %#v", key, got.Error.Fields)
				}
			}
		})
	}
}

func TestDatosNormalizados_Cuerpo(t *testing.T) {
	f := newFixture(t)
	body := `{
	  "items": [{"id": "polera-negra", "quantity": 2}],
	  "customer": {"email": " Ana@Example.COM ", "name": "Ana Rojas", "rut": "12.345.678-5"},
	  "shipping": {"method": "delivery", "address": {"line1": "Av. 1", "comuna": "Ñuñoa", "region": "RM"}},
	  "expected_total": 29970
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var email, rut string
	if err := f.db.QueryRow(`SELECT customer_email, customer_rut FROM orders WHERE org_id = $1`, f.orgID).Scan(&email, &rut); err != nil {
		t.Fatal(err)
	}
	if email != "ana@example.com" || rut != "12345678-5" {
		t.Fatalf("email %q rut %q", email, rut)
	}
}

func TestCuerpoQueNoEsJSON(t *testing.T) {
	f := newFixture(t)
	h := f.router(100)
	rec := do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, "{")
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("json: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "El cuerpo no es un pedido válido.") {
		t.Fatalf("mensaje %s", rec.Body.String())
	}
	huge := `{"pad":"` + strings.Repeat("a", 70<<10) + `"}`
	rec = do(h, http.MethodPost, publicapi.Prefix+"/orders", f.testKey, huge)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("grande: %d %s", rec.Code, rec.Body.String())
	}
}

func TestOrdenDeLasValidaciones_VariosErroresALaVez(t *testing.T) {
	f := newFixture(t)
	body := `{
	  "items": [{"id": "polera-roja", "quantity": 1}],
	  "customer": {"email": "ana@", "name": "Ana Rojas"},
	  "shipping": {"method": "delivery", "address": {"line1": "Av. 1", "comuna": "Ñuñoa", "region": "RM"}},
	  "expected_total": 1
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "cart_invalid") {
		t.Fatal(rec.Body.String())
	}
}

func TestReglasDeFormato(t *testing.T) {
	f := newFixture(t)
	base := map[string]any{
		"items":          []any{map[string]any{"id": "polera-negra", "quantity": 1}},
		"customer":       map[string]any{"email": "ana@example.com", "name": "Ana Rojas"},
		"shipping":       map[string]any{"method": "delivery", "address": map[string]any{"line1": "Av. 1", "comuna": "Ñuñoa", "region": "RM"}},
		"expected_total": 1,
	}
	cases := []struct {
		name string
		edit func(map[string]any)
		key  string
	}{
		{"items vacío", func(m map[string]any) { m["items"] = []any{} }, "items"},
		{"id vacío", func(m map[string]any) { m["items"] = []any{map[string]any{"id": "", "quantity": 1}} }, "items[0].id"},
		{"cantidad 1000", func(m map[string]any) { m["items"] = []any{map[string]any{"id": "polera-negra", "quantity": 1000}} }, "items[0].quantity"},
		{"teléfono corto", func(m map[string]any) {
			m["customer"] = map[string]any{"email": "ana@example.com", "name": "Ana Rojas", "phone": "123"}
		}, "customer.phone"},
		{"método raro", func(m map[string]any) {
			m["shipping"] = map[string]any{"method": "correo"}
		}, "shipping.method"},
		{"sin total", func(m map[string]any) { delete(m, "expected_total") }, "expected_total"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := cloneMap(base)
			tc.edit(body)
			raw, err := jsonMarshal(body)
			if err != nil {
				t.Fatal(err)
			}
			rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, string(raw))
			if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
				t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
			}
			var got struct {
				Error struct {
					Fields map[string]string `json:"fields"`
				} `json:"error"`
			}
			if err := jsonUnmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if _, ok := got.Error.Fields[tc.key]; !ok {
				t.Fatalf("falta %s en %#v", tc.key, got.Error.Fields)
			}
		})
	}
}
