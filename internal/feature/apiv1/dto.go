package apiv1

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/client"
)

// The API has its own DTOs (snake_case) so the public contract does not move
// with the internal models. Deliberately NOT exposed: internal notes (client and
// location), custom_data, source_id, tax_rate_id and created_by.

type address struct {
	Street1    string `json:"street_1"`
	Street2    string `json:"street_2"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

type primaryContact struct {
	Name      string `json:"name"`
	Role      string `json:"role"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	IsBilling bool   `json:"is_billing"`
}

type location struct {
	ID                   string  `json:"id"`
	Name                 string  `json:"name"`
	Address              address `json:"address"`
	BillingSameAsService bool    `json:"billing_same_as_service"`
	BillingAddress       address `json:"billing_address"`
	AccessNotes          string  `json:"access_notes"`
}

type contact struct {
	ID         string `json:"id"`
	LocationID string `json:"location_id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	IsBilling  bool   `json:"is_billing"`
}

// clientSummary is a row of GET /clients.
type clientSummary struct {
	ID             string         `json:"id"`
	Type           string         `json:"type"`
	Name           string         `json:"name"`
	LegalName      string         `json:"legal_name"`
	TaxID          string         `json:"tax_id"`
	Status         string         `json:"status"`
	PrimaryContact primaryContact `json:"primary_contact"`
	LocationCount  int            `json:"location_count"`
	CreatedAt      string         `json:"created_at"`
	UpdatedAt      string         `json:"updated_at"`
}

// clientResource is the full client of GET/POST/PATCH.
type clientResource struct {
	ID             string         `json:"id"`
	Type           string         `json:"type"`
	Name           string         `json:"name"`
	LegalName      string         `json:"legal_name"`
	TaxID          string         `json:"tax_id"`
	Status         string         `json:"status"`
	Address        address        `json:"address"`
	PrimaryContact primaryContact `json:"primary_contact"`
	Locations      []location     `json:"locations"`
	Contacts       []contact      `json:"contacts"`
	CreatedAt      string         `json:"created_at"`
	UpdatedAt      string         `json:"updated_at"`
}

type listMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type listResponse struct {
	Data []clientSummary `json:"data"`
	Meta listMeta        `json:"meta"`
}

type dataResponse[T any] struct {
	Data T `json:"data"`
}

type meResource struct {
	Organization struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"organization"`
	APIKey struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		Prefix    string  `json:"prefix"`
		Scope     string  `json:"scope"`
		ExpiresAt *string `json:"expires_at"`
	} `json:"api_key"`
}

func toMe(p apikey.Principal) meResource {
	var m meResource
	m.Organization.ID, m.Organization.Name, m.Organization.Slug = p.OrgID, p.OrgName, p.OrgSlug
	m.APIKey.ID, m.APIKey.Name, m.APIKey.Prefix, m.APIKey.Scope = p.KeyID, p.Name, p.Prefix, p.Scope
	if p.ExpiresAt != nil {
		s := ts(*p.ExpiresAt)
		m.APIKey.ExpiresAt = &s
	}
	return m
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func toAddress(a client.Address) address {
	return address{
		Street1: a.Street1, Street2: a.Street2, City: a.City, Province: a.Province,
		PostalCode: a.PostalCode, Country: a.Country,
	}
}

func toSummary(it client.ListItem) clientSummary {
	return clientSummary{
		ID: it.ID, Type: it.ClientType, Name: it.Name, LegalName: it.LegalName, TaxID: it.TaxID,
		Status: it.Status,
		PrimaryContact: primaryContact{
			Name: it.PrimaryContactName, Role: it.PrimaryContactRole, Email: it.PrimaryContactEmail,
			Phone: it.PrimaryContactPhone, IsBilling: it.PrimaryContactIsBilling,
		},
		LocationCount: it.LocationCount,
		CreatedAt:     ts(it.CreatedAt), UpdatedAt: ts(it.UpdatedAt),
	}
}

func toResource(d client.ClientDetail) clientResource {
	c := d.Client
	res := clientResource{
		ID: c.ID, Type: c.ClientType, Name: c.Name, LegalName: c.LegalName, TaxID: c.TaxID,
		Status:  c.Status,
		Address: toAddress(client.ParseAddress(c.PrimaryAddress)),
		PrimaryContact: primaryContact{
			Name: c.PrimaryContactName, Role: c.PrimaryContactRole, Email: c.PrimaryContactEmail,
			Phone: c.PrimaryContactPhone, IsBilling: c.PrimaryContactIsBilling,
		},
		Locations: make([]location, 0, len(d.Locations)),
		Contacts:  make([]contact, 0, len(d.Contacts)),
		CreatedAt: ts(c.CreatedAt), UpdatedAt: ts(c.UpdatedAt),
	}
	for _, l := range d.Locations {
		res.Locations = append(res.Locations, location{
			ID: l.ID, Name: l.Name, Address: toAddress(client.ParseAddress(l.ServiceAddress)),
			BillingSameAsService: l.BillingSameAsService,
			BillingAddress:       toAddress(client.ParseAddress(l.BillingAddress)),
			AccessNotes:          l.AccessNotes,
		})
	}
	for _, ct := range d.Contacts {
		res.Contacts = append(res.Contacts, contact{
			ID: ct.ID, LocationID: ct.ClientLocationID, Name: ct.Name, Role: ct.Role,
			Email: ct.Email, Phone: ct.Phone, IsBilling: ct.IsBillingContact,
		})
	}
	return res
}
