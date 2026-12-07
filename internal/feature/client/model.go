package client

import "time"

const (
	ClientTypePersona = "persona_natural"
	ClientTypeEmpresa = "empresa"

	StatusActive   = "active"
	StatusArchived = "archived"
)

// Address is a structured postal address stored as JSON.
type Address struct {
	Street1    string `json:"street_1"`
	Street2    string `json:"street_2"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// BundleInput is the payload for create/update (JSON from Inertia form).
type BundleInput struct {
	ClientType              string          `json:"client_type"`
	Name                    string          `json:"name"`
	LegalName               string          `json:"legal_name"`
	TaxID                   string          `json:"tax_id"`
	PrimaryAddress          Address         `json:"primary_address"`
	InternalNotes           string          `json:"internal_notes"`
	SourceID                string          `json:"source_id"`
	PrimaryContactName      string          `json:"primary_contact_name"`
	PrimaryContactPhone     string          `json:"primary_contact_phone"`
	PrimaryContactEmail     string          `json:"primary_contact_email"`
	PrimaryContactRole      string          `json:"primary_contact_role"`
	PrimaryContactIsBilling bool            `json:"primary_contact_is_billing"`
	CustomData              string          `json:"custom_data"`
	Locations               []LocationInput `json:"locations"`
	Contacts                []ContactInput  `json:"contacts"`
}

type LocationInput struct {
	ID                   string  `json:"id"`
	Name                 string  `json:"name"`
	ServiceAddress       Address `json:"service_address"`
	TaxRateID            string  `json:"tax_rate_id"`
	BillingSameAsService bool    `json:"billing_same_as_service"`
	BillingAddress       Address `json:"billing_address"`
	AccessNotes          string  `json:"access_notes"`
	InternalNotes        string  `json:"internal_notes"`
	CustomData           string  `json:"custom_data"`
}

type ContactInput struct {
	ID               string `json:"id"`
	ClientLocationID string `json:"client_location_id"`
	Name             string `json:"name"`
	Role             string `json:"role"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	IsBillingContact bool   `json:"is_billing_contact"`
	CustomData       string `json:"custom_data"`
}

type LeadSource struct {
	ID        string
	OrgID     string
	Label     string
	SortOrder int
	Active    bool
}

type Client struct {
	ID                      string
	OrgID                   string
	ClientType              string
	Name                    string
	LegalName               string
	TaxID                   string
	PrimaryAddress          string
	InternalNotes           string
	SourceID                string
	Status                  string
	PrimaryContactName      string
	PrimaryContactPhone     string
	PrimaryContactEmail     string
	PrimaryContactRole      string
	PrimaryContactIsBilling bool
	CustomData              string
	CreatedBy               string
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

type Location struct {
	ID                   string
	ClientID             string
	OrgID                string
	Name                 string
	ServiceAddress       string
	TaxRateID            string
	BillingSameAsService bool
	BillingAddress       string
	AccessNotes          string
	InternalNotes        string
	CustomData           string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type Contact struct {
	ID               string
	ClientID         string
	OrgID            string
	ClientLocationID string
	Name             string
	Role             string
	Email            string
	Phone            string
	IsBillingContact bool
	CustomData       string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ClientDetail is a client with nested locations and contacts.
type ClientDetail struct {
	Client    Client
	Locations []Location
	Contacts  []Contact
}

// ListItem is a row for the clients index.
type ListItem struct {
	Client
	LocationCount  int
	OpenWorkCount  int
	PendingBalance int64 // cents; 0 until finance module (m06)
	LastActivityAt time.Time
}

type Filter struct {
	Query      string
	Type       string
	ListFilter string // open_work | pending_balance
	// Sort y SortDir vienen de la URL sin validar: el repositorio los resuelve
	// contra su lista blanca (listsort) y un valor desconocido cae al orden por defecto.
	Sort     string
	SortDir  string
	Page     int
	PageSize int
}

const (
	ListFilterOpenWork       = "open_work"
	ListFilterPendingBalance = "pending_balance"
)
