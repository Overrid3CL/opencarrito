package terminology

import (
	"context"
	"errors"
	"sort"
	"testing"
)

type stubLoader struct {
	pack      map[string]string
	overrides map[string]string
}

func (s stubLoader) LoadPack(string) (map[string]string, error) { return s.pack, nil }
func (s stubLoader) LoadOverrides(string) (map[string]string, error) { return s.overrides, nil }

type failingLoader struct{}

func (failingLoader) LoadPack(string) (map[string]string, error) {
	return nil, errors.New("pack store down")
}

func (failingLoader) LoadOverrides(string) (map[string]string, error) {
	return nil, errors.New("overrides store down")
}

// Precedence: organization override > industry pack > default, key by key.
func TestResolverPrecedence(t *testing.T) {
	loader := stubLoader{
		pack: map[string]string{
			KeyClient:       "Paciente",
			KeyClientPlural: "Pacientes",
		},
		overrides: map[string]string{
			KeyClient: "Socio",
		},
	}
	t.Cleanup(func() { InvalidateCache("org-prec") })
	r := NewResolver(loader, "org-prec", "salud")
	ctx := context.Background()

	if got := r.T(ctx, KeyClient); got != "Socio" {
		t.Errorf("override must beat the pack: got %q", got)
	}
	if got := r.T(ctx, KeyClientPlural); got != "Pacientes" {
		t.Errorf("pack must beat the default: got %q", got)
	}
	if got := r.T(ctx, KeyClientLocation); got != DefaultLabels[KeyClientLocation] {
		t.Errorf("a key in neither layer falls to the default: got %q", got)
	}
}

func TestResolverEmptyOverrideDoesNotShadow(t *testing.T) {
	loader := stubLoader{
		pack:      map[string]string{KeyClient: "Paciente"},
		overrides: map[string]string{KeyClient: ""},
	}
	t.Cleanup(func() { InvalidateCache("org-empty") })
	if got := NewResolver(loader, "org-empty", "salud").T(context.Background(), KeyClient); got != "Paciente" {
		t.Fatalf("an empty override must not hide the pack: got %q", got)
	}
}

func TestResolverUnknownPackFallsToDefaults(t *testing.T) {
	t.Cleanup(func() { InvalidateCache("org-unknown") })
	r := NewResolver(StaticStore{}, "org-unknown", "industria-que-no-existe")
	ctx := context.Background()
	for _, k := range Keys() {
		if got := r.T(ctx, k); got != DefaultLabels[k] {
			t.Errorf("T(%q) = %q, want the default %q", k, got, DefaultLabels[k])
		}
	}
}

func TestResolverUnknownKeyReturnsTheKey(t *testing.T) {
	t.Cleanup(func() { InvalidateCache("org-key") })
	if got := NewResolver(StaticStore{}, "org-key", "general").T(context.Background(), "no.existe"); got != "no.existe" {
		t.Fatalf("got %q, want the key itself", got)
	}
}

func TestResolverLoaderErrorsDegradeToDefaults(t *testing.T) {
	t.Cleanup(func() { InvalidateCache("org-fail") })
	r := NewResolver(failingLoader{}, "org-fail", "salud")
	if got := r.T(context.Background(), KeyClient); got != DefaultLabels[KeyClient] {
		t.Fatalf("got %q, want the default", got)
	}
}

func TestInvalidateCacheReloadsTheOrganization(t *testing.T) {
	const org = "org-inval"
	t.Cleanup(func() { InvalidateCache(org) })
	ctx := context.Background()

	first := NewResolver(stubLoader{overrides: map[string]string{KeyClient: "Uno"}}, org, "general")
	// Cached: a different loader is ignored until the cache is invalidated.
	cached := NewResolver(stubLoader{overrides: map[string]string{KeyClient: "Dos"}}, org, "general")
	if first.T(ctx, KeyClient) != "Uno" || cached.T(ctx, KeyClient) != "Uno" {
		t.Fatal("the second resolver should have come from the cache")
	}
	InvalidateCache(org)
	reloaded := NewResolver(stubLoader{overrides: map[string]string{KeyClient: "Dos"}}, org, "general")
	if got := reloaded.T(ctx, KeyClient); got != "Dos" {
		t.Fatalf("after invalidation the loader must be consulted again: got %q", got)
	}
}

func TestInvalidateCacheOnlyTouchesItsOrganization(t *testing.T) {
	t.Cleanup(func() { InvalidateCache("org-keep"); InvalidateCache("org-drop") })
	ctx := context.Background()
	NewResolver(stubLoader{overrides: map[string]string{KeyClient: "Keep"}}, "org-keep", "general")
	NewResolver(stubLoader{overrides: map[string]string{KeyClient: "Drop"}}, "org-drop", "general")
	InvalidateCache("org-drop")

	kept := NewResolver(stubLoader{overrides: map[string]string{KeyClient: "Otro"}}, "org-keep", "general")
	if got := kept.T(ctx, KeyClient); got != "Keep" {
		t.Fatalf("org-keep lost its cache entry: got %q", got)
	}
}

func TestPackageTWithoutResolverUsesDefaults(t *testing.T) {
	ctx := context.Background()
	if got := T(ctx, KeyClientPlural); got != "Clientes" {
		t.Fatalf("got %q, want the default", got)
	}
	if got := T(ctx, "no.existe"); got != "no.existe" {
		t.Fatalf("an unknown key must come back as the key, got %q", got)
	}
	all := All(ctx)
	for k, v := range DefaultLabels {
		if all[k] != v {
			t.Errorf("All()[%q] = %q, want %q", k, all[k], v)
		}
	}
}

func TestKeysSortedAndComplete(t *testing.T) {
	keys := Keys()
	if len(keys) != len(DefaultLabels) {
		t.Fatalf("Keys() has %d entries, want %d", len(keys), len(DefaultLabels))
	}
	if !sort.StringsAreSorted(keys) {
		t.Fatalf("Keys() is not sorted: %v", keys)
	}
}
