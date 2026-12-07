package admin

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
)

// Dates are RFC3339 UTC strings ("" when absent), like the other features' DTOs.

type OverviewDTO struct {
	Organizations       int           `json:"organizations"`
	Users               int           `json:"users"`
	LockedUsers         int           `json:"lockedUsers"`
	NewOrganizations    int           `json:"newOrganizations"`
	NewUsers            int           `json:"newUsers"`
	RecentDays          int           `json:"recentDays"`
	RecentOrganizations []OrgListDTO  `json:"recentOrganizations"`
	RecentUsers         []UserListDTO `json:"recentUsers"`
}

type OrgListDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	MemberCount int    `json:"memberCount"`
	CreatedAt   string `json:"createdAt"`
}

type OrgListPageDTO struct {
	Items    []OrgListDTO `json:"items"`
	Total    int          `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"pageSize"`
	Query    string       `json:"query"`
	Sort     ListSortDTO  `json:"sort"`
}

// ListSortDTO es el orden realmente aplicado ({by:"", dir:""} = por defecto).
type ListSortDTO struct {
	By  string `json:"by"`
	Dir string `json:"dir"`
}

type OrgMemberDTO struct {
	UserID      string `json:"userId"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	JoinedAt    string `json:"joinedAt"`
	// CanImpersonate is false for platform admins (never impersonable).
	CanImpersonate bool `json:"canImpersonate"`
}

// PlatformActionDTO es una acción de operador reciente sobre la organización.
type PlatformActionDTO struct {
	Action     string `json:"action"`
	ActorEmail string `json:"actorEmail"`
	Reason     string `json:"reason"`
	OccurredAt string `json:"occurredAt"`
}

type OrgDetailDTO struct {
	Org             OrgListDTO          `json:"org"`
	LegalName       string              `json:"legalName"`
	CreatedByEmail  string              `json:"createdByEmail"`
	Members         []OrgMemberDTO      `json:"members"`
	EnabledModules  []string            `json:"enabledModules"`
	PlatformActions []PlatformActionDTO `json:"platformActions"`
}

type UserListDTO struct {
	ID                string `json:"id"`
	Email             string `json:"email"`
	DisplayName       string `json:"displayName"`
	IsPlatformAdmin   bool   `json:"isPlatformAdmin"`
	EmailVerified     bool   `json:"emailVerified"`
	Locked            bool   `json:"locked"`
	LockedUntil       string `json:"lockedUntil"`
	OrganizationCount int    `json:"organizationCount"`
	LastActivityAt    string `json:"lastActivityAt"`
	CreatedAt         string `json:"createdAt"`
	// CanImpersonate is false for platform admins and for the viewer themselves.
	CanImpersonate bool `json:"canImpersonate"`
}

type UserListPageDTO struct {
	Items    []UserListDTO `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
	Query    string        `json:"query"`
	Sort     ListSortDTO   `json:"sort"`
}

func fmtTime(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func toOrgListDTO(o OrgRow) OrgListDTO {
	return OrgListDTO{
		ID: o.ID, Name: o.Name, Slug: o.Slug,
		MemberCount: o.MemberCount, CreatedAt: fmtTime(&o.CreatedAt),
	}
}

func toOrgListDTOs(rows []OrgRow) []OrgListDTO {
	out := make([]OrgListDTO, 0, len(rows))
	for _, o := range rows {
		out = append(out, toOrgListDTO(o))
	}
	return out
}

func toUserListDTO(u UserRow, viewerID string, now time.Time) UserListDTO {
	isAdmin := u.Role == authctx.RoleAdmin
	return UserListDTO{
		ID: u.ID, Email: u.Email, DisplayName: u.DisplayName,
		IsPlatformAdmin: isAdmin, EmailVerified: u.EmailVerified,
		Locked: u.Locked(now), LockedUntil: fmtTime(u.LockedUntil),
		OrganizationCount: u.OrganizationCount, LastActivityAt: fmtTime(u.LastActivityAt),
		CreatedAt: fmtTime(&u.CreatedAt), CanImpersonate: !isAdmin && u.ID != viewerID,
	}
}

func toUserListDTOs(rows []UserRow, viewerID string, now time.Time) []UserListDTO {
	out := make([]UserListDTO, 0, len(rows))
	for _, u := range rows {
		out = append(out, toUserListDTO(u, viewerID, now))
	}
	return out
}

func toOverviewDTO(o Overview, viewerID string, now time.Time) OverviewDTO {
	return OverviewDTO{
		Organizations: o.Organizations, Users: o.Users, LockedUsers: o.LockedUsers,
		NewOrganizations: o.NewOrganizations, NewUsers: o.NewUsers,
		RecentDays:          int(recentWindow / (24 * time.Hour)),
		RecentOrganizations: toOrgListDTOs(o.RecentOrganizations),
		RecentUsers:         toUserListDTOs(o.RecentUsers, viewerID, now),
	}
}

func toOrgDetailDTO(d OrgDetail, viewerID string) OrgDetailDTO {
	out := OrgDetailDTO{
		Org: toOrgListDTO(d.Org), LegalName: d.LegalName, CreatedByEmail: d.CreatedByEmail,
		EnabledModules:  d.EnabledModules,
		Members:         make([]OrgMemberDTO, 0, len(d.Members)),
		PlatformActions: make([]PlatformActionDTO, 0, len(d.PlatformActions)),
	}
	for _, a := range d.PlatformActions {
		out.PlatformActions = append(out.PlatformActions, PlatformActionDTO{
			Action: a.Action, ActorEmail: a.ActorEmail, Reason: a.Reason, OccurredAt: fmtTime(&a.OccurredAt),
		})
	}
	for _, m := range d.Members {
		out.Members = append(out.Members, OrgMemberDTO{
			UserID: m.UserID, Email: m.Email, DisplayName: m.DisplayName, Role: m.Role,
			JoinedAt: fmtTime(&m.JoinedAt), CanImpersonate: m.UserID != viewerID && m.PlatformRole != authctx.RoleAdmin,
		})
	}
	return out
}
