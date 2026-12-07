package organization

import (
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
)

// IndustryOptionDTO is one option of the industry selector (onboarding and
// Settings/General). It is the industry.Profile as the UI needs it.
type IndustryOptionDTO struct {
	Code        string `json:"code"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

// IndustryOptions lists the registered industries in the registry's stable
// order (default first).
func IndustryOptions() []IndustryOptionDTO {
	profiles := industry.All()
	out := make([]IndustryOptionDTO, 0, len(profiles))
	for _, p := range profiles {
		out = append(out, IndustryOptionDTO{Code: p.Code, Label: p.Label, Description: p.Description})
	}
	return out
}

type OrgSettingsDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	LegalName string `json:"legalName"`
	Slug      string `json:"slug"`
	Currency  string `json:"currency"`
	// IndustryCode is always a registered code (legacy values read as default).
	IndustryCode   string      `json:"industryCode"`
	DefaultTaxRate *TaxRateDTO `json:"defaultTaxRate,omitempty"`
	TradeName      string      `json:"tradeName"`
	AddressLine1   string      `json:"addressLine1"`
	City           string      `json:"city"`
	Province       string      `json:"province"`
	Email          string      `json:"email"`
	Phone          string      `json:"phone"`
}

type MemberDTO struct {
	ID          string `json:"id"`
	UserID      string `json:"userId"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	RoleID      string `json:"roleId"`
	RoleName    string `json:"roleName"`
}

type InvitationDTO struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	RoleID    string `json:"roleId"`
	RoleName  string `json:"roleName"`
	ExpiresAt string `json:"expiresAt"`
	CreatedAt string `json:"createdAt"`
}

type ViewerRoleDTO struct {
	OrgID  string `json:"orgId"`
	UserID string `json:"userId"`
	Role   string `json:"role"`
}

type ModuleFlagDTO struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type ModuleDTO struct {
	Code        string          `json:"code"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Category    string          `json:"category"`
	Status      string          `json:"status"`
	Enabled     bool            `json:"enabled"`
	Core        bool            `json:"core"`
	Flags       []ModuleFlagDTO `json:"flags"`
}

func toOrgSettingsDTO(o Organization) OrgSettingsDTO {
	currency := o.Currency
	if currency == "" {
		currency = DefaultCurrency
	}
	return OrgSettingsDTO{
		ID: o.ID, Name: o.Name, LegalName: o.LegalName, Slug: o.Slug, Currency: currency,
		IndustryCode: industry.Get(o.IndustryCode).Code,
		TradeName:    o.TradeName,
		AddressLine1: o.AddressLine1, City: o.City, Province: o.Province,
		Email: o.Email, Phone: o.Phone,
	}
}

func toMemberDTOs(members []Member) []MemberDTO {
	out := make([]MemberDTO, len(members))
	for i, m := range members {
		out[i] = MemberDTO{ID: m.ID, UserID: m.UserID, Email: m.Email, DisplayName: m.DisplayName, Role: m.Role, RoleID: m.RoleID}
	}
	return out
}

func toInvitationDTOs(invitations []Invitation) []InvitationDTO {
	out := make([]InvitationDTO, len(invitations))
	for i, inv := range invitations {
		out[i] = InvitationDTO{
			ID: inv.ID, Email: inv.Email, Role: inv.Role, RoleID: inv.RoleID,
			ExpiresAt: inv.ExpiresAt.Format("2006-01-02T15:04:05Z"),
			CreatedAt: inv.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}
	return out
}

func toModuleDTOs(enabled []string, settings modules.ModuleSettings) []ModuleDTO {
	catalog := modules.Catalog()
	out := make([]ModuleDTO, len(catalog))
	for i, d := range catalog {
		flags := make([]ModuleFlagDTO, len(d.Flags))
		for j, f := range d.Flags {
			flags[j] = ModuleFlagDTO{
				Key: f.Key, Name: f.Name, Description: f.Description,
				Enabled: modules.FlagEnabled(settings, d.Code, f.Key),
			}
		}
		out[i] = ModuleDTO{
			Code:        d.Code,
			Name:        d.Name,
			Description: d.Description,
			Category:    d.Category,
			Status:      d.Status,
			Enabled:     modules.ModuleEnabled(enabled, d.Code),
			Core:        d.Core,
			Flags:       flags,
		}
	}
	return out
}
