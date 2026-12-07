package organization

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/security"
)

func init() {
	_ = inertia.Init(config.Config{Session: config.SessionConfig{Secret: "test"}})
}

type onboardingMockRepo struct {
	orgs    []Organization
	members []Member
}

func (m *onboardingMockRepo) CreateOrg(ctx context.Context, id, name, slug, industryCode, createdBy string) (Organization, error) {
	o := Organization{ID: id, Name: name, Slug: slug, IndustryCode: industryCode, CreatedBy: createdBy, CreatedAt: time.Now().UTC()}
	m.orgs = append(m.orgs, o)
	return o, nil
}

func (m *onboardingMockRepo) GetOrgByID(ctx context.Context, id string) (Organization, error) {
	for _, o := range m.orgs {
		if o.ID == id {
			return o, nil
		}
	}
	return Organization{}, ErrNotFound
}

func (m *onboardingMockRepo) GetOrgBySlug(ctx context.Context, slug string) (Organization, error) {
	return Organization{}, ErrNotFound
}

func (m *onboardingMockRepo) ListOrgsByUser(ctx context.Context, userID string) ([]Organization, error) {
	var out []Organization
	for _, mem := range m.members {
		if mem.UserID != userID {
			continue
		}
		for _, o := range m.orgs {
			if o.ID == mem.OrganizationID {
				out = append(out, o)
			}
		}
	}
	return out, nil
}

func (m *onboardingMockRepo) UpdateOrg(ctx context.Context, id string, upd OrgUpdate, slug string) (Organization, error) {
	return Organization{}, ErrNotFound
}

func (m *onboardingMockRepo) UpdateEnabledModules(ctx context.Context, id string, modules []string) (Organization, error) {
	return Organization{}, ErrNotFound
}

func (m *onboardingMockRepo) UpdateModuleSettings(ctx context.Context, id string, settings modules.ModuleSettings) (Organization, error) {
	return Organization{}, ErrNotFound
}

func (m *onboardingMockRepo) DeleteOrg(ctx context.Context, id string) error { return nil }

func (m *onboardingMockRepo) AddMember(ctx context.Context, id, orgID, userID, role string) (Member, error) {
	mem := Member{ID: id, OrganizationID: orgID, UserID: userID, Role: role, CreatedAt: time.Now().UTC()}
	m.members = append(m.members, mem)
	return mem, nil
}

func (m *onboardingMockRepo) GetMember(ctx context.Context, orgID, userID string) (Member, error) {
	return Member{}, ErrNotFound
}

func (m *onboardingMockRepo) ListMembers(ctx context.Context, orgID string) ([]Member, error) {
	return nil, nil
}

func (m *onboardingMockRepo) UpdateMemberRole(ctx context.Context, orgID, userID, role string) error {
	return nil
}

func (m *onboardingMockRepo) RemoveMember(ctx context.Context, orgID, userID string) error {
	return nil
}

func (m *onboardingMockRepo) CountOwners(ctx context.Context, orgID string) (int, error) {
	return 1, nil
}

func (m *onboardingMockRepo) CreateInvitation(ctx context.Context, id, orgID, email, role, invitedBy, tokenHash string, expiresAt time.Time) (Invitation, error) {
	return Invitation{}, ErrNotFound
}

func (m *onboardingMockRepo) FindInvitationByToken(ctx context.Context, tokenHash string) (Invitation, error) {
	return Invitation{}, ErrNotFound
}

func (m *onboardingMockRepo) ListPendingInvitations(ctx context.Context, orgID string) ([]Invitation, error) {
	return nil, nil
}

func (m *onboardingMockRepo) AcceptInvitation(ctx context.Context, tokenHash string) (Invitation, error) {
	return Invitation{}, ErrNotFound
}

func (m *onboardingMockRepo) RevokeInvitation(ctx context.Context, id, orgID string) error {
	return nil
}

func (m *onboardingMockRepo) ResolveMember(ctx context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	for _, mem := range m.members {
		if mem.UserID == userID && mem.OrganizationID == orgID {
			for _, o := range m.orgs {
				if o.ID == orgID {
					return orgctx.OrgMember{OrgID: orgID, OrgName: o.Name, OrgSlug: o.Slug, IndustryCode: o.IndustryCode, UserID: userID, Role: mem.Role}, nil
				}
			}
		}
	}
	return orgctx.OrgMember{}, ErrNotFound
}

func (m *onboardingMockRepo) ListTaxRates(ctx context.Context, orgID string) ([]TaxRate, error) {
	return nil, nil
}
func (m *onboardingMockRepo) GetTaxRate(ctx context.Context, orgID, id string) (TaxRate, error) {
	return TaxRate{}, ErrNotFound
}
func (m *onboardingMockRepo) GetDefaultTaxRate(ctx context.Context, orgID string) (TaxRate, error) {
	return TaxRate{}, ErrNotFound
}
func (m *onboardingMockRepo) CreateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error) {
	return tr, nil
}
func (m *onboardingMockRepo) UpdateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error) {
	return tr, nil
}
func (m *onboardingMockRepo) DeleteTaxRate(ctx context.Context, orgID, id string) error { return nil }
func (m *onboardingMockRepo) SetDefaultTaxRate(ctx context.Context, orgID, id string) error {
	return nil
}
func (m *onboardingMockRepo) UpdateOrgLogoPath(ctx context.Context, orgID, logoPath string) (Organization, error) {
	return Organization{}, ErrNotFound
}
func (m *onboardingMockRepo) GetOrgLogoPath(ctx context.Context, orgID string) (string, error) {
	return "", nil
}

func onboardingHandler(t *testing.T) *Handler {
	t.Helper()
	repo := &onboardingMockRepo{}
	svc := NewService(repo, config.Config{Session: config.SessionConfig{Secret: "test"}}, nil)
	return NewHandler(svc, config.Config{Session: config.SessionConfig{Secret: "test"}}, HandlerDeps{})
}

func withAuth(req *http.Request) *http.Request {
	ctx := authctx.WithUser(req.Context(), authctx.User{ID: "u1", Email: "u@test.com"})
	ctx = security.ContextWithToken(ctx, "csrf")
	return req.WithContext(ctx)
}

func TestHandler_ShowOnboardingOrganization_NoOrgs(t *testing.T) {
	h := onboardingHandler(t)
	req := withAuth(httptest.NewRequest(http.MethodGet, "/onboarding/organization", nil))
	rec := httptest.NewRecorder()
	h.ShowOnboardingOrganization(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Onboarding/CreateOrganization") && !strings.Contains(rec.Body.String(), `id="app"`) {
		t.Fatal("expected onboarding page")
	}
}

func TestHandler_ShowOnboardingOrganization_SkipsWhenHasOrg(t *testing.T) {
	repo := &onboardingMockRepo{
		orgs:    []Organization{{ID: "org1", Name: "Acme", Slug: "acme"}},
		members: []Member{{ID: "m1", OrganizationID: "org1", UserID: "u1", Role: "owner"}},
	}
	svc := NewService(repo, config.Config{}, nil)
	h := NewHandler(svc, config.Config{}, HandlerDeps{})
	req := withAuth(httptest.NewRequest(http.MethodGet, "/onboarding/organization", nil))
	rec := httptest.NewRecorder()
	h.ShowOnboardingOrganization(rec, req)
	if rec.Code != http.StatusSeeOther && rec.Code != http.StatusFound {
		t.Fatalf("status=%d want redirect", rec.Code)
	}
}

func TestHandler_CreateOnboardingOrganization_CreatesOrgAndRedirects(t *testing.T) {
	h := onboardingHandler(t)
	body := "name=Mi+Taller&industry_code=general"
	req := withAuth(httptest.NewRequest(http.MethodPost, "/onboarding/organization", strings.NewReader(body)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.CreateOnboardingOrganization(rec, req)
	if rec.Code != http.StatusSeeOther && rec.Code != http.StatusFound {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	loc := rec.Header().Get("Location")
	if loc != "/clients" {
		t.Fatalf("location=%q want /clients", loc)
	}
	foundCookie := false
	for _, c := range rec.Result().Cookies() {
		if c.Name == "opencarrito_active_org" && c.Value != "" {
			foundCookie = true
		}
	}
	if !foundCookie {
		t.Fatal("expected active org cookie")
	}
}
