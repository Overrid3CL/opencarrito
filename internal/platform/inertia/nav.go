package inertia

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/Overrid3CL/opencarrito/internal/platform/terminology"
)

// OrgNavItem is a minimal org for the nav switcher.
type OrgNavItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// NavProps is shared navigation data for Inertia pages.
type NavProps struct {
	CurrentPath     string       `json:"currentPath"`
	ViewerRole      string       `json:"viewerRole,omitempty"`
	ActiveOrgID     string       `json:"activeOrgId,omitempty"`
	Orgs            []OrgNavItem `json:"orgs,omitempty"`
	EnabledModules  []string     `json:"enabledModules,omitempty"`
	Multitenant     bool         `json:"multitenant"`
	// Terms is the vocabulary of the active organization's industry: every key
	// of internal/platform/terminology resolved (override > pack > default). The
	// frontend reads it through useTerminology (web/lib/use-terminology.ts).
	// Resolved from the request context on every request, never cached.
	Terms map[string]string `json:"terms"`
	// Permissions are the permission keys the viewer holds in the active
	// organization, sorted. Display hints only (see web/lib/permissions.ts): the
	// server authorizes every request with the same set.
	Permissions []string `json:"permissions,omitempty"`
	// PlatformAdmin shows the "Administración" entry (platform operators only;
	// never during a support session). Display hint only: /admin enforces access.
	PlatformAdmin bool `json:"platformAdmin,omitempty"`
}

// NavOrgLister supplies organizations for the authenticated nav switcher.
type NavOrgLister interface {
	ListOrgsForNav(ctx context.Context, userID string) ([]OrgNavItem, error)
}

// NavModulesReader supplies enabled optional modules for the active org.
type NavModulesReader interface {
	EnabledModulesForOrg(ctx context.Context, orgID string) ([]string, error)
}

var (
	navOrgLister     NavOrgLister
	navModulesReader NavModulesReader
	navMultitenant   bool
)

// navCacheTTL is how long nav DB results are reused before re-querying.
// Nav data (orgs, modules) changes rarely, so 60 s is safe.
const navCacheTTL = 60 * time.Second

type navCacheKey struct{ userID, orgID string }

type navCachedData struct {
	orgs           []OrgNavItem
	enabledModules []string
	expiresAt      time.Time
}

var navCacheMap sync.Map

func navCacheLookup(key navCacheKey) (navCachedData, bool) {
	v, ok := navCacheMap.Load(key)
	if !ok {
		return navCachedData{}, false
	}
	e := v.(navCachedData)
	if time.Now().After(e.expiresAt) {
		navCacheMap.Delete(key)
		return navCachedData{}, false
	}
	return e, true
}

func navCacheStore(key navCacheKey, data navCachedData) {
	data.expiresAt = time.Now().Add(navCacheTTL)
	navCacheMap.Store(key, data)
}

// InvalidateNavCache evicts cached nav data for the given user/org pair.
// Call this when org membership or enabled modules change.
func InvalidateNavCache(userID, orgID string) {
	navCacheMap.Delete(navCacheKey{userID: userID, orgID: orgID})
}

// InvalidateNavCacheForOrg evicts the cached nav data of every member of orgID.
func InvalidateNavCacheForOrg(orgID string) {
	navCacheMap.Range(func(k, _ any) bool {
		if key, ok := k.(navCacheKey); ok && key.orgID == orgID {
			navCacheMap.Delete(k)
		}
		return true
	})
}

// ConfigureNav sets global nav enrichment (called once from server wiring).
func ConfigureNav(lister NavOrgLister, multitenant bool) {
	navOrgLister = lister
	navMultitenant = multitenant
}

// ConfigureNavModules sets the optional-modules reader for sidebar gating.
func ConfigureNavModules(reader NavModulesReader) {
	navModulesReader = reader
}

func buildNav(r *http.Request, ctx context.Context) NavProps {
	nav := NavProps{
		CurrentPath: r.URL.Path,
		Multitenant: navMultitenant,
		// Terms come from the request context (no DB), so they are always fresh
		// and also exist, as defaults, on pages without an organization.
		Terms: terminology.All(ctx),
	}

	u, ok := authctx.UserFromContext(ctx)
	if !ok {
		return nav
	}

	nav.PlatformAdmin = u.Role == authctx.RoleAdmin && !authctx.IsImpersonating(ctx)

	m, hasMember := orgctx.OrgMemberFromContext(ctx)
	if hasMember {
		nav.ActiveOrgID = m.OrgID
		nav.ViewerRole = m.Role
		// Per-viewer identity data, read straight from the context (resolved by
		// the org middleware on every request). It must stay OUTSIDE the
		// navCacheMap block below: that cache is keyed by (user, org) and shared
		// across requests, so caching permissions there would keep serving the
		// old grants after a role change.
		nav.Permissions = permission.SetOf(m).Keys()
	}

	cacheKey := navCacheKey{userID: u.ID, orgID: m.OrgID}
	if cached, hit := navCacheLookup(cacheKey); hit {
		nav.Orgs = cached.orgs
		if hasMember {
			nav.EnabledModules = cached.enabledModules
		}
	} else {
		var data navCachedData
		if navOrgLister != nil {
			if orgs, err := navOrgLister.ListOrgsForNav(ctx, u.ID); err == nil {
				data.orgs = orgs
				nav.Orgs = orgs
			}
		}
		if hasMember {
			if navModulesReader != nil {
				if mods, err := navModulesReader.EnabledModulesForOrg(ctx, m.OrgID); err == nil {
					data.enabledModules = mods
					nav.EnabledModules = mods
				}
			}
		}
		navCacheStore(cacheKey, data)
	}

	return nav
}
