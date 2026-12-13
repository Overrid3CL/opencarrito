package order_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

// bodyWithComuna arma el pedido de ejemplo con otra región y comuna.
func bodyWithComuna(region, comuna string) string {
	body := strings.Replace(orderBody, `"comuna": "Ñuñoa"`, `"comuna": "`+comuna+`"`, 1)
	return strings.Replace(body, `"region": "RM"`, `"region": "`+region+`"`, 1)
}

func fieldsOf(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	var got struct {
		Error struct {
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := jsonUnmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	return got.Error.Fields
}

// Escenario «Comuna válida escrita distinto».
func TestComunaDeUnDespacho_ValidaEscritaDistinto(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, bodyWithComuna("RM", " providencia "))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var comuna, code string
	err := f.db.QueryRow(`SELECT shipping_address->>'comuna', shipping_address->>'comuna_code'
		FROM orders WHERE org_id = $1`, f.orgID).Scan(&comuna, &code)
	if err != nil {
		t.Fatal(err)
	}
	if comuna != "Providencia" || code != "13123" {
		t.Fatalf("guardó comuna %q y código %q", comuna, code)
	}
}

// El código viaja en la dirección guardada: se escribe y se lee de vuelta.
func TestComunaDeUnDespacho_ElCodigoSobreviveAlGuardado(t *testing.T) {
	f := newFixture(t)
	in := input("polera-negra", 2, "delivery", 29970)
	in.Address.Comuna = "Ñuñoa"
	in.Address.ComunaCode = "13120"
	got, _, err := f.svc.Create(t.Context(), f.principal(false), in)
	if err != nil {
		t.Fatal(err)
	}
	read, err := f.svc.GetByID(t.Context(), f.orgID, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.Address == nil || read.Address.Comuna != "Ñuñoa" || read.Address.ComunaCode != "13120" {
		t.Fatalf("dirección %+v", read.Address)
	}
}

// Escenario «Comuna de otra región».
func TestComunaDeUnDespacho_ComunaDeOtraRegion(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, bodyWithComuna("RM", "Arica"))
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if msg := fieldsOf(t, rec.Body.Bytes())["shipping.address.comuna"]; msg != "La comuna no pertenece a la región." {
		t.Fatalf("mensaje %q", msg)
	}
	assertNoOrders(t, f)
}

// Escenario «Texto libre».
func TestComunaDeUnDespacho_TextoLibre(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, bodyWithComuna("RM", "Stgo Centro"))
	if rec.Code != http.StatusUnprocessableEntity || codeOf(t, rec) != "validation_failed" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if _, ok := fieldsOf(t, rec.Body.Bytes())["shipping.address.comuna"]; !ok {
		t.Fatalf("falta shipping.address.comuna: %s", rec.Body.String())
	}
	assertNoOrders(t, f)
}

func TestComunaDeUnDespacho_VaciaOMuyLarga(t *testing.T) {
	f := newFixture(t)
	for _, comuna := range []string{"", "   ", strings.Repeat("a", 81)} {
		rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, bodyWithComuna("RM", comuna))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("comuna %q: status %d", comuna, rec.Code)
		}
		if _, ok := fieldsOf(t, rec.Body.Bytes())["shipping.address.comuna"]; !ok {
			t.Fatalf("comuna %q: falta la clave: %s", comuna, rec.Body.String())
		}
	}
}

func TestComunaDeUnDespacho_RegionInvalidaSoloReportaLaRegion(t *testing.T) {
	f := newFixture(t)
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, bodyWithComuna("XX", "Providencia"))
	fields := fieldsOf(t, rec.Body.Bytes())
	if _, ok := fields["shipping.address.region"]; !ok {
		t.Fatalf("falta la región: %v", fields)
	}
	if _, ok := fields["shipping.address.comuna"]; ok {
		t.Fatalf("no debe reportar la comuna sin región válida: %v", fields)
	}
}

// Escenario «Retiro».
func TestComunaDeUnDespacho_RetiroNoExigeComuna(t *testing.T) {
	f := newFixture(t)
	f.configureStore(t, true, "3990", true)
	body := `{
	  "items": [{"id": "polera-negra", "quantity": 2}],
	  "customer": {"email": "ana@example.com", "name": "Ana Rojas"},
	  "shipping": {"method": "pickup"},
	  "expected_total": 25980
	}`
	rec := do(f.router(100), http.MethodPost, publicapi.Prefix+"/orders", f.testKey, body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func assertNoOrders(t *testing.T, f fixture) {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE org_id = $1`, f.orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("se creó %d pedido(s)", n)
	}
}
