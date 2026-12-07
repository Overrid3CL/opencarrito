package permission

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// fakeReader is an in-memory GrantsReader that counts calls per role.
type fakeReader struct {
	mu     sync.Mutex
	grants map[string][]string
	err    error
	calls  map[string]int
}

func newFakeReader(grants map[string][]string) *fakeReader {
	return &fakeReader{grants: grants, calls: map[string]int{}}
}

func (f *fakeReader) RoleGrants(_ context.Context, roleID string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls[roleID]++
	if f.err != nil {
		return nil, f.err
	}
	return f.grants[roleID], nil
}

func (f *fakeReader) callCount(roleID string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[roleID]
}

func (f *fakeReader) setErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// fakeClock is a manually advanced clock for TTL assertions.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func newTestResolver(t *testing.T, r GrantsReader, ttl time.Duration) (*CachedGrants, *fakeClock) {
	t.Helper()
	clock := &fakeClock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	c := NewCachedGrantsWithTTL(r, ttl)
	c.now = clock.Now
	return c, clock
}

func TestSetForOwnerNeverTouchesTheReader(t *testing.T) {
	withRegistry(t,
		Definition{Key: "note.view", Label: "Ver nota", Group: "note"},
		Definition{Key: "roles.manage", Label: "Administrar roles", Group: "roles"},
	)
	reader := newFakeReader(map[string][]string{"role-1": {"note.view"}})
	c, _ := newTestResolver(t, reader, time.Minute)

	cases := []struct {
		name   string
		roleID string
	}{
		{"owner without custom role", ""},
		{"owner with custom role", "role-1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set, err := c.SetFor(context.Background(), tc.roleID, orgctx.RoleOwner)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := []string{"note.view", "roles.manage"}
			if !reflect.DeepEqual(set.Keys(), want) {
				t.Fatalf("SetFor keys = %v, want %v", set.Keys(), want)
			}
		})
	}
	if got := reader.callCount("role-1"); got != 0 {
		t.Fatalf("reader called %d times for the owner role, want 0", got)
	}
}

func TestSetForEmptyRoleIDFallsBackToLegacy(t *testing.T) {
	withRegistry(t, Definition{Key: "note.view", Label: "Ver nota", Group: "note"})
	reader := newFakeReader(nil)
	c, _ := newTestResolver(t, reader, time.Minute)

	cases := []struct {
		name     string
		baseRole string
		want     []string
	}{
		{"admin", orgctx.RoleAdmin, legacyAdminKeys},
		{"member", orgctx.RoleMember, legacyMemberKeys},
		{"unknown", "guest", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set, err := c.SetFor(context.Background(), "", tc.baseRole)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(set.Keys(), NewSet(tc.want...).Keys()) {
				t.Fatalf("SetFor keys = %v, want %v", set.Keys(), NewSet(tc.want...).Keys())
			}
		})
	}
	if got := len(reader.calls); got != 0 {
		t.Fatalf("reader called %d times for empty roleID, want 0", got)
	}
}

func TestSetForCacheHitAndMiss(t *testing.T) {
	withRegistry(t)
	reader := newFakeReader(map[string][]string{
		"role-1": {"zone.view", "zone.assign"},
		"role-2": {"billing.view"},
	})
	c, _ := newTestResolver(t, reader, time.Minute)
	ctx := context.Background()

	set, err := c.SetFor(ctx, "role-1", orgctx.RoleMember)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"zone.assign", "zone.view"}
	if !reflect.DeepEqual(set.Keys(), want) {
		t.Fatalf("SetFor keys = %v, want %v", set.Keys(), want)
	}

	// Second call for the same role is served from the cache.
	if _, err := c.SetFor(ctx, "role-1", orgctx.RoleMember); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := reader.callCount("role-1"); got != 1 {
		t.Fatalf("reader called %d times for role-1, want 1", got)
	}

	// A different role is a cache miss.
	if _, err := c.SetFor(ctx, "role-2", orgctx.RoleMember); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := reader.callCount("role-2"); got != 1 {
		t.Fatalf("reader called %d times for role-2, want 1", got)
	}
}

func TestSetForCachedSetIsNotAliased(t *testing.T) {
	withRegistry(t)
	reader := newFakeReader(map[string][]string{"role-1": {"pos.sell"}})
	c, _ := newTestResolver(t, reader, time.Minute)
	ctx := context.Background()

	first, err := c.SetFor(ctx, "role-1", orgctx.RoleMember)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	first["pos.void"] = struct{}{}

	second, err := c.SetFor(ctx, "role-1", orgctx.RoleMember)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if second.Has("pos.void") {
		t.Fatal("mutating a returned set leaked into the cache")
	}
}

func TestSetForTTLExpiry(t *testing.T) {
	withRegistry(t)
	reader := newFakeReader(map[string][]string{"role-1": {"quote.view"}})
	c, clock := newTestResolver(t, reader, time.Minute)
	ctx := context.Background()

	if _, err := c.SetFor(ctx, "role-1", orgctx.RoleMember); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	clock.Advance(59 * time.Second)
	if _, err := c.SetFor(ctx, "role-1", orgctx.RoleMember); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := reader.callCount("role-1"); got != 1 {
		t.Fatalf("reader called %d times before the TTL elapsed, want 1", got)
	}

	clock.Advance(2 * time.Second)
	if _, err := c.SetFor(ctx, "role-1", orgctx.RoleMember); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := reader.callCount("role-1"); got != 2 {
		t.Fatalf("reader called %d times after the TTL elapsed, want 2", got)
	}
}

func TestInvalidateRoleAndAll(t *testing.T) {
	withRegistry(t)
	reader := newFakeReader(map[string][]string{
		"role-1": {"quote.view"},
		"role-2": {"billing.view"},
	})
	c, _ := newTestResolver(t, reader, time.Minute)
	ctx := context.Background()

	for _, roleID := range []string{"role-1", "role-2"} {
		if _, err := c.SetFor(ctx, roleID, orgctx.RoleMember); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	c.InvalidateRole("role-1")
	for _, roleID := range []string{"role-1", "role-2"} {
		if _, err := c.SetFor(ctx, roleID, orgctx.RoleMember); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if got := reader.callCount("role-1"); got != 2 {
		t.Fatalf("role-1 read %d times after InvalidateRole, want 2", got)
	}
	if got := reader.callCount("role-2"); got != 1 {
		t.Fatalf("role-2 read %d times after InvalidateRole, want 1", got)
	}

	c.InvalidateAll()
	for _, roleID := range []string{"role-1", "role-2"} {
		if _, err := c.SetFor(ctx, roleID, orgctx.RoleMember); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if got := reader.callCount("role-1"); got != 3 {
		t.Fatalf("role-1 read %d times after InvalidateAll, want 3", got)
	}
	if got := reader.callCount("role-2"); got != 2 {
		t.Fatalf("role-2 read %d times after InvalidateAll, want 2", got)
	}
}

func TestSetForReaderErrorDeniesCustomRole(t *testing.T) {
	withRegistry(t)
	readerErr := errors.New("db down")
	reader := newFakeReader(map[string][]string{"role-1": {"quote.view"}})
	reader.setErr(readerErr)
	c, _ := newTestResolver(t, reader, time.Minute)

	// The role is built on admin: falling back to the legacy admin set would
	// hand every admin key to a role that was granted a single one.
	set, err := c.SetFor(context.Background(), "role-1", orgctx.RoleAdmin)
	if !errors.Is(err, readerErr) {
		t.Fatalf("err = %v, want %v", err, readerErr)
	}
	if set == nil || len(set) != 0 {
		t.Fatalf("SetFor = %v, want an empty non-nil set", set.Keys())
	}

	// A failed lookup must not be cached.
	reader.setErr(nil)
	set, err = c.SetFor(context.Background(), "role-1", orgctx.RoleAdmin)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(set.Keys(), []string{"quote.view"}) {
		t.Fatalf("SetFor keys = %v, want [quote.view]", set.Keys())
	}
}

func TestSetForReaderErrorServesLastResolvedSet(t *testing.T) {
	withRegistry(t)
	reader := newFakeReader(map[string][]string{"role-1": {"quote.view"}})
	c, clock := newTestResolver(t, reader, time.Minute)

	if _, err := c.SetFor(context.Background(), "role-1", orgctx.RoleAdmin); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	clock.Advance(2 * time.Minute)
	readerErr := errors.New("db down")
	reader.setErr(readerErr)

	set, err := c.SetFor(context.Background(), "role-1", orgctx.RoleAdmin)
	if !errors.Is(err, readerErr) {
		t.Fatalf("err = %v, want %v", err, readerErr)
	}
	if !reflect.DeepEqual(set.Keys(), []string{"quote.view"}) {
		t.Fatalf("SetFor keys = %v, want the last resolved set [quote.view]", set.Keys())
	}
}

func TestSetForNilReaderDeniesCustomRole(t *testing.T) {
	withRegistry(t)
	c := NewCachedGrants(nil)

	set, err := c.SetFor(context.Background(), "role-1", orgctx.RoleAdmin)
	if !errors.Is(err, ErrNoGrantsReader) {
		t.Fatalf("err = %v, want ErrNoGrantsReader", err)
	}
	if set == nil || len(set) != 0 {
		t.Fatalf("SetFor = %v, want an empty non-nil set", set.Keys())
	}
}

func TestMemberCanDeniesUnresolvedCustomRole(t *testing.T) {
	withRegistry(t)
	m := orgctx.OrgMember{Role: orgctx.RoleAdmin, RoleID: "role-1"}
	if MemberCan(m, "settings.manage") {
		t.Fatal("an unresolved custom role must not inherit its base role")
	}
	if got := SetOf(m); len(got) != 0 {
		t.Fatalf("SetOf = %v, want empty", got.Keys())
	}
	if !MemberCan(orgctx.OrgMember{Role: orgctx.RoleAdmin}, "settings.manage") {
		t.Fatal("a system admin without resolved perms keeps the legacy set")
	}
}

func TestNewCachedGrantsDefaults(t *testing.T) {
	cases := []struct {
		name string
		got  *CachedGrants
		want time.Duration
	}{
		{"default constructor", NewCachedGrants(nil), DefaultTTL},
		{"zero ttl", NewCachedGrantsWithTTL(nil, 0), DefaultTTL},
		{"negative ttl", NewCachedGrantsWithTTL(nil, -time.Second), DefaultTTL},
		{"custom ttl", NewCachedGrantsWithTTL(nil, 5*time.Second), 5 * time.Second},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got.ttl != tc.want {
				t.Fatalf("ttl = %v, want %v", tc.got.ttl, tc.want)
			}
			if tc.got.now == nil {
				t.Fatal("clock is nil")
			}
		})
	}
}

func TestSetForIsConcurrencySafe(t *testing.T) {
	withRegistry(t)
	reader := newFakeReader(map[string][]string{"role-1": {"quote.view"}})
	c, _ := newTestResolver(t, reader, time.Minute)
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.SetFor(ctx, "role-1", orgctx.RoleMember); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			c.InvalidateRole("role-2")
		}()
	}
	wg.Wait()
}

// A custom role can never hold an owner-only key, whatever its stored grants.
func TestSetForStripsOwnerOnlyKeysFromCustomRoles(t *testing.T) {
	withRegistry(t,
		Definition{Key: "settings.delete_org", Label: "Eliminar la organización", OwnerOnly: true},
		Definition{Key: "settings.manage", Label: "Configurar"},
	)
	reader := newFakeReader(map[string][]string{"role-1": {"settings.delete_org", "settings.manage"}})
	c, _ := newTestResolver(t, reader, time.Minute)

	set, err := c.SetFor(context.Background(), "role-1", orgctx.RoleMember)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if set.Has("settings.delete_org") || !set.Has("settings.manage") {
		t.Fatalf("keys = %v, want only settings.manage", set.Keys())
	}
}
