package terminology

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// probe records the plural entity label and the full term map the downstream
// handler sees, and whether it ran at all.
type probe struct {
	called bool
	plural string
	all    map[string]string
}

func (p *probe) handler() http.Handler {
	return http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		p.called = true
		p.plural = T(r.Context(), KeyClientPlural)
		p.all = All(r.Context())
	})
}

func requestFor(member *orgctx.OrgMember) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/clients", nil)
	if member == nil {
		return req
	}
	return req.WithContext(orgctx.WithOrgMember(req.Context(), *member))
}

func TestWithTerminologyUsesTheIndustryOfTheMember(t *testing.T) {
	cases := []struct {
		name       string
		industry   string
		wantPlural string
	}{
		{"salud", industry.CodeSalud, "Pacientes"},
		{"educacion", industry.CodeEducacion, "Estudiantes"},
		{"general", industry.CodeGeneral, "Clientes"},
		{"empty industry", "", "Clientes"},
		{"unknown industry", "rubro-retirado", "Clientes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orgID := "org-mw-" + tc.name
			t.Cleanup(func() { InvalidateCache(orgID) })
			var p probe
			member := orgctx.OrgMember{OrgID: orgID, UserID: "u1", Role: orgctx.RoleOwner, IndustryCode: tc.industry}
			WithTerminology(StaticStore{})(p.handler()).ServeHTTP(httptest.NewRecorder(), requestFor(&member))
			if !p.called {
				t.Fatal("downstream handler was not called")
			}
			if p.plural != tc.wantPlural {
				t.Fatalf("clientPlural = %q, want %q", p.plural, tc.wantPlural)
			}
			if len(p.all) != len(DefaultLabels) {
				t.Fatalf("All() has %d terms, want %d", len(p.all), len(DefaultLabels))
			}
		})
	}
}

// Two organizations served by the same process must not see each other's
// vocabulary (the resolver cache is keyed by organization).
func TestWithTerminologyIsolatesOrganizations(t *testing.T) {
	t.Cleanup(func() { InvalidateCache("org-iso-a"); InvalidateCache("org-iso-b") })
	mw := WithTerminology(StaticStore{})

	var a, b probe
	memberA := orgctx.OrgMember{OrgID: "org-iso-a", IndustryCode: industry.CodeSalud}
	memberB := orgctx.OrgMember{OrgID: "org-iso-b", IndustryCode: industry.CodeEducacion}
	mw(a.handler()).ServeHTTP(httptest.NewRecorder(), requestFor(&memberA))
	mw(b.handler()).ServeHTTP(httptest.NewRecorder(), requestFor(&memberB))
	// A second request of A after B must still be A's.
	var a2 probe
	mw(a2.handler()).ServeHTTP(httptest.NewRecorder(), requestFor(&memberA))

	if a.plural != "Pacientes" || b.plural != "Estudiantes" || a2.plural != "Pacientes" {
		t.Fatalf("plurals = %q / %q / %q, want Pacientes / Estudiantes / Pacientes", a.plural, b.plural, a2.plural)
	}
}

func TestWithTerminologyPassesThroughWithoutOrg(t *testing.T) {
	var p probe
	WithTerminology(StaticStore{})(p.handler()).ServeHTTP(httptest.NewRecorder(), requestFor(nil))
	if !p.called {
		t.Fatal("downstream handler was not called")
	}
	if p.plural != "Clientes" {
		t.Fatalf("without an org the defaults apply: got %q", p.plural)
	}
}

func TestWithTerminologyNilLoaderPassesThrough(t *testing.T) {
	var p probe
	member := orgctx.OrgMember{OrgID: "org-nil-loader", IndustryCode: industry.CodeSalud}
	WithTerminology(nil)(p.handler()).ServeHTTP(httptest.NewRecorder(), requestFor(&member))
	if !p.called || p.plural != "Clientes" {
		t.Fatalf("nil loader must pass through with defaults: called=%v plural=%q", p.called, p.plural)
	}
}
