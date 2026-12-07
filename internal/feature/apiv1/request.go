package apiv1

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/client"
)

const maxBodyBytes = 1 << 20 // 1 MiB

// Request bodies. Pointers distinguish "omitted" (keep the stored value on
// PATCH) from an explicit empty value. Unknown fields are rejected so a typo (or
// an attempt to send a field the API does not accept, e.g. internal_notes) is an
// error instead of being silently ignored.
type addressBody struct {
	Street1    string `json:"street_1"`
	Street2    string `json:"street_2"`
	City       string `json:"city"`
	Province   string `json:"province"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

type primaryContactBody struct {
	Name      *string `json:"name"`
	Role      *string `json:"role"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	IsBilling *bool   `json:"is_billing"`
}

type locationBody struct {
	ID                   string       `json:"id"`
	Name                 string       `json:"name"`
	Address              addressBody  `json:"address"`
	BillingSameAsService *bool        `json:"billing_same_as_service"`
	BillingAddress       *addressBody `json:"billing_address"`
	AccessNotes          string       `json:"access_notes"`
}

type contactBody struct {
	ID         string `json:"id"`
	LocationID string `json:"location_id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	IsBilling  bool   `json:"is_billing"`
}

type clientBody struct {
	Type           *string             `json:"type"`
	Name           *string             `json:"name"`
	LegalName      *string             `json:"legal_name"`
	TaxID          *string             `json:"tax_id"`
	Address        *addressBody        `json:"address"`
	PrimaryContact *primaryContactBody `json:"primary_contact"`
	Locations      *[]locationBody     `json:"locations"`
	Contacts       *[]contactBody      `json:"contacts"`
}

// bodyError is a client mistake in the request envelope (400 / 415).
type bodyError struct {
	status  int
	code    string
	message string
}

func (e *bodyError) Error() string { return e.message }

// decodeBody reads one JSON object (max 1 MiB, strict fields) into dst.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" {
		mt, _, err := mime.ParseMediaType(ct)
		if err != nil || mt != "application/json" {
			return &bodyError{http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type debe ser application/json."}
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		switch {
		case errors.Is(err, io.EOF):
			return &bodyError{http.StatusBadRequest, "bad_request", "El cuerpo de la petición está vacío."}
		case errors.As(err, &tooBig):
			return &bodyError{http.StatusRequestEntityTooLarge, "payload_too_large", "El cuerpo supera 1 MiB."}
		default:
			return &bodyError{http.StatusBadRequest, "bad_request", "JSON inválido: " + err.Error()}
		}
	}
	if dec.More() {
		return &bodyError{http.StatusBadRequest, "bad_request", "El cuerpo debe contener un único objeto JSON."}
	}
	return nil
}

func toAddressInput(a addressBody) client.Address {
	return client.Address{
		Street1: a.Street1, Street2: a.Street2, City: a.City, Province: a.Province,
		PostalCode: a.PostalCode, Country: strings.ToUpper(strings.TrimSpace(a.Country)),
	}
}

// applyBody overlays the request on the base bundle (empty for POST, the stored
// client for PATCH). existing carries the stored children so that list items that
// reuse an id keep the fields the API does not expose (tax rate, internal notes).
func applyBody(in *client.BundleInput, existing *client.ClientDetail, b clientBody) {
	if b.Type != nil {
		in.ClientType = *b.Type
	}
	if b.Name != nil {
		in.Name = *b.Name
	}
	if b.LegalName != nil {
		in.LegalName = *b.LegalName
	}
	if b.TaxID != nil {
		in.TaxID = *b.TaxID
	}
	if b.Address != nil {
		in.PrimaryAddress = toAddressInput(*b.Address)
	}
	if pc := b.PrimaryContact; pc != nil {
		if pc.Name != nil {
			in.PrimaryContactName = *pc.Name
		}
		if pc.Role != nil {
			in.PrimaryContactRole = *pc.Role
		}
		if pc.Email != nil {
			in.PrimaryContactEmail = *pc.Email
		}
		if pc.Phone != nil {
			in.PrimaryContactPhone = *pc.Phone
		}
		if pc.IsBilling != nil {
			in.PrimaryContactIsBilling = *pc.IsBilling
		}
	}
	if b.Locations != nil {
		in.Locations = buildLocations(existing, *b.Locations)
	}
	if b.Contacts != nil {
		in.Contacts = buildContacts(existing, *b.Contacts)
	}
	if in.CustomData == "" {
		in.CustomData = "{}"
	}
}

func buildLocations(existing *client.ClientDetail, items []locationBody) []client.LocationInput {
	stored := map[string]client.Location{}
	if existing != nil {
		for _, l := range existing.Locations {
			stored[l.ID] = l
		}
	}
	out := make([]client.LocationInput, 0, len(items))
	for _, it := range items {
		li := client.LocationInput{CustomData: "{}", BillingSameAsService: true}
		if s, ok := stored[it.ID]; ok {
			li = client.LocationFromStored(s)
		}
		li.ID = it.ID
		li.Name = it.Name
		li.ServiceAddress = toAddressInput(it.Address)
		li.AccessNotes = it.AccessNotes
		if it.BillingSameAsService != nil {
			li.BillingSameAsService = *it.BillingSameAsService
		}
		if it.BillingAddress != nil {
			li.BillingAddress = toAddressInput(*it.BillingAddress)
		}
		if li.BillingSameAsService {
			li.BillingAddress = li.ServiceAddress
		}
		out = append(out, li)
	}
	return out
}

func buildContacts(existing *client.ClientDetail, items []contactBody) []client.ContactInput {
	stored := map[string]client.Contact{}
	if existing != nil {
		for _, c := range existing.Contacts {
			stored[c.ID] = c
		}
	}
	out := make([]client.ContactInput, 0, len(items))
	for _, it := range items {
		ci := client.ContactInput{CustomData: "{}"}
		if s, ok := stored[it.ID]; ok {
			ci = client.ContactFromStored(s)
		}
		ci.ID = it.ID
		ci.ClientLocationID = it.LocationID
		ci.Name, ci.Role, ci.Email, ci.Phone = it.Name, it.Role, it.Email, it.Phone
		ci.IsBillingContact = it.IsBilling
		out = append(out, ci)
	}
	return out
}
