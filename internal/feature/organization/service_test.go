package organization

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

type settingsMockRepo struct {
	org Organization
}

func (m *settingsMockRepo) CreateOrg(ctx context.Context, id, name, slug, industryCode, createdBy string) (Organization, error) {
	return Organization{}, ErrNotFound
}
func (m *settingsMockRepo) GetOrgByID(ctx context.Context, id string) (Organization, error) {
	if m.org.ID == id {
		return m.org, nil
	}
	return Organization{}, ErrNotFound
}
func (m *settingsMockRepo) GetOrgBySlug(ctx context.Context, slug string) (Organization, error) {
	if m.org.Slug == slug {
		return m.org, nil
	}
	return Organization{}, ErrNotFound
}
func (m *settingsMockRepo) ListOrgsByUser(ctx context.Context, userID string) ([]Organization, error) {
	return nil, nil
}
func (m *settingsMockRepo) UpdateOrg(ctx context.Context, id string, upd OrgUpdate, slug string) (Organization, error) {
	if m.org.ID != id {
		return Organization{}, ErrNotFound
	}
	m.org.Name = upd.Name
	m.org.LegalName = upd.LegalName
	m.org.TradeName = upd.TradeName
	m.org.AddressLine1 = upd.AddressLine1
	m.org.City = upd.City
	m.org.Province = upd.Province
	m.org.Email = upd.Email
	m.org.Phone = upd.Phone
	if upd.IndustryCode != "" {
		m.org.IndustryCode = upd.IndustryCode
	}
	m.org.Slug = slug
	m.org.UpdatedAt = time.Now().UTC()
	return m.org, nil
}
func (m *settingsMockRepo) UpdateEnabledModules(ctx context.Context, id string, modules []string) (Organization, error) {
	if m.org.ID != id {
		return Organization{}, ErrNotFound
	}
	m.org.EnabledModules = append([]string(nil), modules...)
	m.org.UpdatedAt = time.Now().UTC()
	return m.org, nil
}
func (m *settingsMockRepo) UpdateModuleSettings(ctx context.Context, id string, settings modules.ModuleSettings) (Organization, error) {
	if m.org.ID != id {
		return Organization{}, ErrNotFound
	}
	m.org.ModuleSettings = cloneModuleSettings(settings)
	m.org.UpdatedAt = time.Now().UTC()
	return m.org, nil
}
func (m *settingsMockRepo) DeleteOrg(ctx context.Context, id string) error { return nil }
func (m *settingsMockRepo) AddMember(ctx context.Context, id, orgID, userID, role string) (Member, error) {
	return Member{}, ErrNotFound
}
func (m *settingsMockRepo) GetMember(ctx context.Context, orgID, userID string) (Member, error) {
	return Member{}, ErrNotFound
}
func (m *settingsMockRepo) ListMembers(ctx context.Context, orgID string) ([]Member, error) {
	return nil, nil
}
func (m *settingsMockRepo) UpdateMemberRole(ctx context.Context, orgID, userID, role string) error {
	return nil
}
func (m *settingsMockRepo) RemoveMember(ctx context.Context, orgID, userID string) error { return nil }
func (m *settingsMockRepo) CountOwners(ctx context.Context, orgID string) (int, error)   { return 1, nil }
func (m *settingsMockRepo) CreateInvitation(ctx context.Context, id, orgID, email, role, invitedBy, tokenHash string, expiresAt time.Time) (Invitation, error) {
	return Invitation{}, ErrNotFound
}
func (m *settingsMockRepo) FindInvitationByToken(ctx context.Context, tokenHash string) (Invitation, error) {
	return Invitation{}, ErrNotFound
}
func (m *settingsMockRepo) ListPendingInvitations(ctx context.Context, orgID string) ([]Invitation, error) {
	return nil, nil
}
func (m *settingsMockRepo) AcceptInvitation(ctx context.Context, tokenHash string) (Invitation, error) {
	return Invitation{}, ErrNotFound
}
func (m *settingsMockRepo) RevokeInvitation(ctx context.Context, id, orgID string) error {
	return nil
}
func (m *settingsMockRepo) ResolveMember(ctx context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{}, ErrNotFound
}
func (m *settingsMockRepo) ListTaxRates(ctx context.Context, orgID string) ([]TaxRate, error) {
	return []TaxRate{}, nil
}
func (m *settingsMockRepo) GetTaxRate(ctx context.Context, orgID, id string) (TaxRate, error) {
	return TaxRate{}, ErrNotFound
}
func (m *settingsMockRepo) GetDefaultTaxRate(ctx context.Context, orgID string) (TaxRate, error) {
	return TaxRate{}, ErrNotFound
}
func (m *settingsMockRepo) CreateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error) {
	return tr, nil
}
func (m *settingsMockRepo) UpdateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error) {
	return tr, nil
}
func (m *settingsMockRepo) DeleteTaxRate(ctx context.Context, orgID, id string) error     { return nil }
func (m *settingsMockRepo) SetDefaultTaxRate(ctx context.Context, orgID, id string) error { return nil }
func (m *settingsMockRepo) UpdateOrgLogoPath(ctx context.Context, orgID, logoPath string) (Organization, error) {
	m.org.LogoPath = logoPath
	return m.org, nil
}
func (m *settingsMockRepo) GetOrgLogoPath(ctx context.Context, orgID string) (string, error) {
	return m.org.LogoPath, nil
}

// taxMockRepo permite controlar las tasas existentes y capturar la creada,
// para verificar la lógica de auto-marca de la primera tasa como predeterminada.
type taxMockRepo struct {
	*settingsMockRepo
	existing []TaxRate
	created  TaxRate
}

func (m *taxMockRepo) ListTaxRates(ctx context.Context, orgID string) ([]TaxRate, error) {
	return m.existing, nil
}
func (m *taxMockRepo) CreateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error) {
	m.created = tr
	return tr, nil
}

func TestUpsertTaxRateAutoMarksFirstAsDefault(t *testing.T) {
	repo := &taxMockRepo{settingsMockRepo: &settingsMockRepo{org: Organization{ID: "org-1"}}}
	svc := NewService(repo, config.Config{}, nil)
	ctx := context.Background()

	// Primera tasa sin marcar la casilla: se auto-marca como predeterminada.
	got, err := svc.UpsertTaxRate(ctx, "org-1", "", "IVA", 19, false)
	if err != nil {
		t.Fatalf("UpsertTaxRate: %v", err)
	}
	if !got.IsDefault || !repo.created.IsDefault {
		t.Fatalf("first rate should be default, got=%+v created=%+v", got, repo.created)
	}

	// Con una tasa existente, una nueva sin marcar NO se vuelve predeterminada.
	repo.existing = []TaxRate{{ID: "t1", OrgID: "org-1", Name: "IVA", Percent: 19, IsDefault: true}}
	got2, err := svc.UpsertTaxRate(ctx, "org-1", "", "Exento", 0, false)
	if err != nil {
		t.Fatalf("UpsertTaxRate 2: %v", err)
	}
	if got2.IsDefault || repo.created.IsDefault {
		t.Fatalf("second rate should not auto-default, got=%+v created=%+v", got2, repo.created)
	}
}

func TestUpdateOrgPersistsLegalName(t *testing.T) {
	repo := &settingsMockRepo{
		org: Organization{ID: "org-1", Name: "Acme", Slug: "acme", LegalName: ""},
	}
	svc := NewService(repo, config.Config{}, nil)
	updated, err := svc.UpdateOrg(context.Background(), "org-1", OrgUpdate{Name: "Acme SA", LegalName: "Acme SpA"})
	if err != nil {
		t.Fatalf("UpdateOrg: %v", err)
	}
	if updated.LegalName != "Acme SpA" {
		t.Fatalf("legal name: got %q want Acme SpA", updated.LegalName)
	}
	if repo.org.LegalName != "Acme SpA" {
		t.Fatalf("repo legal name: got %q", repo.org.LegalName)
	}
}

func TestUpdateOrgRejectsLongLegalName(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme"}}
	svc := NewService(repo, config.Config{}, nil)
	long := string(make([]byte, 121))
	_, err := svc.UpdateOrg(context.Background(), "org-1", OrgUpdate{Name: "Acme", LegalName: long})
	if err == nil {
		t.Fatal("expected error for long legal name")
	}
	if !errors.Is(err, ErrInvalidLegalName) {
		t.Fatalf("expected ErrInvalidLegalName, got %v", err)
	}
}

func TestSetModuleEnabledRejectsUnknown(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme"}}
	svc := NewService(repo, config.Config{}, nil)
	_, err := svc.SetModuleEnabled(context.Background(), "org-1", "unknown", true)
	if !errors.Is(err, ErrInvalidModule) {
		t.Fatalf("expected ErrInvalidModule, got %v", err)
	}
}

func TestSetModuleFlagRejectsUnknown(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme"}}
	svc := NewService(repo, config.Config{}, nil)
	_, err := svc.SetModuleFlag(context.Background(), "org-1", "unknown_module", "unknown", true)
	if !errors.Is(err, ErrInvalidModuleFlag) {
		t.Fatalf("expected ErrInvalidModuleFlag, got %v", err)
	}
}
