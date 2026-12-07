package client_test

// Tests of the "compartir ficha de cliente" example of the signed public links:
// what the public summary contains (and, above all, what it must NOT contain),
// organization isolation and role gating. Need the test database (skipped when
// it is not available).

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/feature/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

const (
	markerNote   = "NOTA-INTERNA-SECRETA"
	markerAccess = "LLAVE-BAJO-LA-MACETA"
	markerCustom = "DATO-CUSTOM-SECRETO"
	markerTaxID  = "76.123.456-7"
)

// seedRichClient creates, in org sc, a client with every kind of internal data
// the public summary must not expose.
func seedRichClient(t *testing.T, f twoOrgs, sc scope.Scope) client.ClientDetail {
	t.Helper()
	email := "rich-" + uuid.NewString()[:6] + "@test.local"
	c := client.Client{
		ID: uuid.NewString(), ClientType: client.ClientTypeEmpresa, Name: "Constructora Austral",
		LegalName: "Constructora Austral SpA", TaxID: markerTaxID,
		PrimaryAddress: `{"street_1":"Av. Providencia 123","city":"Santiago","country":"CL"}`,
		Status:         client.StatusActive, InternalNotes: markerNote, CustomData: `{"x":"` + markerCustom + `"}`,
		PrimaryContactName: "Ana Pérez", PrimaryContactPhone: "+56912345678", PrimaryContactEmail: email,
		PrimaryContactIsBilling: true,
	}
	loc := client.Location{
		ID: uuid.NewString(), Name: "Bodega Norte", ServiceAddress: `{"street_1":"Camino Industrial 5","city":"Quilicura"}`,
		BillingAddress: "{}", AccessNotes: markerAccess, InternalNotes: markerNote, CustomData: `{"y":"` + markerCustom + `"}`,
	}
	ct := client.Contact{ID: uuid.NewString(), Name: "Luis Soto", Role: "Jefe de obra", Phone: "+56987654321",
		Email: "luis@test.local", IsBillingContact: false, CustomData: `{"z":"` + markerCustom + `"}`}
	d, err := f.repo.CreateBundle(f.ctx, sc, c, []client.Location{loc}, []client.Contact{ct})
	if err != nil {
		t.Fatalf("seed client: %v", err)
	}
	return d
}

func TestPublicLink_SummaryHasContactAndLocationsButNoInternalData(t *testing.T) {
	f := setupTwoOrgs(t)
	d := seedRichClient(t, f, f.a)
	res := client.NewPublicLinkResolver(f.repo)

	page, err := res.Render(f.ctx, publiclink.Link{OrgID: f.a.OrgID, ResourceType: "client", ResourceID: d.Client.ID})
	if err != nil {
		t.Fatal(err)
	}
	if page.Component != "PublicLink/Client" {
		t.Fatalf("component = %q", page.Component)
	}
	raw, _ := json.Marshal(page.Props)
	body := string(raw)

	for _, want := range []string{"Constructora Austral", "Ana Pérez", "+56912345678", "Av. Providencia 123",
		"Bodega Norte", "Camino Industrial 5", "Luis Soto", "Jefe de obra", "luis@test.local"} {
		if !strings.Contains(body, want) {
			t.Errorf("summary is missing %q: %s", want, body)
		}
	}
	for _, marker := range []string{markerNote, markerAccess, markerCustom, markerTaxID, "76123456",
		d.Client.ID, d.Locations[0].ID, d.Contacts[0].ID, f.a.OrgID,
		"internal", "custom", "access", "tax", "billing", "region_id", "comuna_id", "status"} {
		if strings.Contains(strings.ToLower(body), strings.ToLower(marker)) {
			t.Errorf("the public summary leaks %q: %s", marker, body)
		}
	}
}

func TestPublicLink_ResolverIsolatedByOrganization(t *testing.T) {
	f := setupTwoOrgs(t)
	res := client.NewPublicLinkResolver(f.repo)
	bID := f.bClient.Client.ID

	// Lookup (creation time): A's user cannot even confirm B's client exists.
	if _, err := res.Lookup(f.ctx, f.a, bID); !errors.Is(err, publiclink.ErrNotFound) {
		t.Fatalf("A looking up B's client: %v", err)
	}
	if label, err := res.Lookup(f.ctx, f.b, bID); err != nil || label == "" {
		t.Fatalf("B looking up its own client: %q %v", label, err)
	}
	// Render (public): a link of org A can never show B's client.
	if _, err := res.Render(f.ctx, publiclink.Link{OrgID: f.a.OrgID, ResourceType: "client", ResourceID: bID}); !errors.Is(err, publiclink.ErrResourceUnavailable) {
		t.Fatalf("A's link rendering B's client: %v", err)
	}
	// Defensive: a link with no organization or another type renders nothing.
	for _, l := range []publiclink.Link{
		{OrgID: "", ResourceType: "client", ResourceID: bID},
		{OrgID: f.b.OrgID, ResourceType: "other", ResourceID: bID},
	} {
		if _, err := res.Render(f.ctx, l); !errors.Is(err, publiclink.ErrResourceUnavailable) {
			t.Fatalf("link %+v rendered: %v", l, err)
		}
	}
}

func TestPublicLink_ArchivedClientIsNotSharedNorServed(t *testing.T) {
	f := setupTwoOrgs(t)
	d := seedRichClient(t, f, f.a)
	res := client.NewPublicLinkResolver(f.repo)
	link := publiclink.Link{OrgID: f.a.OrgID, ResourceType: "client", ResourceID: d.Client.ID}

	if _, err := res.Render(f.ctx, link); err != nil {
		t.Fatalf("active client: %v", err)
	}
	if err := f.repo.Archive(f.ctx, f.a, d.Client.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := res.Render(f.ctx, link); !errors.Is(err, publiclink.ErrResourceUnavailable) {
		t.Fatalf("archived client served: %v", err)
	}
	if _, err := res.Lookup(f.ctx, f.a, d.Client.ID); !errors.Is(err, publiclink.ErrNotFound) {
		t.Fatalf("link to an archived client created: %v", err)
	}
}

// End to end through the publiclink service: roles, creation, public resolution,
// revocation.
func TestPublicLink_ShareClientEndToEnd(t *testing.T) {
	f := setupTwoOrgs(t)
	d := seedRichClient(t, f, f.a)
	repo := publiclink.NewPostgresRepository(f.db)
	svc := publiclink.NewService(repo, publiclink.Options{BaseURL: "https://app.test", MaxDays: 30})
	svc.MustRegisterResolver(client.NewPublicLinkResolver(f.repo))
	in := publiclink.CreateInput{ResourceType: "client", ResourceID: d.Client.ID, Duration: "7d"}

	asRole := func(role string, sc scope.Scope) context.Context {
		return orgctx.WithOrgMember(ctxFor(f.ctx, sc, role), orgctx.OrgMember{OrgID: sc.OrgID, UserID: sc.UserID, Role: role})
	}
	if _, err := svc.Create(asRole(orgctx.RoleMember, f.a), in); !errors.Is(err, publiclink.ErrForbidden) {
		t.Fatalf("member must not create links: %v", err)
	}
	// B's admin cannot share A's client.
	if _, err := svc.Create(asRole(orgctx.RoleAdmin, f.b), in); !errors.Is(err, publiclink.ErrNotFound) {
		t.Fatalf("B sharing A's client: %v", err)
	}
	created, err := svc.Create(asRole(orgctx.RoleAdmin, f.a), in)
	if err != nil {
		t.Fatal(err)
	}
	page, err := svc.Resolve(context.Background(), created.Token)
	if err != nil || page.Component != "PublicLink/Client" {
		t.Fatalf("resolve: %+v %v", page, err)
	}
	if err := svc.Revoke(asRole(orgctx.RoleOwner, f.a), created.Link.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Resolve(context.Background(), created.Token); !errors.Is(err, publiclink.ErrUnavailable) {
		t.Fatalf("revoked link: %v", err)
	}
}
