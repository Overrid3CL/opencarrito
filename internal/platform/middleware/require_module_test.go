package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

type stubModulesReader struct {
	modules []string
}

func (s stubModulesReader) EnabledModulesForOrg(_ context.Context, _ string) ([]string, error) {
	return s.modules, nil
}

func TestRequireModuleBlocksWhenDisabled(t *testing.T) {
	called := false
	h := RequireModule(stubModulesReader{modules: []string{}}, modules.ModuleQuotes)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	req := httptest.NewRequest(http.MethodGet, "/quotes", nil)
	ctx := orgctx.WithOrgMember(req.Context(), orgctx.OrgMember{OrgID: "org1", Role: "owner"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req.WithContext(ctx))

	if rec.Code != http.StatusFound {
		t.Fatalf("status=%d", rec.Code)
	}
	if called {
		t.Fatal("handler should not run")
	}
}

func TestRequireModuleAllowsWhenEnabled(t *testing.T) {
	called := false
	h := RequireModule(stubModulesReader{modules: []string{modules.ModuleQuotes}}, modules.ModuleQuotes)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	req := httptest.NewRequest(http.MethodGet, "/quotes", nil)
	ctx := orgctx.WithOrgMember(req.Context(), orgctx.OrgMember{OrgID: "org1", Role: "owner"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req.WithContext(ctx))

	if !called {
		t.Fatal("handler should run")
	}
}
