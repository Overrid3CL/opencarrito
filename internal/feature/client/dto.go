package client

import (
	"time"
)

type AddressDTO struct {
	Street1    string `json:"street_1"`
	Street2    string `json:"street_2"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

type LeadSourceDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type ClientListDTO struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	TaxID               string `json:"taxId"`
	ClientType          string `json:"clientType"`
	ClientTypeLabel     string `json:"clientTypeLabel"`
	LocationCount       int    `json:"locationCount"`
	OpenWorkCount       int    `json:"openWorkCount"`
	PendingBalance      int64  `json:"pendingBalance"`
	LastActivityAt      string `json:"lastActivityAt"`
	PrimaryContactEmail string `json:"primaryContactEmail"`
	PrimaryContactPhone string `json:"primaryContactPhone"`
}

type ListPageDTO struct {
	Items      []ClientListDTO `json:"items"`
	Total      int             `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"pageSize"`
	Query      string          `json:"query"`
	TypeFilter string          `json:"typeFilter"`
	ListFilter string          `json:"listFilter"`
	// Sort es el orden realmente aplicado ({by:"", dir:""} = por defecto).
	Sort ListSortDTO `json:"sort"`
}

// ListSortDTO describe el orden vigente del listado para las cabeceras.
type ListSortDTO struct {
	By  string `json:"by"`
	Dir string `json:"dir"`
}

type LocationDTO struct {
	ID                   string     `json:"id"`
	Name                 string     `json:"name"`
	ServiceAddress       AddressDTO `json:"serviceAddress"`
	TaxRateID            string     `json:"taxRateId"`
	BillingSameAsService bool       `json:"billingSameAsService"`
	BillingAddress       AddressDTO `json:"billingAddress"`
	AccessNotes          string     `json:"accessNotes"`
	InternalNotes        string     `json:"internalNotes"`
	CustomData           string     `json:"customData"`
}

type ContactDTO struct {
	ID               string `json:"id"`
	ClientLocationID string `json:"clientLocationId"`
	Name             string `json:"name"`
	Role             string `json:"role"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	IsBillingContact bool   `json:"isBillingContact"`
	CustomData       string `json:"customData"`
}

type ClientDetailDTO struct {
	ID                      string        `json:"id"`
	ClientType              string        `json:"clientType"`
	Name                    string        `json:"name"`
	LegalName               string        `json:"legalName"`
	TaxID                   string        `json:"taxId"`
	PrimaryAddress          AddressDTO    `json:"primaryAddress"`
	InternalNotes           string        `json:"internalNotes"`
	SourceID                string        `json:"sourceId"`
	Status                  string        `json:"status"`
	PrimaryContactName      string        `json:"primaryContactName"`
	PrimaryContactPhone     string        `json:"primaryContactPhone"`
	PrimaryContactEmail     string        `json:"primaryContactEmail"`
	PrimaryContactRole      string        `json:"primaryContactRole"`
	PrimaryContactIsBilling bool          `json:"primaryContactIsBilling"`
	CustomData              string        `json:"customData"`
	Locations               []LocationDTO `json:"locations"`
	Contacts                []ContactDTO  `json:"contacts"`
}

func toAddressDTO(a Address) AddressDTO {
	return AddressDTO{
		Street1: a.Street1, Street2: a.Street2, City: a.City,
		Province: a.Province, PostalCode: a.PostalCode, Country: a.Country,
	}
}

func toLeadSourceDTOList(items []LeadSource) []LeadSourceDTO {
	out := make([]LeadSourceDTO, len(items))
	for i, ls := range items {
		out[i] = LeadSourceDTO{ID: ls.ID, Label: ls.Label}
	}
	return out
}

func clientTypeLabel(t string) string {
	switch t {
	case ClientTypeEmpresa:
		return "Empresa"
	case ClientTypePersona:
		return "Persona natural"
	default:
		return t
	}
}

func toListDTO(items []ListItem) []ClientListDTO {
	out := make([]ClientListDTO, len(items))
	for i, item := range items {
		out[i] = ClientListDTO{
			ID: item.ID, Name: item.Name, TaxID: item.TaxID, ClientType: item.ClientType,
			ClientTypeLabel: clientTypeLabel(item.ClientType),
			LocationCount:   item.LocationCount, OpenWorkCount: item.OpenWorkCount,
			PendingBalance:      item.PendingBalance,
			LastActivityAt:      item.LastActivityAt.Format(time.RFC3339),
			PrimaryContactEmail: item.PrimaryContactEmail,
			PrimaryContactPhone: item.PrimaryContactPhone,
		}
	}
	return out
}

func toDetailDTO(d ClientDetail) ClientDetailDTO {
	c := d.Client
	locDTOs := make([]LocationDTO, len(d.Locations))
	for i, loc := range d.Locations {
		locDTOs[i] = LocationDTO{
			ID: loc.ID, Name: loc.Name,
			ServiceAddress:       toAddressDTO(parseAddressJSON(loc.ServiceAddress)),
			TaxRateID:            loc.TaxRateID,
			BillingSameAsService: loc.BillingSameAsService,
			BillingAddress:       toAddressDTO(parseAddressJSON(loc.BillingAddress)),
			AccessNotes:          loc.AccessNotes,
			InternalNotes:        loc.InternalNotes,
			CustomData:           loc.CustomData,
		}
	}
	ctDTOs := make([]ContactDTO, len(d.Contacts))
	for i, ct := range d.Contacts {
		ctDTOs[i] = ContactDTO{
			ID: ct.ID, ClientLocationID: ct.ClientLocationID, Name: ct.Name, Role: ct.Role,
			Email: ct.Email, Phone: ct.Phone, IsBillingContact: ct.IsBillingContact, CustomData: ct.CustomData,
		}
	}
	return ClientDetailDTO{
		ID: c.ID, ClientType: c.ClientType, Name: c.Name, LegalName: c.LegalName, TaxID: c.TaxID,
		PrimaryAddress: toAddressDTO(parseAddressJSON(c.PrimaryAddress)),
		InternalNotes:  c.InternalNotes, SourceID: c.SourceID, Status: c.Status,
		PrimaryContactName: c.PrimaryContactName, PrimaryContactPhone: c.PrimaryContactPhone,
		PrimaryContactEmail: c.PrimaryContactEmail, PrimaryContactRole: c.PrimaryContactRole,
		PrimaryContactIsBilling: c.PrimaryContactIsBilling,
		CustomData:              c.CustomData, Locations: locDTOs, Contacts: ctDTOs,
	}
}

func emptyDetailDTO() ClientDetailDTO {
	return ClientDetailDTO{
		ClientType:     ClientTypePersona,
		PrimaryAddress: AddressDTO{},
		CustomData:     "{}",
		Locations:      []LocationDTO{},
		Contacts:       []ContactDTO{},
	}
}
