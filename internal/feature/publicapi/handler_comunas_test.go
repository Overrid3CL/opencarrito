package publicapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

type comunasPayload struct {
	Regions []struct {
		Code    string `json:"code"`
		Comunas []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"comunas"`
	} `json:"regions"`
}

// Escenarios «Respuesta» y «Caché» de «Comunas en la API pública».
func TestComunasEnLaApiPublica_Respuesta(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/comunas", ready.testKey, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, max-age=86400" {
		t.Fatalf("Cache-Control %q", got)
	}
	var body comunasPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Regions) != 16 || body.Regions[0].Code != "AP" {
		t.Fatalf("regiones: %d, primera %q", len(body.Regions), body.Regions[0].Code)
	}
	total := 0
	foundSantiago := false
	for _, r := range body.Regions {
		total += len(r.Comunas)
		if r.Code == "RM" {
			for _, c := range r.Comunas {
				if c.Code == "13101" && c.Name == "Santiago" {
					foundSantiago = true
				}
			}
		}
	}
	if !foundSantiago {
		t.Error("RM no incluye {13101, Santiago}")
	}
	if total != 346 {
		t.Errorf("la respuesta trae %d comunas, deben ser 346", total)
	}
}

func TestComunasEnLaApiPublica_OrdenDeRegiones(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/comunas", ready.testKey, "", nil)
	var body comunasPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := []string{"AP", "TA", "AN", "AT", "CO", "VS", "RM", "LI", "ML", "NB", "BI", "AR", "LR", "LL", "AI", "MA"}
	for i, code := range want {
		if body.Regions[i].Code != code {
			t.Errorf("región %d = %q, quiero %q", i, body.Regions[i].Code, code)
		}
	}
}

// Escenario «Sin clave».
func TestComunasEnLaApiPublica_SinClave(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/comunas", "", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestComunasEnLaApiPublica_OrigenNoPermitido(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/comunas", ready.liveKey, "http://localhost:4321", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}
