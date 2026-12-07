package organization

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/money"
)

const DefaultCurrency = money.DefaultCurrency

type Organization struct {
	ID             string
	Name           string
	LegalName      string
	Slug           string
	LogoPath       string
	IndustryCode   string
	EnabledModules []string
	ModuleSettings modules.ModuleSettings
	Currency       string
	CreatedBy      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	TradeName      string
	AddressLine1   string
	City           string
	Province       string
	Email          string
	Phone          string
}

// OrgUpdate carries editable fields for UpdateOrg.
type OrgUpdate struct {
	Name         string
	LegalName    string
	TradeName    string
	AddressLine1 string
	City         string
	Province     string
	Email        string
	Phone        string
	// IndustryCode is the industry (internal/platform/industry). "" leaves the
	// stored value untouched; any other value must be registered.
	IndustryCode string
}

type Member struct {
	ID             string
	OrganizationID string
	UserID         string
	Email          string
	DisplayName    string
	Role           string
	// RoleID es el org_roles.id del miembro ("" mientras no tenga rol enlazado).
	RoleID    string
	CreatedAt time.Time
}

type TaxRate struct {
	ID        string
	OrgID     string
	Name      string
	Percent   float64
	IsDefault bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Invitation struct {
	ID             string
	OrganizationID string
	OrgName        string
	Email          string
	Role           string
	// RoleID es el org_roles.id al que se une el invitado ("" = rol de sistema del string Role).
	RoleID     string
	InvitedBy  string
	TokenHash  string
	ExpiresAt  time.Time
	AcceptedAt *time.Time
	CreatedAt  time.Time
}
