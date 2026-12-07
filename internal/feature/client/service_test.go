package client

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type mockRepo struct {
	created BundleInput
}

func (m *mockRepo) List(ctx context.Context, sc scope.Scope, f Filter) ([]ListItem, int, error) {
	return nil, 0, nil
}
func (m *mockRepo) GetDetail(ctx context.Context, sc scope.Scope, id string) (ClientDetail, error) {
	return ClientDetail{}, ErrNotFound
}
func (m *mockRepo) ListLeadSources(ctx context.Context, sc scope.Scope) ([]LeadSource, error) {
	return nil, nil
}
func (m *mockRepo) CreateBundle(ctx context.Context, sc scope.Scope, c Client, locations []Location, contacts []Contact) (ClientDetail, error) {
	m.created = BundleInput{
		Name: c.Name, ClientType: c.ClientType,
		PrimaryContactPhone: c.PrimaryContactPhone, PrimaryContactEmail: c.PrimaryContactEmail,
	}
	return ClientDetail{Client: c}, nil
}
func (m *mockRepo) UpdateBundle(ctx context.Context, sc scope.Scope, c Client, locations []Location, contacts []Contact) (ClientDetail, error) {
	return ClientDetail{}, nil
}
func (m *mockRepo) Archive(ctx context.Context, sc scope.Scope, id string) error { return nil }
func (m *mockRepo) Restore(ctx context.Context, sc scope.Scope, id string) error { return nil }
func (m *mockRepo) UpdateInternalNotes(ctx context.Context, sc scope.Scope, id, notes string) error {
	return nil
}
func (m *mockRepo) ExistsPrimaryEmail(ctx context.Context, sc scope.Scope, email, exclude string) (bool, error) {
	return false, nil
}

func orgCtx() context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: "u1"})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "org1", UserID: "u1", Role: "owner"})
}

func TestService_Create_ContactRequired(t *testing.T) {
	svc := NewService(&mockRepo{}, ServiceOptions{})
	_, err := svc.Create(orgCtx(), BundleInput{
		ClientType: ClientTypePersona,
		Name:       "Test",
	})
	if err != ErrContactRequired {
		t.Fatalf("expected ErrContactRequired, got %v", err)
	}
}

func TestService_Create_WithPhone(t *testing.T) {
	repo := &mockRepo{}
	svc := NewService(repo, ServiceOptions{})
	_, err := svc.Create(orgCtx(), BundleInput{
		ClientType:          ClientTypePersona,
		Name:                "Test",
		PrimaryContactPhone: "+56912345678",
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.created.Name != "Test" {
		t.Fatalf("unexpected: %+v", repo.created)
	}
}

func TestService_Create_BillingContactUnique(t *testing.T) {
	svc := NewService(&mockRepo{}, ServiceOptions{})
	_, err := svc.Create(orgCtx(), BundleInput{
		ClientType:          ClientTypePersona,
		Name:                "Test",
		PrimaryContactPhone: "1",
		Contacts: []ContactInput{
			{Name: "A", Phone: "2", IsBillingContact: true},
			{Name: "B", Email: "b@test.com", IsBillingContact: true},
		},
	})
	if err != ErrBillingContact {
		t.Fatalf("expected ErrBillingContact, got %v", err)
	}
}

func TestService_Create_PrimaryAndAdditionalBilling(t *testing.T) {
	svc := NewService(&mockRepo{}, ServiceOptions{})
	_, err := svc.Create(orgCtx(), BundleInput{
		ClientType:              ClientTypePersona,
		Name:                    "Test",
		PrimaryContactPhone:     "1",
		PrimaryContactIsBilling: true,
		Contacts: []ContactInput{
			{Name: "A", Phone: "2", IsBillingContact: true},
		},
	})
	if err != ErrBillingContact {
		t.Fatalf("expected ErrBillingContact, got %v", err)
	}
}

func TestService_Create_EmpresaTaxIDRequired(t *testing.T) {
	svc := NewService(&mockRepo{}, ServiceOptions{})
	_, err := svc.Create(orgCtx(), BundleInput{
		ClientType:          ClientTypeEmpresa,
		Name:                "Acme SpA",
		PrimaryContactPhone: "+56912345678",
	})
	if err != ErrTaxIDRequired {
		t.Fatalf("expected ErrTaxIDRequired, got %v", err)
	}
}

func TestPreserveBundleFromExisting_KeepsTaxID(t *testing.T) {
	existing := ClientDetail{
		Client: Client{TaxID: "12345678-5", SourceID: "src1", CustomData: `{"a":1}`},
	}
	in := BundleInput{TaxID: "", SourceID: ""}
	out := preserveBundleFromExisting(existing, in)
	if out.TaxID != "12345678-5" {
		t.Fatalf("tax_id: got %q", out.TaxID)
	}
	if out.SourceID != "src1" {
		t.Fatalf("source_id: got %q", out.SourceID)
	}
}

func TestValidateCountry(t *testing.T) {
	if err := validateCountry("CL"); err != nil {
		t.Fatal(err)
	}
	if err := validateCountry("Chile"); err != ErrInvalidCountry {
		t.Fatalf("expected invalid country, got %v", err)
	}
}
