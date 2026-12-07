package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/security"
)

func init() {
	_ = inertia.Init(config.Config{})
}

func testCfg() config.Config { return config.Config{} }

func withAuthOrg(req *http.Request) *http.Request {
	ctx := authctx.WithUser(req.Context(), authctx.User{ID: "u1"})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "org1", UserID: "u1", Role: "owner"})
	ctx = security.ContextWithToken(ctx, "test-token")
	return req.WithContext(ctx)
}

func TestHandler_List_FullPage(t *testing.T) {
	repo := &mockRepo{}
	svc := NewService(repo, ServiceOptions{})
	h := NewHandler(svc, nil, testCfg())
	req := withAuthOrg(httptest.NewRequest(http.MethodGet, "/clients", nil))
	rec := httptest.NewRecorder()
	h.List(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Clients/Index") && !strings.Contains(rec.Body.String(), `id="app"`) {
		t.Fatal("expected inertia page")
	}
}

func TestHandler_Create_NoContact(t *testing.T) {
	repo := &mockRepo{}
	svc := NewService(repo, ServiceOptions{})
	h := NewHandler(svc, nil, testCfg())
	body := `bundle={"client_type":"persona_natural","name":"Sin contacto"}`
	req := withAuthOrg(httptest.NewRequest(http.MethodPost, "/clients", strings.NewReader(body)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status: got %d", rec.Code)
	}
}

func TestAppliedSort(t *testing.T) {
	cases := []struct {
		name string
		f    Filter
		want ListSortDTO
	}{
		{"columna válida asc", Filter{Sort: "name", SortDir: "asc"}, ListSortDTO{By: "name", Dir: "asc"}},
		{"dirección rara es desc", Filter{Sort: "activity", SortDir: "x"}, ListSortDTO{By: "activity", Dir: "desc"}},
		{"columna desconocida cae al orden por defecto", Filter{Sort: "password", SortDir: "asc"}, ListSortDTO{}},
		{"sin orden", Filter{}, ListSortDTO{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := appliedSort(tc.f); got != tc.want {
				t.Errorf("appliedSort = %+v, want %+v", got, tc.want)
			}
		})
	}
}
