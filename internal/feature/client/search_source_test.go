package client_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/feature/search"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/terminology"
	"github.com/google/uuid"
)

var _ search.Source = (*client.SearchSource)(nil)

func newSearchSource(f twoOrgs) *client.SearchSource {
	return client.NewSearchSource(client.NewService(f.repo, client.ServiceOptions{}))
}

func TestSearchSource_Metadata(t *testing.T) {
	s := client.NewSearchSource(nil)
	if s.Key() != "clients" || s.Label(context.Background()) != "Clientes" {
		t.Fatalf("metadata: %q / %q", s.Key(), s.Label(context.Background()))
	}
}

// The group heading speaks the vocabulary of the organization's industry.
func TestSearchSource_LabelFollowsTheIndustry(t *testing.T) {
	s := client.NewSearchSource(nil)
	cases := []struct{ industry, want string }{
		{industry.CodeGeneral, "Clientes"},
		{industry.CodeSalud, "Pacientes"},
		{industry.CodeEducacion, "Estudiantes"},
	}
	for _, tc := range cases {
		orgID := "org-search-label-" + tc.industry
		t.Cleanup(func() { terminology.InvalidateCache(orgID) })
		ctx := terminology.WithResolver(context.Background(),
			terminology.NewResolver(terminology.StaticStore{}, orgID, tc.industry))
		if got := s.Label(ctx); got != tc.want {
			t.Errorf("industry %q: Label = %q, want %q", tc.industry, got, tc.want)
		}
	}
}

func TestSearchSource_FindsByNameTaxIDAndEmail(t *testing.T) {
	f := setupTwoOrgs(t)
	src := newSearchSource(f)

	tag := uuid.NewString()[:8]
	in := client.BundleInput{
		ClientType: client.ClientTypeEmpresa, Name: "Ferretería " + tag, LegalName: "Ferretería " + tag + " SpA",
		TaxID: "76.086.428-5", PrimaryContactEmail: "contacto-" + tag + "@test.local", CustomData: "{}",
	}
	svc := client.NewService(f.repo, client.ServiceOptions{})
	ctxA := ctxFor(context.Background(), f.a, "member")
	created, err := svc.Create(ctxA, in)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	for name, q := range map[string]string{
		"nombre":               "Ferretería " + tag,
		"parte del nombre":     strings.ToLower(tag),
		"correo":               "contacto-" + tag,
		"identificador fiscal": "76.086.428-5",
	} {
		t.Run(name, func(t *testing.T) {
			hits, err := src.Search(ctxA, q, 5)
			if err != nil {
				t.Fatalf("search: %v", err)
			}
			var found *search.Hit
			for i := range hits {
				if hits[i].ID == created.Client.ID {
					found = &hits[i]
				}
			}
			if found == nil {
				t.Fatalf("%q no encontró el cliente (hits=%v)", q, hits)
			}
			if found.Href != "/clients/"+created.Client.ID || found.Title != in.Name {
				t.Fatalf("hit mal armado: %+v", *found)
			}
		})
	}
}

func TestSearchSource_RespectsLimit(t *testing.T) {
	f := setupTwoOrgs(t)
	src := newSearchSource(f)
	svc := client.NewService(f.repo, client.ServiceOptions{})
	ctxA := ctxFor(context.Background(), f.a, "owner")

	tag := "lim" + uuid.NewString()[:8]
	for i := 0; i < 4; i++ {
		if _, err := svc.Create(ctxA, client.BundleInput{
			ClientType: client.ClientTypePersona, Name: tag + " cliente", CustomData: "{}",
			PrimaryContactEmail: "lim" + strconv.Itoa(i) + "-" + tag + "@test.local",
		}); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	hits, err := src.Search(ctxA, tag, 2)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("limit 2: got %d hits", len(hits))
	}
}

// Aislamiento: un usuario de A que busca el nombre, el RUT o el correo de un
// cliente de B no obtiene nada, y B sí lo ve con su propio scope.
func TestSearchSource_Isolation_NeverReturnsOtherOrgsClients(t *testing.T) {
	f := setupTwoOrgs(t)
	src := newSearchSource(f)
	ctxA := ctxFor(context.Background(), f.a, "owner")
	ctxB := ctxFor(context.Background(), f.b, "owner")

	b := f.bClient.Client
	for _, q := range []string{b.Name, b.PrimaryContactEmail, "Contacto B", "Cliente de B"} {
		hits, err := src.Search(ctxA, q, 5)
		if err != nil {
			t.Fatalf("A search %q: %v", q, err)
		}
		for _, h := range hits {
			if h.ID == b.ID {
				t.Fatalf("A vio el cliente de B buscando %q", q)
			}
		}
	}

	hits, err := src.Search(ctxB, b.Name, 5)
	if err != nil {
		t.Fatalf("B search: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != b.ID {
		t.Fatalf("B debe ver su propio cliente: %+v", hits)
	}
}

func TestSearchSource_ExcludesArchivedClients(t *testing.T) {
	f := setupTwoOrgs(t)
	src := newSearchSource(f)
	svc := client.NewService(f.repo, client.ServiceOptions{})
	ctxA := ctxFor(context.Background(), f.a, "owner")

	tag := "arch" + uuid.NewString()[:8]
	created, err := svc.Create(ctxA, client.BundleInput{
		ClientType: client.ClientTypePersona, Name: tag, CustomData: "{}",
		PrimaryContactEmail: tag + "@test.local",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := svc.Archive(ctxA, created.Client.ID); err != nil {
		t.Fatalf("archive: %v", err)
	}
	hits, err := src.Search(ctxA, tag, 5)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("un cliente archivado no debe aparecer: %+v", hits)
	}
}

// Sin usuario u organización activa el grupo no aparece: nil, nil, no un fallo.
func TestSearchSource_WithoutScopeReturnsNothing(t *testing.T) {
	f := setupTwoOrgs(t)
	src := newSearchSource(f)

	for name, ctx := range map[string]context.Context{
		"sin usuario":      context.Background(),
		"sin organización": authctx.WithUser(context.Background(), authctx.User{ID: f.a.UserID}),
	} {
		t.Run(name, func(t *testing.T) {
			hits, err := src.Search(ctx, f.bClient.Client.Name, 5)
			if err != nil || len(hits) != 0 {
				t.Fatalf("got hits=%v err=%v", hits, err)
			}
		})
	}
}
