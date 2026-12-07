package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	plink "github.com/Overrid3CL/opencarrito/internal/platform/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/Overrid3CL/opencarrito/internal/platform/server"
	"github.com/Overrid3CL/opencarrito/internal/platform/testutil"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

type routerDoc struct{}

func (routerDoc) Type() string { return "doc" }
func (routerDoc) Lookup(context.Context, scope.Scope, string) (string, error) {
	return "Documento", nil
}
func (routerDoc) Render(context.Context, publiclink.Link) (publiclink.Page, error) {
	return publiclink.Page{Component: "PublicLink/Client", Props: map[string]any{
		"client": map[string]any{"name": "Cliente de prueba", "contacts": []any{}, "locations": []any{}},
	}}, nil
}

// The public route lives in the real router with no session, no tenant and no
// subscription middleware; the management routes stay behind authentication.
func TestRouter_PublicLink_ServedWithoutSessionAndManagementStaysPrivate(t *testing.T) {
	if err := inertia.Init(config.Config{}); err != nil {
		t.Fatal(err)
	}
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		AppEnv: "development",
		Auth:   config.AuthConfig{SeedUserEmail: "test@example.com"},
		Session: config.SessionConfig{
			Secret: "test-secret-32-bytes-at-least!",
			TTL:    time.Hour,
		},
	}
	authFeature, err := auth.New(db, auth.Options{Config: cfg, Mailer: mail.NewNoopMailer()})
	if err != nil {
		t.Fatal(err)
	}
	plf, err := publiclink.New(db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	plf.Service.MustRegisterResolver(routerDoc{})
	router := server.New(cfg, db, server.Features{Auth: authFeature, PublicLinks: plf})

	orgID, userID := testdb.SeedOrg(t, db)
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleOwner})
	created, err := plf.Service.Create(ctx, publiclink.CreateInput{ResourceType: "doc", ResourceID: "d1", Duration: "1d"})
	if err != nil {
		t.Fatal(err)
	}

	// Valid link, anonymous visitor: the page, with the credential-safe headers.
	rec := testutil.Perform(router, testutil.NewRequest(http.MethodGet, "/p/"+created.Token, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("valid link: status %d", rec.Code)
	}
	testutil.AssertInertiaPage(t, rec.Body.String())
	for k, want := range map[string]string{"Referrer-Policy": "no-referrer", "Cache-Control": "no-store"} {
		if got := rec.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if !strings.Contains(rec.Header().Get("X-Robots-Tag"), "noindex") {
		t.Errorf("X-Robots-Tag = %q", rec.Header().Get("X-Robots-Tag"))
	}
	if !strings.Contains(rec.Body.String(), "Cliente de prueba") || strings.Contains(rec.Body.String(), `"user":{`) {
		t.Errorf("unexpected page body (data missing or session user leaked)")
	}

	// A dead link is a plain 404 (never a login redirect), same headers.
	unknown, _, _ := plink.Mint()
	for _, tok := range []string{unknown, "garbage"} {
		rec = testutil.Perform(router, testutil.NewRequest(http.MethodGet, "/p/"+tok, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("dead link %q: status %d, want 404", tok, rec.Code)
		}
		if rec.Header().Get("Referrer-Policy") != "no-referrer" || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("dead link %q: missing headers %v", tok, rec.Header())
		}
	}

	// Management is behind the session: an anonymous caller never gets data.
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/public-links/?type=doc&id=d1"},
		{http.MethodPost, "/public-links/"},
	} {
		rec = testutil.Perform(router, testutil.NewRequest(tc.method, tc.path, nil))
		if rec.Code == http.StatusOK || rec.Code == http.StatusCreated {
			t.Errorf("anonymous %s %s: status %d", tc.method, tc.path, rec.Code)
		}
	}
}
