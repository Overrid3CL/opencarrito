package apiv1_test

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/docs"
	"github.com/Overrid3CL/opencarrito/internal/feature/apiv1"
	"github.com/go-chi/chi/v5"
	"go.yaml.in/yaml/v2"
)

var httpMethods = map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true, "head": true, "options": true}

// specOperations returns "METHOD /full/path" for every operation of the OpenAPI
// document, prefixing the path with the server base URL.
func specOperations(t *testing.T) (ops map[string]bool, base string) {
	t.Helper()
	var doc struct {
		OpenAPI string `yaml:"openapi"`
		Servers []struct {
			URL string `yaml:"url"`
		} `yaml:"servers"`
		Paths map[string]map[string]interface{} `yaml:"paths"`
	}
	if err := yaml.Unmarshal(docs.OpenAPI, &doc); err != nil {
		t.Fatalf("docs/openapi.yaml does not parse: %v", err)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.1") {
		t.Fatalf("spec must be OpenAPI 3.1, got %q", doc.OpenAPI)
	}
	if len(doc.Servers) == 0 {
		t.Fatal("spec must declare servers[0].url (the /api/v1 base)")
	}
	base = strings.TrimRight(doc.Servers[0].URL, "/")
	ops = map[string]bool{}
	for p, item := range doc.Paths {
		for m := range item {
			if httpMethods[m] {
				ops[strings.ToUpper(m)+" "+base+p] = true
			}
		}
	}
	return ops, base
}

// registeredRoutes walks the chi router mounted by apiv1.RegisterRoutes.
func registeredRoutes(t *testing.T) map[string]bool {
	t.Helper()
	r := chi.NewRouter()
	apiv1.RegisterRoutes(r, apiv1.NewHandler(nil, nil), func(next http.Handler) http.Handler { return next })
	routes := map[string]bool{}
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		routes[method+" "+strings.TrimRight(route, "/")] = true
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return routes
}

func diff(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// TestRoutesMatchOpenAPI fails when a route is registered under /api/v1 without
// being documented in docs/openapi.yaml, or when the spec documents an operation
// the router does not serve.
func TestRoutesMatchOpenAPI(t *testing.T) {
	ops, base := specOperations(t)
	if base != apiv1.Prefix {
		t.Fatalf("spec server url %q must equal the mount prefix %q", base, apiv1.Prefix)
	}
	routes := registeredRoutes(t)
	if len(routes) == 0 {
		t.Fatal("no routes found under /api/v1")
	}
	if missing := diff(routes, ops); len(missing) > 0 {
		t.Errorf("routes registered but missing from docs/openapi.yaml: %v", missing)
	}
	if extra := diff(ops, routes); len(extra) > 0 {
		t.Errorf("operations in docs/openapi.yaml with no registered route: %v", extra)
	}
}
