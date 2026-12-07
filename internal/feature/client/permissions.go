package client

import (
	"context"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

// Permission keys of the client slice. Reading clients is open to every
// organization member (no key), exactly as before permissions existed.
const (
	PermCreate            = "client.create"
	PermEdit              = "client.edit"
	PermArchive           = "client.archive"
	PermRestore           = "client.restore"
	PermViewInternalNotes = "client.view_internal_notes"
)

const (
	permGroup      = "client"
	permGroupLabel = "Clientes"
)

// init publishes this slice's keys in the central registry. Labels are
// user-facing and therefore in Spanish. Which system roles hold each key is
// decided in internal/platform/permission/legacy.go.
func init() {
	permission.Register(
		permission.Definition{Key: PermCreate, Label: "Crear clientes", Group: permGroup, GroupLabel: permGroupLabel},
		permission.Definition{Key: PermEdit, Label: "Editar clientes", Group: permGroup, GroupLabel: permGroupLabel},
		permission.Definition{Key: PermArchive, Label: "Archivar clientes", Group: permGroup, GroupLabel: permGroupLabel},
		permission.Definition{Key: PermRestore, Label: "Restaurar clientes", Group: permGroup, GroupLabel: permGroupLabel},
		permission.Definition{Key: PermViewInternalNotes, Label: "Ver y editar notas internas", Group: permGroup, GroupLabel: permGroupLabel},
	)
}

// ClientPermissions is the view of the client permission keys that the client
// screens need (RF-CLI-220). The server enforces them on every mutating route
// (appmw.RequirePermission) and when reading internal notes (buildShowProps);
// the UI only mirrors them to hide controls.
//
// With the system roles: owner and admin hold every key; member holds only
// client.create (in single-tenant mode every user after the first joins the
// default organization as "member", so restricting creation would leave them
// read-only; tighten it in permission/legacy.go if your product needs that).
type ClientPermissions struct {
	CanCreate            bool
	CanEdit              bool
	CanArchive           bool
	CanRestore           bool
	CanViewInternalNotes bool
}

// permissionsFrom builds the view from any "does the viewer hold this key?"
// question.
func permissionsFrom(can func(key string) bool) ClientPermissions {
	return ClientPermissions{
		CanCreate:            can(PermCreate),
		CanEdit:              can(PermEdit),
		CanArchive:           can(PermArchive),
		CanRestore:           can(PermRestore),
		CanViewInternalNotes: can(PermViewInternalNotes),
	}
}

// ClientPermissionsForMember resolves the view for an organization member
// (resolved Perms, or the system-role set when they were never resolved).
func ClientPermissionsForMember(m orgctx.OrgMember) ClientPermissions {
	return permissionsFrom(func(key string) bool { return permission.MemberCan(m, key) })
}

// ClientPermissionsForRole resolves the view for a system role. It is the
// pre-RBAC entry point, kept because it states the role matrix compactly.
func ClientPermissionsForRole(role string) ClientPermissions {
	return permissionsFrom(permission.LegacySetForRole(role).Has)
}

// clientPermissionsFromContext resolves the view for the member in ctx; without
// a member it grants nothing.
func clientPermissionsFromContext(ctx context.Context) ClientPermissions {
	return permissionsFrom(func(key string) bool { return permission.Can(ctx, key) })
}
