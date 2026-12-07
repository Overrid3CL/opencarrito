package publiclink

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	plink "github.com/Overrid3CL/opencarrito/internal/platform/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// memRepo is an in-memory Repository for unit tests (no database). It only ever
// stores the token HASH, like the real table.
type memRepo struct {
	mu       sync.Mutex
	links    map[string]Link
	hashes   map[string]string // id -> hash
	orgNames map[string]string
	touches  int
}

func newMemRepo() *memRepo {
	return &memRepo{links: map[string]Link{}, hashes: map[string]string{}, orgNames: map[string]string{}}
}

func (m *memRepo) Create(_ context.Context, l Link, hash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.links[l.ID] = l
	m.hashes[l.ID] = hash
	return nil
}

func (m *memRepo) ListActive(_ context.Context, sc scope.Scope, rt, rid string, now time.Time) ([]Link, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Link
	for _, l := range m.links {
		if l.OrgID == sc.OrgID && l.ResourceType == rt && l.ResourceID == rid && l.StatusAt(now) == StatusActive {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *memRepo) CountActive(ctx context.Context, sc scope.Scope, rt, rid string, now time.Time) (int, error) {
	l, err := m.ListActive(ctx, sc, rt, rid, now)
	return len(l), err
}

func (m *memRepo) Revoke(_ context.Context, sc scope.Scope, id string, at time.Time) (Link, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.links[id]
	if !ok || l.OrgID != sc.OrgID {
		return Link{}, false, ErrNotFound
	}
	if l.RevokedAt != nil {
		return l, false, nil
	}
	l.RevokedAt = &at
	m.links[id] = l
	return l, true, nil
}

func (m *memRepo) FindByHash(_ context.Context, hash string) (Link, string, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, h := range m.hashes {
		if h == hash {
			l := m.links[id]
			return l, h, m.orgNames[l.OrgID], nil
		}
	}
	return Link{}, "", "", ErrNotFound
}

func (m *memRepo) Touch(_ context.Context, id string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	l := m.links[id]
	l.LastUsedAt = &at
	l.UseCount++
	m.links[id] = l
	m.touches++
	return nil
}

// fakeResolver knows a fixed set of resources, each owned by one organization.
type fakeResolver struct {
	owners  map[string]string // resourceID -> orgID
	renders int
	gone    bool
}

func (*fakeResolver) Type() string { return "doc" }

func (f *fakeResolver) Lookup(_ context.Context, sc scope.Scope, id string) (string, error) {
	if f.owners[id] != sc.OrgID {
		return "", ErrNotFound
	}
	return "Doc " + id, nil
}

func (f *fakeResolver) Render(_ context.Context, l Link) (Page, error) {
	f.renders++
	if f.gone || f.owners[l.ResourceID] != l.OrgID {
		return Page{}, ErrResourceUnavailable
	}
	return Page{Component: "PublicLink/Doc", Props: map[string]any{"title": "Doc " + l.ResourceID}}, nil
}

func ctxFor(orgID, userID, role string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: role})
}

type fixture struct {
	svc  *Service
	repo *memRepo
	res  *fakeResolver
	now  time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	repo := newMemRepo()
	repo.orgNames["orgA"] = "Org A"
	repo.orgNames["orgB"] = "Org B"
	res := &fakeResolver{owners: map[string]string{"docA": "orgA", "docB": "orgB"}}
	svc := NewService(repo, Options{BaseURL: "https://app.test/", MaxDays: 30})
	svc.MustRegisterResolver(res)
	f := &fixture{svc: svc, repo: repo, res: res, now: time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)}
	svc.SetClock(func() time.Time { return f.now })
	return f
}

func (f *fixture) create(t *testing.T, resourceID, duration string) CreatedLink {
	t.Helper()
	c, err := f.svc.Create(ctxFor("orgA", "u1", "admin"), CreateInput{ResourceType: "doc", ResourceID: resourceID, Duration: duration})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return c
}

func TestCreate_StoresOnlyTheHashAndReturnsURL(t *testing.T) {
	f := newFixture(t)
	c := f.create(t, "docA", "7d")

	if !strings.HasPrefix(c.URL, "https://app.test/p/") || !strings.HasSuffix(c.URL, c.Token) {
		t.Fatalf("url = %q", c.URL)
	}
	if got := f.repo.hashes[c.Link.ID]; got != plink.Hash(c.Token) {
		t.Fatalf("stored hash %q is not the hash of the token", got)
	}
	// Nothing the repository holds contains the raw token.
	for id, l := range f.repo.links {
		for _, s := range []string{id, l.OrgID, l.ResourceType, l.ResourceID, l.CreatedBy, f.repo.hashes[id]} {
			if strings.Contains(s, c.Token) {
				t.Fatalf("the raw token was persisted: %q", s)
			}
		}
	}
	if want := f.now.Add(7 * 24 * time.Hour); !c.Link.ExpiresAt.Equal(want) {
		t.Fatalf("expires %v want %v", c.Link.ExpiresAt, want)
	}
}

func TestCreate_Validation(t *testing.T) {
	f := newFixture(t)
	ctx := ctxFor("orgA", "u1", "owner")
	cases := []struct {
		name string
		in   CreateInput
		want error
	}{
		{"unknown type", CreateInput{ResourceType: "nope", ResourceID: "docA", Duration: "7d"}, ErrUnknownResourceType},
		{"empty id", CreateInput{ResourceType: "doc", ResourceID: " ", Duration: "7d"}, ErrNotFound},
		{"missing resource", CreateInput{ResourceType: "doc", ResourceID: "ghost", Duration: "7d"}, ErrNotFound},
		{"resource of another org", CreateInput{ResourceType: "doc", ResourceID: "docB", Duration: "7d"}, ErrNotFound},
		{"free-form duration", CreateInput{ResourceType: "doc", ResourceID: "docA", Duration: "9999d"}, ErrInvalidDuration},
		{"empty duration", CreateInput{ResourceType: "doc", ResourceID: "docA", Duration: ""}, ErrInvalidDuration},
		{"above the maximum", CreateInput{ResourceType: "doc", ResourceID: "docA", Duration: "90d"}, ErrInvalidDuration},
	}
	for _, tc := range cases {
		if _, err := f.svc.Create(ctx, tc.in); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
	if len(f.repo.links) != 0 {
		t.Fatalf("rejected requests created %d links", len(f.repo.links))
	}
}

func TestCreate_MaxActivePerResource(t *testing.T) {
	f := newFixture(t)
	for i := 0; i < MaxActivePerResource; i++ {
		f.create(t, "docA", "1d")
	}
	_, err := f.svc.Create(ctxFor("orgA", "u1", "admin"), CreateInput{ResourceType: "doc", ResourceID: "docA", Duration: "1d"})
	if !errors.Is(err, ErrTooManyLinks) {
		t.Fatalf("err = %v, want ErrTooManyLinks", err)
	}
}

func TestManagement_RequiresPermission(t *testing.T) {
	f := newFixture(t)
	c := f.create(t, "docA", "7d")
	in := CreateInput{ResourceType: "doc", ResourceID: "docA", Duration: "7d"}

	member := ctxFor("orgA", "u2", orgctx.RoleMember)
	if _, err := f.svc.Create(member, in); !errors.Is(err, ErrForbidden) {
		t.Errorf("member create: %v", err)
	}
	if _, err := f.svc.ListForResource(member, "doc", "docA"); !errors.Is(err, ErrForbidden) {
		t.Errorf("member list: %v", err)
	}
	if err := f.svc.Revoke(member, c.Link.ID); !errors.Is(err, ErrForbidden) {
		t.Errorf("member revoke: %v", err)
	}
	// An API key never manages links, whatever its role says.
	keyCtx := authctx.WithAPIKey(ctxFor("orgA", "u1", "owner"), authctx.APIKey{ID: "k1"})
	if _, err := f.svc.Create(keyCtx, in); !errors.Is(err, ErrForbidden) {
		t.Errorf("api key create: %v", err)
	}
	// No session at all.
	if _, err := f.svc.Create(context.Background(), in); !errors.Is(err, scope.ErrUnauthorized) {
		t.Errorf("anonymous create: %v", err)
	}
	for _, role := range []string{orgctx.RoleOwner, orgctx.RoleAdmin} {
		if _, err := f.svc.ListForResource(ctxFor("orgA", "u3", role), "doc", "docA"); err != nil {
			t.Errorf("%s list: %v", role, err)
		}
	}
}

func TestListAndRevoke_AreScopedToTheOrganization(t *testing.T) {
	f := newFixture(t)
	c := f.create(t, "docA", "7d")
	ctxB := ctxFor("orgB", "ub", "owner")

	links, err := f.svc.ListForResource(ctxB, "doc", "docA")
	if err != nil || len(links) != 0 {
		t.Fatalf("org B listing org A's resource: %v %v", links, err)
	}
	if err := f.svc.Revoke(ctxB, c.Link.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("org B revoking org A's link: %v", err)
	}
	if _, err := f.svc.Resolve(context.Background(), c.Token); err != nil {
		t.Fatalf("org A's link must still work: %v", err)
	}
}

func TestResolve_EveryDeadLinkAnswersTheSame(t *testing.T) {
	f := newFixture(t)
	ctxA := ctxFor("orgA", "u1", "admin")
	live := f.create(t, "docA", "7d")

	expired := f.create(t, "docA", "1d")
	revoked := f.create(t, "docA", "7d")
	if err := f.svc.Revoke(ctxA, revoked.Link.ID); err != nil {
		t.Fatal(err)
	}
	unknown, _, _ := plink.Mint()

	if _, err := f.svc.Resolve(context.Background(), live.Token); err != nil {
		t.Fatalf("live link: %v", err)
	}
	// Time passes: the 1-day link dies, the 7-day one does not.
	f.now = f.now.Add(36 * time.Hour)
	if _, err := f.svc.Resolve(context.Background(), live.Token); err != nil {
		t.Fatalf("7d link after 36h: %v", err)
	}

	for name, tok := range map[string]string{
		"expired":   expired.Token,
		"revoked":   revoked.Token,
		"unknown":   unknown,
		"garbage":   "not-a-token",
		"empty":     "",
		"too long":  live.Token + live.Token,
		"hash form": plink.Hash(live.Token), // the stored hash is not a credential
	} {
		page, err := f.svc.Resolve(context.Background(), tok)
		if !errors.Is(err, ErrUnavailable) || err != ErrUnavailable {
			t.Errorf("%s: err = %v, want exactly ErrUnavailable", name, err)
		}
		if page.Component != "" || page.Props != nil {
			t.Errorf("%s: a dead link returned page data: %+v", name, page)
		}
	}
}

func TestResolve_RecordsUsage(t *testing.T) {
	f := newFixture(t)
	c := f.create(t, "docA", "7d")
	page, err := f.svc.Resolve(context.Background(), c.Token)
	if err != nil {
		t.Fatal(err)
	}
	if page.Component != "PublicLink/Doc" || page.Props["title"] != "Doc docA" {
		t.Fatalf("page = %+v", page)
	}
	meta, _ := page.Props["publicLink"].(map[string]any)
	if meta["organizationName"] != "Org A" || meta["expiresAt"] != c.Link.ExpiresAt.Format(time.RFC3339) {
		t.Fatalf("publicLink meta = %v", meta)
	}
	if _, err := f.svc.Resolve(context.Background(), c.Token); err != nil {
		t.Fatal(err)
	}
	if l := f.repo.links[c.Link.ID]; l.UseCount != 2 || l.LastUsedAt == nil {
		t.Fatalf("usage not recorded: %+v", l)
	}
}

func TestResolve_ResourceGoneOrResolverMissing(t *testing.T) {
	f := newFixture(t)
	c := f.create(t, "docA", "7d")

	f.res.gone = true
	if _, err := f.svc.Resolve(context.Background(), c.Token); err != ErrUnavailable {
		t.Fatalf("gone resource: %v", err)
	}
	f.res.gone = false

	// A link whose resource type has no resolver (feature removed).
	orphan := Link{ID: "orphan", OrgID: "orgA", ResourceType: "removed", ResourceID: "x",
		CreatedAt: f.now, ExpiresAt: f.now.Add(time.Hour)}
	raw, hash, _ := plink.Mint()
	_ = f.repo.Create(context.Background(), orphan, hash)
	if _, err := f.svc.Resolve(context.Background(), raw); err != ErrUnavailable {
		t.Fatalf("orphan type: %v", err)
	}
}

func TestResolve_ResourceOfAnotherOrgIsNeverRendered(t *testing.T) {
	// A link of org A pointing at org B's resource (e.g. a forged row) must not
	// render it: the resolver filters by the link's organization.
	f := newFixture(t)
	forged := Link{ID: "forged", OrgID: "orgA", ResourceType: "doc", ResourceID: "docB",
		CreatedAt: f.now, ExpiresAt: f.now.Add(time.Hour)}
	raw, hash, _ := plink.Mint()
	_ = f.repo.Create(context.Background(), forged, hash)
	if _, err := f.svc.Resolve(context.Background(), raw); err != ErrUnavailable {
		t.Fatalf("cross-org render: %v", err)
	}
}

func TestRevoke_IsIdempotent(t *testing.T) {
	f := newFixture(t)
	c := f.create(t, "docA", "7d")
	ctx := ctxFor("orgA", "u1", "admin")
	if err := f.svc.Revoke(ctx, c.Link.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Revoke(ctx, c.Link.ID); err != nil {
		t.Fatalf("second revoke: %v", err)
	}
	if _, err := f.svc.Resolve(context.Background(), c.Token); err != ErrUnavailable {
		t.Fatalf("revoked link still resolves: %v", err)
	}
	links, _ := f.svc.ListForResource(ctx, "doc", "docA")
	if len(links) != 0 {
		t.Fatalf("revoked link still listed: %v", links)
	}
}

func TestRegisterResolver_RejectsDuplicatesAndEmpty(t *testing.T) {
	f := newFixture(t)
	if err := f.svc.RegisterResolver(&fakeResolver{}); !errors.Is(err, ErrDuplicateResolver) {
		t.Fatalf("duplicate: %v", err)
	}
	if err := f.svc.RegisterResolver(nil); err == nil {
		t.Fatal("nil resolver accepted")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("MustRegisterResolver must panic on a duplicate")
		}
	}()
	f.svc.MustRegisterResolver(&fakeResolver{})
}

func TestDurationOptions(t *testing.T) {
	keys := func(max int) string {
		var s []string
		for _, o := range DurationOptions(max) {
			s = append(s, o.Key)
		}
		return strings.Join(s, ",")
	}
	cases := map[int]string{0: "1d", 1: "1d", 7: "1d,7d", 30: "1d,7d,30d", 45: "1d,7d,30d", 90: "1d,7d,30d,90d", 365: "1d,7d,30d,90d"}
	for max, want := range cases {
		if got := keys(max); got != want {
			t.Errorf("max %d: %s, want %s", max, got, want)
		}
	}
	if DefaultDuration(30) != "7d" || DefaultDuration(1) != "1d" {
		t.Fatalf("defaults: %s %s", DefaultDuration(30), DefaultDuration(1))
	}
	if _, err := ParseDuration("7d", 1); !errors.Is(err, ErrInvalidDuration) {
		t.Fatalf("7d with max 1: %v", err)
	}
}
