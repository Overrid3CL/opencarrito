package organization

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// Permission keys of the organization slice.
const (
	// PermSettingsManage gates the whole /settings/* area of the active
	// organization (general, modules, taxes, danger zone and the pages of the
	// other settings slices that share the prefix).
	PermSettingsManage = "settings.manage"
	// PermDeleteOrg gates deleting the organization. It is OWNER-ONLY: the admin
	// role does not hold it and custom roles can never be granted it.
	PermDeleteOrg = "settings.delete_org"
	// PermTeamView lets the member open the team page (members and pending
	// invitations); PermTeamManage invites, changes roles and removes members.
	// Both are enforced on top of PermSettingsManage while the team page lives
	// under /settings/members.
	PermTeamView   = "team.view"
	PermTeamManage = "team.manage"
)

const (
	settingsGroup      = "settings"
	settingsGroupLabel = "Configuración"
	teamGroup          = "team"
	teamGroupLabel     = "Equipo"
)

// init publishes this slice's keys in the central registry. Labels are
// user-facing and therefore in Spanish. Which system roles hold each key is
// decided in internal/platform/permission/legacy.go.
func init() {
	permission.Register(
		permission.Definition{Key: PermSettingsManage, Label: "Administrar la configuración de la organización", Group: settingsGroup, GroupLabel: settingsGroupLabel},
		permission.Definition{Key: PermDeleteOrg, Label: "Eliminar la organización", Group: settingsGroup, GroupLabel: settingsGroupLabel, OwnerOnly: true},
		permission.Definition{Key: PermTeamView, Label: "Ver el equipo", Group: teamGroup, GroupLabel: teamGroupLabel},
		permission.Definition{Key: PermTeamManage, Label: "Invitar y quitar miembros, cambiar roles", Group: teamGroup, GroupLabel: teamGroupLabel},
	)
}
