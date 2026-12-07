package organization

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/terminology"
	"github.com/google/uuid"
)

// ── Creation ─────────────────────────────────────────────────────────────────

func TestCreateOrg_RejectsAnUnregisteredIndustry(t *testing.T) {
	for _, code := range []string{"taller_barcos", "default", "SALUD", "salud;drop"} {
		repo := &onboardingMockRepo{}
		svc := NewService(repo, config.Config{}, nil)
		_, err := svc.CreateOrg(context.Background(), "Acme", code, "u1")
		if !errors.Is(err, ErrInvalidIndustry) {
			t.Errorf("CreateOrg(%q): err = %v, want ErrInvalidIndustry", code, err)
		}
		if len(repo.orgs) != 0 {
			t.Errorf("CreateOrg(%q) created an organization despite the error", code)
		}
	}
}

func TestCreateOrg_IndustryDefaultsToGeneralAndKeepsAValidOne(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", industry.CodeGeneral},
		{"   ", industry.CodeGeneral},
		{industry.CodeSalud, industry.CodeSalud},
		{" educacion ", industry.CodeEducacion},
	}
	for _, tc := range cases {
		repo := &onboardingMockRepo{}
		svc := NewService(repo, config.Config{}, nil)
		org, err := svc.CreateOrg(context.Background(), "Acme", tc.in, "u1")
		if err != nil {
			t.Fatalf("CreateOrg(%q): %v", tc.in, err)
		}
		if org.IndustryCode != tc.want {
			t.Errorf("CreateOrg(%q): IndustryCode = %q, want %q", tc.in, org.IndustryCode, tc.want)
		}
	}
}

func postOnboarding(h *Handler, body string) *httptest.ResponseRecorder {
	req := withAuth(httptest.NewRequest(http.MethodPost, "/onboarding/organization", strings.NewReader(body)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.CreateOnboardingOrganization(rec, req)
	return rec
}

func TestHandler_Onboarding_InvalidIndustryIsRejectedByTheServer(t *testing.T) {
	repo := &onboardingMockRepo{}
	svc := NewService(repo, config.Config{Session: config.SessionConfig{Secret: "test"}}, nil)
	h := NewHandler(svc, config.Config{Session: config.SessionConfig{Secret: "test"}}, HandlerDeps{})

	rec := postOnboarding(h, "name=Acme&industry_code=taller_barcos")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body=%s", rec.Code, rec.Body.String())
	}
	if len(repo.orgs) != 0 {
		t.Fatal("an organization was created with an unregistered industry")
	}
	// The page repaints with the form error on the industry field.
	if !strings.Contains(rec.Body.String(), "industry_code") {
		t.Fatalf("response does not carry the industry_code error: %s", rec.Body.String())
	}
}

func TestHandler_Onboarding_StoresTheChosenIndustry(t *testing.T) {
	repo := &onboardingMockRepo{}
	svc := NewService(repo, config.Config{Session: config.SessionConfig{Secret: "test"}}, nil)
	h := NewHandler(svc, config.Config{Session: config.SessionConfig{Secret: "test"}}, HandlerDeps{})

	rec := postOnboarding(h, "name=Centro+Sur&industry_code=salud")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303; body=%s", rec.Code, rec.Body.String())
	}
	if len(repo.orgs) != 1 || repo.orgs[0].IndustryCode != industry.CodeSalud {
		t.Fatalf("orgs = %+v, want one organization in salud", repo.orgs)
	}
}

func TestHandler_Onboarding_PageOffersTheRegisteredIndustries(t *testing.T) {
	h := onboardingHandler(t)
	req := withAuth(httptest.NewRequest(http.MethodGet, "/onboarding/organization", nil))
	req.Header.Set("X-Inertia", "true")
	rec := httptest.NewRecorder()
	h.ShowOnboardingOrganization(rec, req)
	body := rec.Body.String()
	for _, code := range industry.Codes() {
		if !strings.Contains(body, `"`+code+`"`) {
			t.Errorf("onboarding props do not include the industry %q: %s", code, body)
		}
	}
}

// ── Update (Settings/General) ────────────────────────────────────────────────

func TestUpdateOrg_IndustryValidationAndUnchangedOnEmpty(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme", IndustryCode: industry.CodeSalud}}
	svc := NewService(repo, config.Config{}, nil)
	ctx := context.Background()

	if _, err := svc.UpdateOrg(ctx, "org-1", OrgUpdate{Name: "Acme", IndustryCode: "taller_barcos"}); !errors.Is(err, ErrInvalidIndustry) {
		t.Fatalf("unregistered industry: err = %v, want ErrInvalidIndustry", err)
	}
	if repo.org.IndustryCode != industry.CodeSalud {
		t.Fatalf("a rejected update changed the industry to %q", repo.org.IndustryCode)
	}

	// "" = field not sent: the industry stays.
	if _, err := svc.UpdateOrg(ctx, "org-1", OrgUpdate{Name: "Acme"}); err != nil {
		t.Fatal(err)
	}
	if repo.org.IndustryCode != industry.CodeSalud {
		t.Fatalf("an update without industry changed it to %q", repo.org.IndustryCode)
	}

	if _, err := svc.UpdateOrg(ctx, "org-1", OrgUpdate{Name: "Acme", IndustryCode: industry.CodeEducacion}); err != nil {
		t.Fatal(err)
	}
	if repo.org.IndustryCode != industry.CodeEducacion {
		t.Fatalf("IndustryCode = %q, want educacion", repo.org.IndustryCode)
	}
}

// postSettingsGeneral sends POST /settings/general through the real permission
// gate (membership + settings.manage) as a member of the given system role.
func postSettingsGeneral(t *testing.T, repo *settingsMockRepo, role string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	cfg := config.Config{Session: config.SessionConfig{Secret: "test"}}
	h := NewHandler(NewService(repo, cfg, nil), cfg, HandlerDeps{})
	secret := []byte("test")
	handler := settingsGate(settingsResolver{role: role}, secret)(http.HandlerFunc(h.UpdateSettingsGeneral))

	req := httptest.NewRequest(http.MethodPost, "/settings/general", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	cookies := httptest.NewRecorder()
	orgcookie.Set(cookies, "org-1", secret, false)
	for _, c := range cookies.Result().Cookies() {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func generalForm(industryCode string) url.Values {
	return url.Values{"name": {"Acme"}, "industry_code": {industryCode}}
}

func TestSettingsGeneral_ChangingTheIndustryRequiresSettingsManage(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme", IndustryCode: industry.CodeGeneral}}

	rec := postSettingsGeneral(t, repo, orgctx.RoleMember, generalForm(industry.CodeSalud))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("member: status = %d, want 403", rec.Code)
	}
	if repo.org.IndustryCode != industry.CodeGeneral {
		t.Fatalf("a member changed the industry to %q", repo.org.IndustryCode)
	}

	for _, role := range []string{orgctx.RoleAdmin, orgctx.RoleOwner} {
		repo.org.IndustryCode = industry.CodeGeneral
		rec = postSettingsGeneral(t, repo, role, generalForm(industry.CodeSalud))
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("%s: status = %d, want 303; body=%s", role, rec.Code, rec.Body.String())
		}
		if repo.org.IndustryCode != industry.CodeSalud {
			t.Fatalf("%s: IndustryCode = %q, want salud", role, repo.org.IndustryCode)
		}
	}
}

func TestSettingsGeneral_UnregisteredIndustryIsRejectedByTheServer(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme", IndustryCode: industry.CodeSalud}}
	rec := postSettingsGeneral(t, repo, orgctx.RoleOwner, generalForm("taller_barcos"))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body=%s", rec.Code, rec.Body.String())
	}
	if repo.org.IndustryCode != industry.CodeSalud {
		t.Fatalf("IndustryCode = %q, want it untouched (salud)", repo.org.IndustryCode)
	}
}

func TestSettingsGeneral_WithoutIndustryFieldKeepsTheIndustry(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme", IndustryCode: industry.CodeEducacion}}
	rec := postSettingsGeneral(t, repo, orgctx.RoleOwner, url.Values{"name": {"Acme Renombrada"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303; body=%s", rec.Code, rec.Body.String())
	}
	if repo.org.IndustryCode != industry.CodeEducacion || repo.org.Name != "Acme Renombrada" {
		t.Fatalf("org = %+v, want the name changed and the industry kept", repo.org)
	}
}

func TestSettingsProps_ExposeTheIndustryAndTheOptions(t *testing.T) {
	cfg := config.Config{Session: config.SessionConfig{Secret: "test"}}
	org := Organization{ID: "org-1", Name: "Acme", Slug: "acme", IndustryCode: "rubro-retirado"}
	h := NewHandler(NewService(&settingsMockRepo{org: org}, cfg, nil), cfg, HandlerDeps{})

	props := h.settingsProps(httptest.NewRequest(http.MethodGet, "/settings/general", nil), org)
	dto, ok := props["org"].(OrgSettingsDTO)
	if !ok {
		t.Fatalf("props[org] has type %T", props["org"])
	}
	if dto.IndustryCode != industry.CodeGeneral {
		t.Fatalf("a retired code must read as the default in the form, got %q", dto.IndustryCode)
	}
	opts, ok := props["industries"].([]IndustryOptionDTO)
	if !ok || len(opts) != len(industry.Codes()) {
		t.Fatalf("props[industries] = %#v", props["industries"])
	}
	for i, code := range industry.Codes() {
		if opts[i].Code != code || opts[i].Label == "" {
			t.Fatalf("option %d = %+v, want code %q with a label", i, opts[i], code)
		}
	}
}

// ── Database: audit, migration, resolver, isolation ──────────────────────────

func TestAudit_ChangingTheIndustryIsRecorded(t *testing.T) {
	f := newAuditFixture(t)
	bg := context.Background()

	// Same industry (and no industry at all): nothing to audit.
	if _, err := f.svc.UpdateOrg(f.ctx, f.org.ID, OrgUpdate{Name: f.org.Name, IndustryCode: industry.CodeGeneral}); err != nil {
		t.Fatal(err)
	}
	if n := len(f.events(t, audit.ActionOrganizationUpdated)); n != 0 {
		t.Fatalf("re-saving the same industry produced %d audit events", n)
	}

	if _, err := f.svc.UpdateOrg(f.ctx, f.org.ID, OrgUpdate{Name: f.org.Name, IndustryCode: industry.CodeSalud}); err != nil {
		t.Fatal(err)
	}
	ev := f.expectOne(t, audit.ActionOrganizationUpdated)
	fields, _ := ev.Metadata["fields"].([]any)
	if len(fields) != 1 || fields[0] != "industry_code" {
		t.Fatalf("fields = %v, want [industry_code]", ev.Metadata["fields"])
	}
	if ev.Metadata["industry_from"] != industry.CodeGeneral || ev.Metadata["industry_to"] != industry.CodeSalud {
		t.Fatalf("metadata = %v, want industry_from=general industry_to=salud", ev.Metadata)
	}

	stored, err := f.svc.GetOrgByID(bg, f.org.ID)
	if err != nil || stored.IndustryCode != industry.CodeSalud {
		t.Fatalf("stored industry = %q (err %v), want salud", stored.IndustryCode, err)
	}

	// An update that does not send the industry leaves it alone.
	if _, err := f.svc.UpdateOrg(f.ctx, f.org.ID, OrgUpdate{Name: f.org.Name, City: "Santiago"}); err != nil {
		t.Fatal(err)
	}
	stored, _ = f.svc.GetOrgByID(bg, f.org.ID)
	if stored.IndustryCode != industry.CodeSalud {
		t.Fatalf("an update without industry reset it to %q", stored.IndustryCode)
	}
}

func TestMigration235_ExistingOrganizationsBecomeGeneral(t *testing.T) {
	repo, db, ctx := setupOrgRepo(t)
	owner := seedUser(t, db)

	legacy := uuid.NewString()
	motos := uuid.NewString()
	fresh := uuid.NewString()
	insert := func(id, code string) {
		t.Helper()
		var err error
		if code == "" { // column default
			_, err = db.Exec(`INSERT INTO organizations (id, name, slug, created_by, created_at, updated_at) VALUES ($1, 'Org', $1, $2, now(), now())`, id, owner)
		} else {
			_, err = db.Exec(`INSERT INTO organizations (id, name, slug, industry_code, created_by, created_at, updated_at) VALUES ($1, 'Org', $1, $2, $3, now(), now())`, id, code, owner)
		}
		if err != nil {
			t.Fatalf("insert org %s: %v", id, err)
		}
		t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM organizations WHERE id = $1`, id) })
	}
	insert(legacy, "default") // what 039 wrote before the registry
	insert(motos, industry.CodeSalud)
	insert(fresh, "") // takes the column default

	// Re-applying is how an upgrade of a database that already had 'default' rows runs.
	if _, err := db.Exec(migration235); err != nil {
		t.Fatalf("apply 235: %v", err)
	}

	want := map[string]string{legacy: industry.CodeGeneral, motos: industry.CodeSalud, fresh: industry.CodeGeneral}
	for id, code := range want {
		org, err := repo.GetOrgByID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if org.IndustryCode != code {
			t.Errorf("org %s: industry = %q, want %q", id, org.IndustryCode, code)
		}
	}
}

// TestResolveMember_CarriesTheIndustry_TerminologyIsolatedPerOrganization checks
// the whole path a request takes: ResolveMember reads the industry of the
// organization, WithTerminology builds the resolver from it, and two
// organizations with different industries never see each other's vocabulary.
func TestResolveMember_CarriesTheIndustry_TerminologyIsolatedPerOrganization(t *testing.T) {
	repo, db, ctx := setupOrgRepo(t)
	user := seedUser(t, db)

	mk := func(code string) Organization {
		t.Helper()
		org, err := repo.CreateOrg(ctx, uuid.NewString(), "Org "+code, "iso-"+uuid.NewString()[:8], code, user)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = db.Exec(`DELETE FROM organizations WHERE id = $1`, org.ID)
			terminology.InvalidateCache(org.ID)
		})
		if _, err := repo.AddMember(ctx, uuid.NewString(), org.ID, user, "owner"); err != nil {
			t.Fatal(err)
		}
		return org
	}
	salud := mk(industry.CodeSalud)
	educ := mk(industry.CodeEducacion)
	general := mk(industry.CodeGeneral)

	serve := func(org Organization) (plural string) {
		t.Helper()
		member, err := repo.ResolveMember(ctx, user, org.ID)
		if err != nil {
			t.Fatal(err)
		}
		if member.IndustryCode != org.IndustryCode {
			t.Fatalf("ResolveMember industry = %q, want %q", member.IndustryCode, org.IndustryCode)
		}
		req := httptest.NewRequest(http.MethodGet, "/clients", nil)
		req = req.WithContext(orgctx.WithOrgMember(req.Context(), member))
		terminology.WithTerminology(terminology.StaticStore{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			plural = terminology.T(r.Context(), terminology.KeyClientPlural)
		})).ServeHTTP(httptest.NewRecorder(), req)
		return plural
	}

	// Interleaved on purpose: the resolver cache must not mix organizations.
	for i := 0; i < 2; i++ {
		if got := serve(salud); got != "Pacientes" {
			t.Fatalf("salud org: %q, want Pacientes", got)
		}
		if got := serve(educ); got != "Estudiantes" {
			t.Fatalf("educacion org: %q, want Estudiantes", got)
		}
		if got := serve(general); got != "Clientes" {
			t.Fatalf("general org: %q, want Clientes", got)
		}
	}

	// Changing the industry reaches the next request.
	if _, err := repo.UpdateOrg(ctx, salud.ID, OrgUpdate{Name: salud.Name, IndustryCode: industry.CodeEducacion}, salud.Slug); err != nil {
		t.Fatal(err)
	}
	terminology.InvalidateCache(salud.ID)
	salud.IndustryCode = industry.CodeEducacion
	if got := serve(salud); got != "Estudiantes" {
		t.Fatalf("after the change: %q, want Estudiantes", got)
	}
}
