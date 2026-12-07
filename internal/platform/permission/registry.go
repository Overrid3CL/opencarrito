// Package permission is the central registry of permission keys and the
// cached resolution of the permission set granted to an organization role.
//
// Feature slices register their own keys from an init() function; this package
// never imports a slice (they import it), so anything that needs a literal key
// list here — see legacy.go — spells it out as plain strings.
package permission

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Definition describes a single permission key exposed to the roles matrix UI.
// Labels are user-facing and therefore written in Spanish.
type Definition struct {
	Key        string // "client.archive"
	Label      string // "Archivar clientes"
	Group      string // "client"
	GroupLabel string // "Clientes"
	// OwnerOnly marks a key that only the owner base role holds: custom roles
	// (RBAC step 2) can never be granted it, whatever their stored grants say.
	// Use it for irreversible actions such as deleting the organization.
	OwnerOnly bool
}

// Group bundles the permissions of a single slice for the roles matrix UI.
type Group struct {
	Key         string
	Label       string
	Permissions []Definition
}

var (
	registryMu sync.RWMutex
	registry   = map[string]Definition{}
)

// Register adds permission definitions to the global registry. It is meant to
// be called from a slice's init(); it panics on an empty or duplicated Key so
// that a mistake surfaces at process start instead of at request time.
//
// When Group is empty it is derived from the key prefix ("client.archive" ->
// "client"); when GroupLabel is empty the group key is used as label.
func Register(defs ...Definition) {
	registryMu.Lock()
	defer registryMu.Unlock()
	for _, def := range defs {
		key := strings.TrimSpace(def.Key)
		if key == "" {
			panic("permission: Register called with an empty Key")
		}
		if _, exists := registry[key]; exists {
			panic(fmt.Sprintf("permission: duplicate Key %q", key))
		}
		def.Key = key
		if def.Group == "" {
			def.Group = groupOf(key)
		}
		if def.GroupLabel == "" {
			def.GroupLabel = def.Group
		}
		registry[key] = def
	}
}

// Known reports whether key has been registered.
func Known(key string) bool {
	registryMu.RLock()
	defer registryMu.RUnlock()
	_, ok := registry[key]
	return ok
}

// OwnerOnly reports whether key is registered as owner-only.
func OwnerOnly(key string) bool {
	registryMu.RLock()
	defer registryMu.RUnlock()
	return registry[key].OwnerOnly
}

// All returns every registered definition sorted by Key.
func All() []Definition {
	registryMu.RLock()
	defs := make([]Definition, 0, len(registry))
	for _, def := range registry {
		defs = append(defs, def)
	}
	registryMu.RUnlock()

	sort.Slice(defs, func(i, j int) bool { return defs[i].Key < defs[j].Key })
	return defs
}

// Catalog returns the registered permissions grouped by slice: groups sorted by
// group key, permissions inside each group sorted by Key. The first non-empty
// GroupLabel seen for a group wins.
func Catalog() []Group {
	defs := All() // already sorted by Key, so each group keeps that order

	order := make([]string, 0, len(defs))
	byGroup := make(map[string]*Group, len(defs))
	for _, def := range defs {
		g, ok := byGroup[def.Group]
		if !ok {
			g = &Group{Key: def.Group, Label: def.GroupLabel}
			byGroup[def.Group] = g
			order = append(order, def.Group)
		}
		if g.Label == "" || g.Label == g.Key {
			if def.GroupLabel != "" {
				g.Label = def.GroupLabel
			}
		}
		g.Permissions = append(g.Permissions, def)
	}

	sort.Strings(order)
	groups := make([]Group, 0, len(order))
	for _, key := range order {
		groups = append(groups, *byGroup[key])
	}
	return groups
}

// groupOf extracts the slice prefix of a permission key.
func groupOf(key string) string {
	if i := strings.Index(key, "."); i > 0 {
		return key[:i]
	}
	return key
}

// reset clears the registry. Test-only helper for this package.
func reset() {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry = map[string]Definition{}
}
