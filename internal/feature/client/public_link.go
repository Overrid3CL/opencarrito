package client

import (
	"context"
	"errors"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// PublicLinkResourceType is the resource_type stored in public_links for a
// client summary.
const PublicLinkResourceType = "client"

// publicClientComponent is the Inertia page rendered for a shared client.
const publicClientComponent = "PublicLink/Client"

// PublicLinkResolver makes a client shareable through a signed public link
// ("Compartir" on the client page). It implements publiclink.Resolver and is
// registered in cmd/api with publiclink Service.MustRegisterResolver.
//
// What a visitor sees is a SUMMARY built from the allowlist DTOs below: contact
// details and locations. Internal notes, access notes, custom data, tax ids,
// billing flags, lead source, ids and anything about other entities are never
// copied into it, so adding a field to the domain model cannot leak it here.
type PublicLinkResolver struct {
	repo Repository
}

func NewPublicLinkResolver(repo Repository) *PublicLinkResolver {
	return &PublicLinkResolver{repo: repo}
}

var _ publiclink.Resolver = (*PublicLinkResolver)(nil)

func (*PublicLinkResolver) Type() string { return PublicLinkResourceType }

// Lookup confirms the client exists, is active and belongs to the user's
// organization; a client of another organization answers like a missing one.
func (r *PublicLinkResolver) Lookup(ctx context.Context, sc scope.Scope, clientID string) (string, error) {
	d, err := r.repo.GetDetail(ctx, sc, clientID)
	if errors.Is(err, ErrNotFound) {
		return "", publiclink.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if d.Client.Status == StatusArchived {
		return "", publiclink.ErrNotFound
	}
	return d.Client.Name, nil
}

// Render builds the public summary. The organization comes from the link, never
// from the visitor; there is no user in ctx, so the scope is built here on
// purpose (the only place outside scope.RequireOrg that does it).
func (r *PublicLinkResolver) Render(ctx context.Context, link publiclink.Link) (publiclink.Page, error) {
	if link.OrgID == "" || link.ResourceType != PublicLinkResourceType {
		return publiclink.Page{}, publiclink.ErrResourceUnavailable
	}
	d, err := r.repo.GetDetail(ctx, scope.Scope{OrgID: link.OrgID}, link.ResourceID)
	if errors.Is(err, ErrNotFound) {
		return publiclink.Page{}, publiclink.ErrResourceUnavailable
	}
	if err != nil {
		return publiclink.Page{}, err
	}
	if d.Client.Status == StatusArchived {
		return publiclink.Page{}, publiclink.ErrResourceUnavailable
	}
	return publiclink.Page{
		Component: publicClientComponent,
		Props:     map[string]any{"client": toPublicClientDTO(d)},
	}, nil
}

// PublicAddressDTO is the visitor-safe view of an address (no region/comuna ids).
type PublicAddressDTO struct {
	Street1    string `json:"street1"`
	Street2    string `json:"street2"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postalCode"`
	Country    string `json:"country"`
}

// PublicContactDTO is a contact person with no ids and no billing flags.
type PublicContactDTO struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

// PublicLocationDTO is a location with no ids, tax rate or notes of any kind.
type PublicLocationDTO struct {
	Name    string           `json:"name"`
	Address PublicAddressDTO `json:"address"`
}

// PublicClientDTO is the whole public summary of a client.
type PublicClientDTO struct {
	Name      string              `json:"name"`
	LegalName string              `json:"legalName"`
	TypeLabel string              `json:"typeLabel"`
	Contact   *PublicContactDTO   `json:"contact"`
	Address   PublicAddressDTO    `json:"address"`
	Contacts  []PublicContactDTO  `json:"contacts"`
	Locations []PublicLocationDTO `json:"locations"`
}

func toPublicAddress(raw string) PublicAddressDTO {
	a := parseAddressJSON(raw)
	return PublicAddressDTO{
		Street1: a.Street1, Street2: a.Street2, City: a.City,
		Province: a.Province, PostalCode: a.PostalCode, Country: a.Country,
	}
}

func toPublicClientDTO(d ClientDetail) PublicClientDTO {
	c := d.Client
	out := PublicClientDTO{
		Name:      c.Name,
		TypeLabel: clientTypeLabel(c.ClientType),
		Address:   toPublicAddress(c.PrimaryAddress),
		Contacts:  []PublicContactDTO{},
		Locations: []PublicLocationDTO{},
	}
	if c.ClientType == ClientTypeEmpresa && !strings.EqualFold(strings.TrimSpace(c.LegalName), strings.TrimSpace(c.Name)) {
		out.LegalName = c.LegalName
	}
	if strings.TrimSpace(c.PrimaryContactName) != "" || strings.TrimSpace(c.PrimaryContactPhone) != "" ||
		strings.TrimSpace(c.PrimaryContactEmail) != "" {
		out.Contact = &PublicContactDTO{
			Name: c.PrimaryContactName, Role: c.PrimaryContactRole,
			Phone: c.PrimaryContactPhone, Email: c.PrimaryContactEmail,
		}
	}
	for _, ct := range d.Contacts {
		out.Contacts = append(out.Contacts, PublicContactDTO{Name: ct.Name, Role: ct.Role, Phone: ct.Phone, Email: ct.Email})
	}
	for _, l := range d.Locations {
		out.Locations = append(out.Locations, PublicLocationDTO{Name: l.Name, Address: toPublicAddress(l.ServiceAddress)})
	}
	return out
}
