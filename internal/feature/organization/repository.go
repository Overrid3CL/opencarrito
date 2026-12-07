package organization

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// Repository is the data access contract for the organization feature.
type Repository interface {
	// Organizations
	CreateOrg(ctx context.Context, id, name, slug, industryCode, createdBy string) (Organization, error)
	GetOrgByID(ctx context.Context, id string) (Organization, error)
	GetOrgBySlug(ctx context.Context, slug string) (Organization, error)
	ListOrgsByUser(ctx context.Context, userID string) ([]Organization, error)
	UpdateOrg(ctx context.Context, id string, upd OrgUpdate, slug string) (Organization, error)
	UpdateEnabledModules(ctx context.Context, id string, modules []string) (Organization, error)
	UpdateModuleSettings(ctx context.Context, id string, settings modules.ModuleSettings) (Organization, error)
	DeleteOrg(ctx context.Context, id string) error

	// Members
	AddMember(ctx context.Context, id, orgID, userID, role string) (Member, error)
	GetMember(ctx context.Context, orgID, userID string) (Member, error)
	ListMembers(ctx context.Context, orgID string) ([]Member, error)
	UpdateMemberRole(ctx context.Context, orgID, userID, role string) error
	RemoveMember(ctx context.Context, orgID, userID string) error
	CountOwners(ctx context.Context, orgID string) (int, error)

	// Invitations
	CreateInvitation(ctx context.Context, id, orgID, email, role, invitedBy, tokenHash string, expiresAt time.Time) (Invitation, error)
	FindInvitationByToken(ctx context.Context, tokenHash string) (Invitation, error)
	ListPendingInvitations(ctx context.Context, orgID string) ([]Invitation, error)
	AcceptInvitation(ctx context.Context, tokenHash string) (Invitation, error)
	RevokeInvitation(ctx context.Context, id, orgID string) error

	// Org logo
	UpdateOrgLogoPath(ctx context.Context, orgID, logoPath string) (Organization, error)
	GetOrgLogoPath(ctx context.Context, orgID string) (string, error)

	// Tax rates
	ListTaxRates(ctx context.Context, orgID string) ([]TaxRate, error)
	GetTaxRate(ctx context.Context, orgID, id string) (TaxRate, error)
	GetDefaultTaxRate(ctx context.Context, orgID string) (TaxRate, error)
	CreateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error)
	UpdateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error)
	DeleteTaxRate(ctx context.Context, orgID, id string) error
	SetDefaultTaxRate(ctx context.Context, orgID, id string) error

	// OrgResolver implementation
	ResolveMember(ctx context.Context, userID, orgID string) (orgctx.OrgMember, error)
}
