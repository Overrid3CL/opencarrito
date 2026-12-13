package publicapi

import (
	"net/http"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/go-chi/chi/v5"
	"go.yaml.in/yaml/v2"
)

var httpMethods = map[string]bool{
	"get": true, "post": true, "put": true, "patch": true, "delete": true, "head": true,
}

func specOperations(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/public-api.openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("el contrato no parsea: %v", err)
	}
	ops := map[string]bool{}
	for path, item := range doc.Paths {
		for method := range item {
			if httpMethods[method] {
				ops[strings.ToUpper(method)+" "+path] = true
			}
		}
	}
	if len(ops) == 0 {
		t.Fatal("el contrato no declara operaciones")
	}
	return ops
}

func walkRoutes(t *testing.T, routes Routes) map[string]bool {
	t.Helper()
	r := chi.NewRouter()
	f := New(nil, config.Config{})
	f.Routes = routes
	Mount(r, f, nil)
	got := map[string]bool{}
	if err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method == http.MethodOptions {
			return nil
		}
		got[method+" "+strings.TrimRight(route, "/")] = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return got
}

func diffOps(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func filledRoutes() Routes {
	noop := func(http.ResponseWriter, *http.Request) {}
	return Routes{
		Config:        noop,
		Comunas:       noop,
		CreateQuote:   noop,
		CreateOrder:   noop,
		GetOrder:      noop,
		CreatePayment: noop,
		PaymentReturn: noop,
		GatewayHook:   noop,
	}
}

// TestRoutesMatchContract falla si se monta una ruta que no está en el contrato,
// o si el contrato documenta una operación que el router no sirve. Cubre el
// escenario «Ruta fuera del contrato».
func TestRoutesMatchContract(t *testing.T) {
	ops := specOperations(t)
	routes := walkRoutes(t, filledRoutes())
	if missing := diffOps(routes, ops); len(missing) > 0 {
		t.Errorf("rutas montadas que no están en el contrato: %v", missing)
	}
	if extra := diffOps(ops, routes); len(extra) > 0 {
		t.Errorf("operaciones del contrato sin ruta: %v", extra)
	}
}

func TestRoutesVaciasNoMontanElContrato(t *testing.T) {
	ops := specOperations(t)
	routes := walkRoutes(t, Routes{})
	if hit := diffOps(ops, routes); len(hit) != len(ops) {
		mounted := diffOps(routes, map[string]bool{})
		t.Fatalf("Routes{} montó operaciones del contrato: %v", mounted)
	}
}
