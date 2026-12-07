package client

// Helpers used by the public API (internal/feature/apiv1) so it can reuse this
// feature's service without duplicating its storage conventions.

// ParseAddress decodes the JSON address stored in clients/client_locations.
func ParseAddress(raw string) Address { return parseAddressJSON(raw) }

// BundleFromDetail converts a stored client back into the input accepted by
// Service.Update, preserving every field (including the ones a caller may not be
// allowed to see, such as internal notes). PATCH-style updates start from it and
// overwrite only what the caller sent.
func BundleFromDetail(d ClientDetail) BundleInput {
	c := d.Client
	in := BundleInput{
		ClientType: c.ClientType, Name: c.Name, LegalName: c.LegalName, TaxID: c.TaxID,
		PrimaryAddress: parseAddressJSON(c.PrimaryAddress), InternalNotes: c.InternalNotes,
		SourceID:           c.SourceID,
		PrimaryContactName: c.PrimaryContactName, PrimaryContactPhone: c.PrimaryContactPhone,
		PrimaryContactEmail: c.PrimaryContactEmail, PrimaryContactRole: c.PrimaryContactRole,
		PrimaryContactIsBilling: c.PrimaryContactIsBilling,
		CustomData:              c.CustomData,
	}
	for _, l := range d.Locations {
		in.Locations = append(in.Locations, LocationFromStored(l))
	}
	for _, ct := range d.Contacts {
		in.Contacts = append(in.Contacts, ContactFromStored(ct))
	}
	return in
}

// LocationFromStored converts a stored location into its input form.
func LocationFromStored(l Location) LocationInput {
	return LocationInput{
		ID: l.ID, Name: l.Name, ServiceAddress: parseAddressJSON(l.ServiceAddress),
		TaxRateID: l.TaxRateID, BillingSameAsService: l.BillingSameAsService,
		BillingAddress: parseAddressJSON(l.BillingAddress), AccessNotes: l.AccessNotes,
		InternalNotes: l.InternalNotes, CustomData: l.CustomData,
	}
}

// ContactFromStored converts a stored contact into its input form.
func ContactFromStored(ct Contact) ContactInput {
	return ContactInput{
		ID: ct.ID, ClientLocationID: ct.ClientLocationID, Name: ct.Name, Role: ct.Role,
		Email: ct.Email, Phone: ct.Phone, IsBillingContact: ct.IsBillingContact, CustomData: ct.CustomData,
	}
}
