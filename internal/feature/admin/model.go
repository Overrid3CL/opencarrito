package admin

import "time"

// ListFilter drives the paginated, searchable platform listings.
type ListFilter struct {
	Query string
	// Sort y SortDir vienen de la URL sin validar; el repositorio los resuelve
	// contra su lista blanca (listsort) y lo desconocido cae al orden por defecto.
	Sort     string
	SortDir  string
	Page     int
	PageSize int
}

func (f ListFilter) offset() int {
	if f.Page <= 1 {
		return 0
	}
	return (f.Page - 1) * f.PageSize
}

// Overview is the platform summary shown on /admin.
type Overview struct {
	Organizations       int
	Users               int
	LockedUsers         int
	NewOrganizations    int // created since the "recent" cutoff
	NewUsers            int
	RecentOrganizations []OrgRow
	RecentUsers         []UserRow
}

// OrgRow is one organization in the platform listing.
type OrgRow struct {
	ID          string
	Name        string
	Slug        string
	MemberCount int
	CreatedAt   time.Time
}

// OrgMember is a member of an organization with their ORGANIZATION role.
type OrgMember struct {
	UserID      string
	Email       string
	DisplayName string
	Role        string // organization role
	JoinedAt    time.Time
	// PlatformRole is users.role (global); "admin" members cannot be impersonated.
	PlatformRole string
}

// PlatformAction es una acción de operador registrada en audit_log (platform.*).
type PlatformAction struct {
	Action     string
	ActorEmail string
	Reason     string
	OccurredAt time.Time
}

// OrgDetail is the read-only view of one organization.
type OrgDetail struct {
	Org            OrgRow
	LegalName      string
	CreatedByEmail string
	Members        []OrgMember
	EnabledModules []string
	// PlatformActions son las últimas acciones de operador sobre la organización.
	PlatformActions []PlatformAction
}

// UserRow is one user in the platform listing.
type UserRow struct {
	ID                string
	Email             string
	DisplayName       string
	Role              string // platform role (users.role)
	EmailVerified     bool
	LockedUntil       *time.Time
	OrganizationCount int
	LastActivityAt    *time.Time
	CreatedAt         time.Time
}

// Locked reports whether the account is locked at the given instant.
func (u UserRow) Locked(now time.Time) bool {
	return u.LockedUntil != nil && now.Before(*u.LockedUntil)
}

// UserBrief is the minimal identity needed by admin actions.
type UserBrief struct {
	ID          string
	Email       string
	DisplayName string
	Role        string
}
