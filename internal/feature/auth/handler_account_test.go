package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

func TestShowAccount_requiresAuth(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, nil, noopAuditLogger{}, nil, testConfig())
	cfg := testConfig()
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	wos := &WorkOSAuthenticator{} // mock WorkOS
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, wos)

	req := httptest.NewRequest(http.MethodGet, "/account", nil)
	rec := httptest.NewRecorder()
	h.ShowAccount(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want redirect", rec.Code)
	}
}

func TestUpdateDisplayName(t *testing.T) {
	repo := newMockRepo()
	u, _ := repo.Create(context.Background(), "b@test.com", "hash", true)
	svc := NewService(repo, nil, noopAuditLogger{}, nil, testConfig())
	if err := svc.UpdateDisplayName(context.Background(), u.ID, "Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.FindByID(context.Background(), u.ID)
	if got.DisplayName != "Ada Lovelace" {
		t.Fatalf("display_name = %q", got.DisplayName)
	}
}
