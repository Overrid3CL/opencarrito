package apikey

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
)

func newTestService() (*Service, *memRepo, *time.Time) {
	repo := newMemRepo()
	svc := NewService(repo)
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })
	return svc, repo, &now
}

func TestService_Create_StoresHashNeverPlaintext(t *testing.T) {
	svc, repo, now := newTestService()
	exp := now.Add(24 * time.Hour)
	got, err := svc.Create(ctxFor("org1", "u1", "owner"), CreateInput{Name: "  Integración ERP ", Scope: ScopeReadWrite, ExpiresAt: &exp})
	if err != nil {
		t.Fatal(err)
	}
	if got.Plaintext == "" || !LooksLikeKey(got.Plaintext) {
		t.Fatalf("plaintext key missing or malformed: %q", got.Plaintext)
	}
	if got.Key.Name != "Integración ERP" || got.Key.OrgID != "org1" || got.Key.CreatedBy != "u1" || got.Key.Scope != ScopeReadWrite {
		t.Fatalf("unexpected key: %+v", got.Key)
	}
	if got.Key.Prefix != got.Plaintext[:11] {
		t.Fatalf("prefix mismatch: %q vs %q", got.Key.Prefix, got.Plaintext)
	}
	stored := repo.hashes[got.Key.ID]
	if stored != HashKey(got.Plaintext) {
		t.Fatalf("stored hash must be SHA-256 of the key")
	}
	for _, v := range []string{stored, got.Key.Prefix, got.Key.Name} {
		if v == got.Plaintext {
			t.Fatal("plaintext must not be persisted in any column")
		}
	}
	// The listing never exposes the secret.
	keys, err := svc.List(ctxFor("org1", "u1", "admin"))
	if err != nil || len(keys) != 1 {
		t.Fatalf("list: %v %v", keys, err)
	}
	if strings.Contains(keys[0].Prefix+keys[0].Name, got.Plaintext) {
		t.Fatal("list leaks the key")
	}
}

func TestService_Create_Validation(t *testing.T) {
	svc, _, now := newTestService()
	ctx := ctxFor("org1", "u1", "owner")
	past := now.Add(-time.Minute)
	cases := []struct {
		name string
		in   CreateInput
		want error
	}{
		{"empty name", CreateInput{Name: "  ", Scope: ScopeRead}, ErrInvalidName},
		{"long name", CreateInput{Name: strings.Repeat("x", 81), Scope: ScopeRead}, ErrInvalidName},
		{"bad scope", CreateInput{Name: "k", Scope: "admin"}, ErrInvalidScope},
		{"empty scope", CreateInput{Name: "k"}, ErrInvalidScope},
		{"past expiry", CreateInput{Name: "k", Scope: ScopeRead, ExpiresAt: &past}, ErrInvalidExpiry},
	}
	for _, tc := range cases {
		if _, err := svc.Create(ctx, tc.in); !errors.Is(err, tc.want) {
			t.Errorf("%s: want %v, got %v", tc.name, tc.want, err)
		}
	}
	if _, err := svc.Create(ctx, CreateInput{Name: strings.Repeat("ñ", 80), Scope: ScopeRead}); err != nil {
		t.Fatalf("80 multibyte chars must be accepted: %v", err)
	}
}

func TestService_Management_RolesAndContext(t *testing.T) {
	svc, _, _ := newTestService()
	for _, role := range []string{"owner", "admin"} {
		if _, err := svc.Create(ctxFor("org1", "u1", role), CreateInput{Name: "k", Scope: ScopeRead}); err != nil {
			t.Fatalf("%s must manage keys: %v", role, err)
		}
	}
	member := ctxFor("org1", "u2", "member")
	if _, err := svc.Create(member, CreateInput{Name: "k", Scope: ScopeRead}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member create: want ErrForbidden, got %v", err)
	}
	if _, err := svc.List(member); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member list: want ErrForbidden, got %v", err)
	}
	if err := svc.Revoke(member, "x"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member revoke: want ErrForbidden, got %v", err)
	}
	// An API-key request can never manage keys, even carrying an admin-like role.
	keyCtx := authctx.WithAPIKey(ctxFor("org1", "u1", "admin"), authctx.APIKey{ID: "k1", Scope: ScopeReadWrite})
	if _, err := svc.Create(keyCtx, CreateInput{Name: "k", Scope: ScopeRead}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("api key actor must not manage keys, got %v", err)
	}
	if _, err := svc.List(context.Background()); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("no user: want ErrUnauthorized, got %v", err)
	}
	if _, err := svc.List(authctx.WithUser(context.Background(), authctx.User{ID: "u1"})); !errors.Is(err, ErrOrgRequired) {
		t.Fatalf("no org: want ErrOrgRequired, got %v", err)
	}
}

func TestService_Revoke_OrgScopedAndIdempotent(t *testing.T) {
	svc, _, _ := newTestService()
	a, _ := svc.Create(ctxFor("orgA", "uA", "owner"), CreateInput{Name: "a", Scope: ScopeRead})

	if err := svc.Revoke(ctxFor("orgB", "uB", "owner"), a.Key.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoking another org's key: want ErrNotFound, got %v", err)
	}
	if err := svc.Revoke(ctxFor("orgA", "uA", "owner"), a.Key.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Revoke(ctxFor("orgA", "uA", "owner"), a.Key.ID); err != nil {
		t.Fatalf("revoke must be idempotent: %v", err)
	}
	if _, err := svc.Authenticate(context.Background(), a.Plaintext); !errors.Is(err, ErrKeyRevoked) {
		t.Fatalf("revoked key: want ErrKeyRevoked, got %v", err)
	}
}

func TestService_Authenticate(t *testing.T) {
	svc, repo, now := newTestService()
	ctx := ctxFor("org1", "creator", "owner")

	ok, _ := svc.Create(ctx, CreateInput{Name: "ok", Scope: ScopeReadWrite})
	p, err := svc.Authenticate(context.Background(), ok.Plaintext)
	if err != nil {
		t.Fatal(err)
	}
	if p.OrgID != "org1" || p.ActorUserID != "creator" || p.Scope != ScopeReadWrite || p.KeyID != ok.Key.ID || !p.CanWrite() {
		t.Fatalf("unexpected principal: %+v", p)
	}

	if _, err := svc.Authenticate(context.Background(), ""); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("empty: %v", err)
	}
	other, _, _, _ := GenerateKey()
	if _, err := svc.Authenticate(context.Background(), other); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("unknown well-formed key: want ErrInvalidKey, got %v", err)
	}
	if _, err := svc.Authenticate(context.Background(), "Bearer "+ok.Plaintext); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("garbage: %v", err)
	}

	// Expired: advance the clock past expiry.
	exp := now.Add(time.Hour)
	short, _ := svc.Create(ctx, CreateInput{Name: "short", Scope: ScopeRead, ExpiresAt: &exp})
	if _, err := svc.Authenticate(context.Background(), short.Plaintext); err != nil {
		t.Fatalf("not yet expired: %v", err)
	}
	later := now.Add(2 * time.Hour)
	svc.SetClock(func() time.Time { return later })
	if _, err := svc.Authenticate(context.Background(), short.Plaintext); !errors.Is(err, ErrKeyExpired) {
		t.Fatalf("expired: want ErrKeyExpired, got %v", err)
	}

	// Creator lost owner/admin: the key stops working.
	svc.SetClock(func() time.Time { return *now })
	repo.inactive[ok.Key.ID] = true
	if _, err := svc.Authenticate(context.Background(), ok.Plaintext); !errors.Is(err, ErrKeyRevoked) {
		t.Fatalf("creator no longer admin: want ErrKeyRevoked, got %v", err)
	}
}

func TestService_Authenticate_LastUsedThrottled(t *testing.T) {
	svc, repo, now := newTestService()
	k, _ := svc.Create(ctxFor("org1", "u1", "owner"), CreateInput{Name: "k", Scope: ScopeRead})

	cur := *now
	svc.SetClock(func() time.Time { return cur })
	for i := 0; i < 50; i++ {
		if _, err := svc.Authenticate(context.Background(), k.Plaintext); err != nil {
			t.Fatal(err)
		}
	}
	if repo.touchCalls != 1 {
		t.Fatalf("50 requests inside a minute must write last_used_at once, got %d", repo.touchCalls)
	}
	cur = cur.Add(30 * time.Second)
	_, _ = svc.Authenticate(context.Background(), k.Plaintext)
	if repo.touchCalls != 1 {
		t.Fatalf("30s later: still throttled, got %d writes", repo.touchCalls)
	}
	cur = cur.Add(31 * time.Second)
	_, _ = svc.Authenticate(context.Background(), k.Plaintext)
	if repo.touchCalls != 2 {
		t.Fatalf("after a minute: one more write expected, got %d", repo.touchCalls)
	}
	// A failing write never breaks authentication.
	repo.touchErr = errors.New("db down")
	cur = cur.Add(2 * time.Minute)
	if _, err := svc.Authenticate(context.Background(), k.Plaintext); err != nil {
		t.Fatalf("touch failure must not fail auth: %v", err)
	}
}

func TestKey_StatusAt(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	cases := []struct {
		name string
		k    Key
		want string
	}{
		{"active", Key{}, StatusActive},
		{"active with future expiry", Key{ExpiresAt: &future}, StatusActive},
		{"expired", Key{ExpiresAt: &past}, StatusExpired},
		{"revoked", Key{RevokedAt: &past}, StatusRevoked},
		{"revoked wins over expired", Key{RevokedAt: &past, ExpiresAt: &past}, StatusRevoked},
		{"expires exactly now", Key{ExpiresAt: &now}, StatusExpired},
	}
	for _, tc := range cases {
		if got := tc.k.StatusAt(now); got != tc.want {
			t.Errorf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
}
