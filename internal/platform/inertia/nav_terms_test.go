package inertia

import (
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/terminology"
)

func navTermsFor(t *testing.T, orgID, industryCode string) map[string]string {
	t.Helper()
	t.Cleanup(func() { terminology.InvalidateCache(orgID) })
	req := httptest.NewRequest("GET", "/clients", nil)
	ctx := authctx.WithUser(req.Context(), authctx.User{ID: "u1"})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: "u1", Role: "owner", IndustryCode: industryCode})
	ctx = terminology.WithResolver(ctx, terminology.NewResolver(terminology.StaticStore{}, orgID, industryCode))
	return buildNav(req, ctx).Terms
}

// Two organizations with different industries get different terms in the
// shared props, and the keys the frontend reads are always present.
func TestBuildNav_TermsFollowTheIndustryOfTheOrganization(t *testing.T) {
	salud := navTermsFor(t, "org-nav-salud", industry.CodeSalud)
	educ := navTermsFor(t, "org-nav-educ", industry.CodeEducacion)
	general := navTermsFor(t, "org-nav-general", industry.CodeGeneral)

	if salud[terminology.KeyClientPlural] != "Pacientes" || salud[terminology.KeyClient] != "Paciente" {
		t.Errorf("salud terms = %v", salud)
	}
	if educ[terminology.KeyClientPlural] != "Estudiantes" {
		t.Errorf("educacion terms = %v", educ)
	}
	if general[terminology.KeyClientPlural] != "Clientes" || general[terminology.KeyActionCreateClient] != "Nuevo cliente" {
		t.Errorf("general terms = %v", general)
	}
	for name, terms := range map[string]map[string]string{"salud": salud, "educacion": educ, "general": general} {
		for _, k := range terminology.Keys() {
			if terms[k] == "" {
				t.Errorf("%s: term %q missing from the shared props", name, k)
			}
		}
	}
}

// Pages without an organization (login, onboarding) still get the defaults, so
// the frontend never has to handle an absent map.
func TestBuildNav_TermsWithoutOrganizationAreTheDefaults(t *testing.T) {
	req := httptest.NewRequest("GET", "/login", nil)
	terms := buildNav(req, req.Context()).Terms
	for k, want := range terminology.DefaultLabels {
		if terms[k] != want {
			t.Errorf("terms[%q] = %q, want %q", k, terms[k], want)
		}
	}
}
