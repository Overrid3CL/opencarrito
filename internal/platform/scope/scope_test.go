package scope

import (
	"context"
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

func TestRequireOrg(t *testing.T) {
	if _, err := RequireOrg(context.Background()); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("no user: want ErrUnauthorized, got %v", err)
	}
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: "u1"})
	if _, err := RequireOrg(ctx); !errors.Is(err, ErrNoActiveOrg) {
		t.Fatalf("no org: want ErrNoActiveOrg, got %v", err)
	}
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "o1", UserID: "u1", Role: orgctx.RoleMember})
	sc, err := RequireOrg(ctx)
	if err != nil || sc.UserID != "u1" || sc.OrgID != "o1" || sc.APIKeyID != "" {
		t.Fatalf("session scope: %+v %v", sc, err)
	}
}

func TestRequireOrg_APIKeyActor(t *testing.T) {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: "creator"})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "o1", UserID: "creator", Role: orgctx.RoleAPIKey})
	ctx = authctx.WithAPIKey(ctx, authctx.APIKey{ID: "key-1", Scope: "read"})
	sc, err := RequireOrg(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sc.UserID != "creator" || sc.OrgID != "o1" || sc.APIKeyID != "key-1" {
		t.Fatalf("api key scope: %+v", sc)
	}
}
