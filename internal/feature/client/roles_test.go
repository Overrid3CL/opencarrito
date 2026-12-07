package client_test

// Server-side authorization by organization role (RF-CLI-220): owner/admin may
// create, edit, archive, restore and read/edit internal notes; member may list,
// view and create, and never receives the internal notes. These tests post straight to the
// routes (what a UI-bypassing client would do).

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
)

func handlerAsRole(f twoOrgs, sc scope.Scope, role string) http.Handler {
	svc := client.NewService(f.repo, client.ServiceOptions{})
	h := client.NewHandler(svc, f.repo, config.Config{})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(ctxFor(req.Context(), sc, role)))
		})
	})
	client.RegisterRoutes(r, h)
	return r
}

func TestRoles_MemberCannotMutateOrReadNotes(t *testing.T) {
	f := setupTwoOrgs(t)
	id := f.bClient.Client.ID
	bundle, _ := json.Marshal(bundleFor(f.bClient))

	for _, role := range []string{"member", "", "viewer"} {
		h := handlerAsRole(f, f.b, role) // same organization as the data: only the role differs
		newName := "Creado por rol [" + role + "]"
		newBundle, _ := json.Marshal(client.BundleInput{
			ClientType: "persona_natural", Name: newName, PrimaryContactPhone: "+56911112222", CustomData: "{}",
		})
		type routeCase struct {
			name, method, path string
			form               url.Values
		}
		createCases := []routeCase{
			{"create form", http.MethodGet, "/clients/create", nil},
			{"create", http.MethodPost, "/clients/", url.Values{"bundle": {string(newBundle)}}},
		}
		// A member may add clients; roles without membership may not.
		canCreate := role == "member"
		for _, tc := range createCases {
			rec := do(h, tc.method, tc.path, tc.form)
			if canCreate && rec.Code == http.StatusForbidden {
				t.Errorf("role %q %s: member should be allowed, got 403", role, tc.name)
			}
			if !canCreate && rec.Code != http.StatusForbidden {
				t.Errorf("role %q %s: want 403, got %d", role, tc.name, rec.Code)
			}
		}
		_, created, _ := f.repo.List(f.ctx, f.b, client.Filter{Page: 1, Query: newName})
		if canCreate && created != 1 {
			t.Fatalf("role %q: expected the created client to exist, found %d", role, created)
		}
		if !canCreate && created != 0 {
			t.Fatalf("role %q created a client through a forbidden route", role)
		}

		forbidden := []routeCase{
			{"edit form", http.MethodGet, "/clients/" + id + "/edit", nil},
			{"update", http.MethodPut, "/clients/" + id, url.Values{"bundle": {string(bundle)}}},
			{"archive", http.MethodPost, "/clients/" + id + "/archive", nil},
			{"restore", http.MethodPost, "/clients/" + id + "/restore", nil},
			{"internal notes", http.MethodPatch, "/clients/" + id + "/internal-notes", url.Values{"internal_notes": {"hackeado"}}},
		}
		for _, tc := range forbidden {
			if rec := do(h, tc.method, tc.path, tc.form); rec.Code != http.StatusForbidden {
				t.Errorf("role %q %s: want 403, got %d", role, tc.name, rec.Code)
			}
		}
		f.assertBUntouched(t)

		// Reads stay open.
		if rec := do(h, http.MethodGet, "/clients/", nil); rec.Code != http.StatusOK {
			t.Errorf("role %q list: want 200, got %d", role, rec.Code)
		}
		show := do(h, http.MethodGet, "/clients/"+id, nil)
		if show.Code != http.StatusOK {
			t.Fatalf("role %q show: want 200, got %d", role, show.Code)
		}
		// Server-side redaction: neither the client's nor the location's notes travel.
		if strings.Contains(show.Body.String(), "notas de B") {
			t.Errorf("role %q: show page leaked internal notes", role)
		}
		if !strings.Contains(show.Body.String(), f.bClient.Client.Name) {
			t.Errorf("role %q: show page should still render the client", role)
		}
	}
}

func TestRoles_OwnerAndAdminCanManage(t *testing.T) {
	for _, role := range []string{"owner", "admin"} {
		f := setupTwoOrgs(t)
		h := handlerAsRole(f, f.b, role)
		id := f.bClient.Client.ID

		show := do(h, http.MethodGet, "/clients/"+id, nil)
		if show.Code != http.StatusOK || !strings.Contains(show.Body.String(), "notas de B") {
			t.Fatalf("%s show: code %d, internal notes visible=%v", role, show.Code, strings.Contains(show.Body.String(), "notas de B"))
		}
		if rec := do(h, http.MethodGet, "/clients/create", nil); rec.Code != http.StatusOK {
			t.Errorf("%s create form: %d", role, rec.Code)
		}
		if rec := do(h, http.MethodGet, "/clients/"+id+"/edit", nil); rec.Code != http.StatusOK {
			t.Errorf("%s edit form: %d", role, rec.Code)
		}

		newBundle, _ := json.Marshal(client.BundleInput{
			ClientType: "persona_natural", Name: "Nuevo de " + role, PrimaryContactPhone: "+56911112222", CustomData: "{}",
		})
		if rec := do(h, http.MethodPost, "/clients/", url.Values{"bundle": {string(newBundle)}}); rec.Code == http.StatusForbidden || rec.Code >= 500 {
			t.Errorf("%s create: unexpected %d %s", role, rec.Code, rec.Body.String())
		}
		if _, total, _ := f.repo.List(f.ctx, f.b, client.Filter{Page: 1, Query: "Nuevo de " + role}); total != 1 {
			t.Errorf("%s: client not created (total=%d)", role, total)
		}

		if rec := do(h, http.MethodPatch, "/clients/"+id+"/internal-notes", url.Values{"internal_notes": {"editadas"}}); rec.Code == http.StatusForbidden || rec.Code >= 500 {
			t.Errorf("%s notes: unexpected %d", role, rec.Code)
		}
		got, _ := f.repo.GetDetail(f.ctx, f.b, id)
		if got.Client.InternalNotes != "editadas" {
			t.Errorf("%s: notes not updated: %q", role, got.Client.InternalNotes)
		}

		if rec := do(h, http.MethodPost, "/clients/"+id+"/archive", nil); rec.Code == http.StatusForbidden || rec.Code >= 500 {
			t.Errorf("%s archive: unexpected %d", role, rec.Code)
		}
		got, _ = f.repo.GetDetail(f.ctx, f.b, id)
		if got.Client.Status != client.StatusArchived {
			t.Errorf("%s: client not archived", role)
		}
		if rec := do(h, http.MethodPost, "/clients/"+id+"/restore", nil); rec.Code == http.StatusForbidden || rec.Code >= 500 {
			t.Errorf("%s restore: unexpected %d", role, rec.Code)
		}
		got, _ = f.repo.GetDetail(f.ctx, f.b, id)
		if got.Client.Status != client.StatusActive {
			t.Errorf("%s: client not restored", role)
		}
	}
}

// A role in another organization must not matter: authorization uses the role of
// the ACTIVE organization (the one placed in the context by the middleware).
func TestRoles_PermissionsFollowTheActiveOrganizationRole(t *testing.T) {
	f := setupTwoOrgs(t)
	asMemberOfA := handlerAsRole(f, f.a, "member")
	if rec := do(asMemberOfA, http.MethodPost, "/clients/"+f.bClient.Client.ID+"/archive", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("member archive: want 403, got %d", rec.Code)
	}
	f.assertBUntouched(t)
}
