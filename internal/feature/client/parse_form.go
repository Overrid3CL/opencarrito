package client

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// ParseBundleFromRequest reads create/update payload from form (JSON bundle field or flat fields).
func ParseBundleFromRequest(r *http.Request) (BundleInput, error) {
	if err := r.ParseForm(); err != nil {
		return BundleInput{}, err
	}
	if raw := strings.TrimSpace(r.FormValue("bundle")); raw != "" {
		var in BundleInput
		if err := json.Unmarshal([]byte(raw), &in); err != nil {
			return BundleInput{}, err
		}
		return normalizeBundle(in), nil
	}
	return parseFlatBundle(r), nil
}

func normalizeBundle(in BundleInput) BundleInput {
	in.Name = strings.TrimSpace(in.Name)
	if in.CustomData == "" {
		in.CustomData = "{}"
	}
	for i := range in.Locations {
		if in.Locations[i].CustomData == "" {
			in.Locations[i].CustomData = "{}"
		}
		in.Locations[i].ServiceAddress.Country = strings.ToUpper(strings.TrimSpace(in.Locations[i].ServiceAddress.Country))
		in.Locations[i].BillingAddress.Country = strings.ToUpper(strings.TrimSpace(in.Locations[i].BillingAddress.Country))
	}
	for i := range in.Contacts {
		if in.Contacts[i].CustomData == "" {
			in.Contacts[i].CustomData = "{}"
		}
	}
	in.PrimaryAddress.Country = strings.ToUpper(strings.TrimSpace(in.PrimaryAddress.Country))
	return in
}

func parseFlatBundle(r *http.Request) BundleInput {
	in := BundleInput{
		ClientType:          r.FormValue("client_type"),
		Name:                r.FormValue("name"),
		LegalName:           r.FormValue("legal_name"),
		TaxID:               r.FormValue("tax_id"),
		InternalNotes:       r.FormValue("internal_notes"),
		SourceID:            r.FormValue("source_id"),
		PrimaryContactName:  r.FormValue("primary_contact_name"),
		PrimaryContactPhone: r.FormValue("primary_contact_phone"),
		PrimaryContactEmail: r.FormValue("primary_contact_email"),
		PrimaryContactRole:  r.FormValue("primary_contact_role"),
		PrimaryContactIsBilling: r.FormValue("primary_contact_is_billing") == "1" ||
			r.FormValue("primary_contact_is_billing") == "true",
		CustomData: r.FormValue("custom_data"),
		PrimaryAddress: Address{
			Street1: r.FormValue("primary_street_1"), Street2: r.FormValue("primary_street_2"),
			City: r.FormValue("primary_city"), Province: r.FormValue("primary_province"),
			PostalCode: r.FormValue("primary_postal_code"),
			Country:    strings.ToUpper(strings.TrimSpace(r.FormValue("primary_country"))),
		},
	}
	if in.CustomData == "" {
		in.CustomData = "{}"
	}
	locCount, _ := strconv.Atoi(r.FormValue("location_count"))
	for i := 0; i < locCount; i++ {
		p := "locations[" + strconv.Itoa(i) + "]_"
		same := r.FormValue(p+"billing_same") == "1" || r.FormValue(p+"billing_same") == "true"
		loc := LocationInput{
			ID:   r.FormValue(p + "id"),
			Name: r.FormValue(p + "name"),
			ServiceAddress: Address{
				Street1: r.FormValue(p + "street_1"), Street2: r.FormValue(p + "street_2"),
				City: r.FormValue(p + "city"), Province: r.FormValue(p + "province"),
				PostalCode: r.FormValue(p + "postal_code"),
				Country:    strings.ToUpper(strings.TrimSpace(r.FormValue(p + "country"))),
			},
			TaxRateID:            r.FormValue(p + "tax_rate_id"),
			BillingSameAsService: same,
			AccessNotes:          r.FormValue(p + "access_notes"),
			InternalNotes:        r.FormValue(p + "internal_notes"),
			CustomData:           r.FormValue(p + "custom_data"),
		}
		if loc.CustomData == "" {
			loc.CustomData = "{}"
		}
		if !same {
			loc.BillingAddress = Address{
				Street1: r.FormValue(p + "billing_street_1"), Street2: r.FormValue(p + "billing_street_2"),
				City: r.FormValue(p + "billing_city"), Province: r.FormValue(p + "billing_province"),
				PostalCode: r.FormValue(p + "billing_postal_code"),
				Country:    strings.ToUpper(strings.TrimSpace(r.FormValue(p + "billing_country"))),
			}
		}
		in.Locations = append(in.Locations, loc)
	}
	ctCount, _ := strconv.Atoi(r.FormValue("contact_count"))
	for i := 0; i < ctCount; i++ {
		p := "contacts[" + strconv.Itoa(i) + "]_"
		in.Contacts = append(in.Contacts, ContactInput{
			ID: r.FormValue(p + "id"), ClientLocationID: r.FormValue(p + "location_id"),
			Name: r.FormValue(p + "name"), Role: r.FormValue(p + "role"),
			Email: r.FormValue(p + "email"), Phone: r.FormValue(p + "phone"),
			IsBillingContact: r.FormValue(p+"is_billing") == "1",
			CustomData:       coalesceCustom(r.FormValue(p + "custom_data")),
		})
	}
	return in
}

func coalesceCustom(s string) string {
	if strings.TrimSpace(s) == "" {
		return "{}"
	}
	return s
}

// ValidationFieldErrors maps domain errors to form field keys.
func ValidationFieldErrors(err error) map[string]string {
	switch err {
	case ErrInvalidName:
		return map[string]string{"name": "El nombre del cliente es obligatorio"}
	case ErrInvalidType:
		return map[string]string{"client_type": "Selecciona un tipo de cliente válido"}
	case ErrContactRequired:
		return map[string]string{"_contact": "Indica al menos un teléfono o correo en el contacto principal o en un contacto adicional"}
	case ErrInvalidCountry:
		return map[string]string{"primary_country": "El país debe ser un código ISO de dos letras (ej. CL)"}
	case ErrInvalidTaxID:
		return map[string]string{"tax_id": "Identificador fiscal inválido"}
	case ErrTaxIDRequired:
		return map[string]string{"tax_id": "El identificador fiscal es obligatorio para empresas"}
	case ErrBillingContact:
		return map[string]string{"_contact": "Solo puede haber un contacto de facturación"}
	case ErrDuplicateEmail:
		return map[string]string{"primary_contact_email": "Este correo ya está registrado para otro cliente"}
	case ErrOrgRequired:
		return map[string]string{"_error": "Selecciona una organización activa"}
	case ErrInvalidReference:
		return map[string]string{"_error": "Una de las referencias enviadas (origen, impuesto o sede) no es válida"}
	}
	return nil
}
