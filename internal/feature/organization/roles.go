package organization

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

// RBAC por organización: roles de sistema (owner, admin, member) y roles
// personalizados. Cómo conviven con el string organization_members.role:
//
//   - Todo rol declara un BaseRole ('owner'|'admin'|'member'). Al asignar un rol a
//     un miembro se escribe también role = BaseRole, así la jerarquía (solo un
//     owner toca a owners/admins), la guardia del último owner y admin_emails
//     siguen leyendo el string sin enterarse de los roles personalizados.
//   - Los permisos de un miembro con rol de SISTEMA salen de
//     permission.LegacySetForRole(role); los de un rol PERSONALIZADO, de
//     org_role_permissions (permission.CachedGrants). 'owner' siempre es todo.
const (
	BaseRoleOwner  = "owner"
	BaseRoleAdmin  = "admin"
	BaseRoleMember = "member"
)

// Slugs de los roles de sistema sembrados por la BD (migraciones 222/223).
const (
	SlugOwner  = "owner"
	SlugAdmin  = "admin"
	SlugMember = "member"
)

// ReservedRoleSlugs son los slugs de los roles de sistema: un rol personalizado
// nunca puede reclamarlos.
var ReservedRoleSlugs = []string{SlugOwner, SlugAdmin, SlugMember}

// MaxCustomRoles acota los roles personalizados por organización.
const MaxCustomRoles = 20

const maxRoleSlugLen = 40

const (
	maxRoleNameLen        = 60
	maxRoleDescriptionLen = 200
)

var roleSlugRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var (
	ErrRoleNotFound       = errors.New("rol no encontrado")
	ErrOwnerImmutable     = errors.New("el rol de propietario no se puede modificar")
	ErrSystemRole         = errors.New("los roles del sistema no se pueden editar ni eliminar")
	ErrRoleInUse          = errors.New("el rol todavía tiene miembros asignados")
	ErrRoleSlugTaken      = errors.New("ya existe un rol con ese nombre")
	ErrInvalidRoleSlug    = errors.New("el nombre del rol no genera un identificador válido")
	ErrInvalidBaseRole    = errors.New("rol base inválido")
	ErrUnknownPermission  = errors.New("clave de permiso desconocida")
	ErrRoleNameRequired   = errors.New("el nombre del rol es obligatorio")
	ErrRoleNameTooLong    = errors.New("el nombre del rol es demasiado largo")
	ErrRoleLimitReached   = errors.New("se alcanzó el máximo de roles personalizados")
	ErrPrivilegeEscalation = errors.New("no puedes conceder permisos que tú no tienes")
	ErrOwnerOnlyPermission = errors.New("ese permiso es exclusivo del propietario")
	ErrOwnRole          = errors.New("no puedes modificar tu propio rol")
	ErrSelfTarget         = errors.New("no puedes actuar sobre tu propia membresía")
	ErrRolesForbidden     = errors.New("no tienes permiso para administrar roles")
)

// Role es una fila de org_roles.
type Role struct {
	ID             string
	OrganizationID string
	Slug           string
	Name           string
	Description    string
	BaseRole       string
	IsSystem       bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
	// MemberCount solo lo rellena ListRoles.
	MemberCount int
}

// IsOwner indica si es el rol de propietario, cuyo conjunto es "todo" y se
// resuelve en código.
func (r Role) IsOwner() bool { return r.BaseRole == BaseRoleOwner }

// CreateRoleInput es el payload de POST /settings/roles.
type CreateRoleInput struct {
	Name        string
	Description string
	// BaseRole: 'admin' o 'member' (por defecto member). 'owner' nunca se crea.
	BaseRole string
	// CopyFromRoleID siembra los permisos con los de otro rol de la organización.
	CopyFromRoleID string
	// Permissions son las claves iniciales (se suman a las copiadas).
	Permissions []string
}

// UpdateRoleInput es el payload de POST /settings/roles/{id}. El slug y el rol
// base no cambian nunca después de crear el rol.
type UpdateRoleInput struct {
	RoleID      string
	Name        string
	Description string
}

func normalizeRoleSlug(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func isReservedRoleSlug(slug string) bool {
	slug = normalizeRoleSlug(slug)
	for _, r := range ReservedRoleSlugs {
		if slug == r {
			return true
		}
	}
	return false
}

func validRoleSlug(slug string) bool {
	slug = normalizeRoleSlug(slug)
	return slug != "" && len(slug) <= maxRoleSlugLen && roleSlugRE.MatchString(slug)
}

var roleSlugTranslit = map[rune]rune{
	'á': 'a', 'à': 'a', 'ä': 'a', 'â': 'a', 'ã': 'a',
	'é': 'e', 'è': 'e', 'ë': 'e', 'ê': 'e',
	'í': 'i', 'ì': 'i', 'ï': 'i', 'î': 'i',
	'ó': 'o', 'ò': 'o', 'ö': 'o', 'ô': 'o', 'õ': 'o',
	'ú': 'u', 'ù': 'u', 'ü': 'u', 'û': 'u',
	'ñ': 'n', 'ç': 'c',
}

// roleSlugFromName deriva el slug de un rol desde su nombre ("Jefe de Ventas"
// -> "jefe-de-ventas"): translitera tildes y colapsa cualquier otro símbolo en
// un guion. La UI nunca pide el slug.
func roleSlugFromName(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range normalizeRoleSlug(name) {
		if repl, ok := roleSlugTranslit[r]; ok {
			r = repl
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > maxRoleSlugLen {
		slug = strings.Trim(slug[:maxRoleSlugLen], "-")
	}
	return slug
}

// systemSlugForBase devuelve el slug del rol de sistema que corresponde a un
// string base.
func systemSlugForBase(base string) string {
	switch base {
	case BaseRoleOwner:
		return SlugOwner
	case BaseRoleAdmin:
		return SlugAdmin
	default:
		return SlugMember
	}
}
