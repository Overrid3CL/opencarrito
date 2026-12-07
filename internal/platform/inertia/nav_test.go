package inertia

import (
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

func TestBuildNav_UsesHandlerContextForOrgMember(t *testing.T) {
	req := httptest.NewRequest("GET", "/clients", nil)
	handlerCtx := authctx.WithUser(req.Context(), authctx.User{ID: "u1", Email: "demo@test.local"})
	handlerCtx = orgctx.WithOrgMember(handlerCtx, orgctx.OrgMember{
		OrgID: "org-demo", UserID: "u1", Role: "owner",
	})

	nav := buildNav(req, handlerCtx)
	if nav.ViewerRole != "owner" {
		t.Fatalf("viewerRole: got %q want owner", nav.ViewerRole)
	}
	if nav.ActiveOrgID != "org-demo" {
		t.Fatalf("activeOrgId: got %q", nav.ActiveOrgID)
	}
	if nav.CurrentPath != "/clients" {
		t.Fatalf("currentPath: got %q", nav.CurrentPath)
	}

	// Stale r.Context() must not leak into buildNav when handler ctx has org.
	stale := buildNav(req, req.Context())
	if stale.ViewerRole != "" {
		t.Fatalf("expected empty viewerRole from stale request context, got %q", stale.ViewerRole)
	}
}

func TestBuildNav_SharesThePermissionsOfTheViewer(t *testing.T) {
	permission.Register(
		permission.Definition{Key: "navtest.create", Label: "Crear"},
		permission.Definition{Key: "navtest.manage", Label: "Administrar"},
	)
	req := httptest.NewRequest("GET", "/clients", nil)
	base := authctx.WithUser(req.Context(), authctx.User{ID: "u1"})

	t.Run("resolved perms are shared sorted", func(t *testing.T) {
		ctx := orgctx.WithOrgMember(base, orgctx.OrgMember{
			OrgID: "org-1", Role: orgctx.RoleMember, Perms: map[string]struct{}{"navtest.manage": {}, "navtest.create": {}},
		})
		got := buildNav(req, ctx).Permissions
		if !reflect.DeepEqual(got, []string{"navtest.create", "navtest.manage"}) {
			t.Fatalf("permissions = %v", got)
		}
	})
	t.Run("unresolved member falls back to the system role set", func(t *testing.T) {
		ctx := orgctx.WithOrgMember(base, orgctx.OrgMember{OrgID: "org-2", Role: orgctx.RoleOwner})
		got := buildNav(req, ctx).Permissions
		if !slices.Contains(got, "navtest.manage") {
			t.Fatalf("owner must hold every registered key, got %v", got)
		}
	})
	t.Run("no organization shares none", func(t *testing.T) {
		if got := buildNav(req, base).Permissions; got != nil {
			t.Fatalf("permissions = %v, want none", got)
		}
	})
}
