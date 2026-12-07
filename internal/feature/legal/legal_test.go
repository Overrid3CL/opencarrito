package legal

import (
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/testutil"
	"github.com/go-chi/chi/v5"
)

func init() {
	_ = inertia.Init(config.Config{})
}

var dataPage = regexp.MustCompile(`data-page="([^"]*)"`)

func newRouter(entity Entity) http.Handler {
	r := chi.NewRouter()
	r.Use(inertia.Middleware)
	RegisterRoutes(r, NewHandler(entity))
	return r
}

// /terms y /privacy están enlazadas desde el pie de auth y el registro: deben
// existir, ser públicas (sin sesión) y renderizar el componente correcto.
func TestLegalRoutes_SonPublicasYRenderizanSuComponente(t *testing.T) {
	h := newRouter(Entity{LegalName: "Ejemplo SpA", Address: "Calle 1", Email: "legal@ejemplo.cl"})

	for path, component := range map[string]string{
		"/terms":   "Legal/Terms",
		"/privacy": "Legal/Privacy",
	} {
		t.Run(path, func(t *testing.T) {
			rec := testutil.Perform(h, testutil.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s: status %d", path, rec.Code)
			}
			testutil.AssertInertiaPage(t, rec.Body.String())
			m := dataPage.FindStringSubmatch(rec.Body.String())
			if m == nil {
				t.Fatalf("%s: sin data-page en el HTML", path)
			}
			var page struct {
				Component string `json:"component"`
				Props     struct {
					LastUpdated string            `json:"lastUpdated"`
					Entity      map[string]string `json:"entity"`
				} `json:"props"`
			}
			if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &page); err != nil {
				t.Fatalf("json: %v", err)
			}
			if page.Component != component {
				t.Errorf("componente %q, want %q", page.Component, component)
			}
			if page.Props.LastUpdated != LastUpdated {
				t.Errorf("lastUpdated %q", page.Props.LastUpdated)
			}
			if page.Props.Entity["legalName"] != "Ejemplo SpA" ||
				page.Props.Entity["address"] != "Calle 1" || page.Props.Entity["email"] != "legal@ejemplo.cl" {
				t.Errorf("entity: %v", page.Props.Entity)
			}
		})
	}
}

func TestLegalRoutes_EntidadVaciaNoRompe(t *testing.T) {
	rec := testutil.Perform(newRouter(Entity{}), testutil.NewRequest(http.MethodGet, "/terms", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestRegisterRoutes_HandlerNiloNoMontaNada(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil)
	rec := testutil.Perform(r, testutil.NewRequest(http.MethodGet, "/terms", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("sin handler la ruta no debe existir: %d", rec.Code)
	}
}

func TestLastUpdated_EsFechaISO(t *testing.T) {
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(LastUpdated) {
		t.Fatalf("LastUpdated %q debe ser YYYY-MM-DD", LastUpdated)
	}
}
