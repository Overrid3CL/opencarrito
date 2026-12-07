package organization

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// ownerMockRepo simula una organización con miembros y cuenta de owners
// configurables.
type ownerMockRepo struct {
	settingsMockRepo
	members map[string]Member
	owners  int
	updated []string
}

func (m *ownerMockRepo) GetMember(ctx context.Context, orgID, userID string) (Member, error) {
	if mem, ok := m.members[userID]; ok {
		return mem, nil
	}
	return Member{}, ErrNotFound
}

func (m *ownerMockRepo) CountOwners(ctx context.Context, orgID string) (int, error) {
	return m.owners, nil
}

func (m *ownerMockRepo) UpdateMemberRole(ctx context.Context, orgID, userID, role string) error {
	m.updated = append(m.updated, userID+":"+role)
	return nil
}

func newOwnerSvc(owners int) (*Service, *ownerMockRepo) {
	repo := &ownerMockRepo{
		owners: owners,
		members: map[string]Member{
			"owner-1": {UserID: "owner-1", Email: "o1@x.cl", Role: "owner"},
			"admin-1": {UserID: "admin-1", Email: "a1@x.cl", Role: "admin"},
		},
	}
	return NewService(repo, config.Config{Session: config.SessionConfig{Secret: "test"}}, nil), repo
}

func TestUpdateMemberRole_BloqueaDegradarAlUnicoOwner(t *testing.T) {
	svc, repo := newOwnerSvc(1)
	for _, role := range []string{"admin", "member"} {
		err := svc.UpdateMemberRole(context.Background(), "org-1", "owner", "owner-1", role)
		if !errors.Is(err, ErrLastOwner) {
			t.Fatalf("degradar a %s: want ErrLastOwner, got %v", role, err)
		}
	}
	if len(repo.updated) != 0 {
		t.Fatalf("no debió escribir nada: %v", repo.updated)
	}
}

func TestUpdateMemberRole_PermiteDegradarOwnerSiHayOtro(t *testing.T) {
	svc, repo := newOwnerSvc(2)
	if err := svc.UpdateMemberRole(context.Background(), "org-1", "owner", "owner-1", "admin"); err != nil {
		t.Fatalf("con 2 owners debe permitirse: %v", err)
	}
	if len(repo.updated) != 1 || repo.updated[0] != "owner-1:admin" {
		t.Fatalf("updated: %v", repo.updated)
	}
}

func TestUpdateMemberRole_NoOwnersNoConsultaConteo(t *testing.T) {
	svc, repo := newOwnerSvc(1)
	if err := svc.UpdateMemberRole(context.Background(), "org-1", "owner", "admin-1", "member"); err != nil {
		t.Fatalf("cambiar un admin no debe verse afectado: %v", err)
	}
	if len(repo.updated) != 1 {
		t.Fatalf("updated: %v", repo.updated)
	}
}

func TestUpdateSettingsMemberRole_UnicoOwnerRespondaConFlashNo500(t *testing.T) {
	svc, repo := newOwnerSvc(1)
	cfg := config.Config{Session: config.SessionConfig{Secret: "test"}}
	h := NewHandler(svc, cfg, HandlerDeps{})
	repo.org = Organization{ID: "org-1", Name: "Acme", Slug: "acme"}

	form := url.Values{"user_id": {"owner-1"}, "role": {"member"}}
	req := httptest.NewRequest(http.MethodPost, "/settings/members/role", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := authctx.WithUser(req.Context(), authctx.User{ID: "owner-2"})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "org-1", UserID: "owner-2", Role: "owner"})
	rec := httptest.NewRecorder()
	h.UpdateSettingsMemberRole(rec, req.WithContext(ctx))

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("want 303 redirect, got %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/settings/members" {
		t.Fatalf("location: %q", loc)
	}
	if len(repo.updated) != 0 {
		t.Fatalf("no debió cambiar el rol: %v", repo.updated)
	}
}
