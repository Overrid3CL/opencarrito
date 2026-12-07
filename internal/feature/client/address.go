package client

import (
	"encoding/json"
	"regexp"
	"strings"
)

var countryISO = regexp.MustCompile(`^[A-Z]{2}$`)

func marshalAddress(a Address) string {
	b, _ := json.Marshal(a)
	return string(b)
}

func parseAddressJSON(raw string) Address {
	var a Address
	if raw != "" && raw != "{}" {
		_ = json.Unmarshal([]byte(raw), &a)
	}
	return a
}

func validateCountry(country string) error {
	c := strings.TrimSpace(strings.ToUpper(country))
	if c == "" {
		return nil
	}
	if !countryISO.MatchString(c) {
		return ErrInvalidCountry
	}
	return nil
}

func validateAddressCountries(addr Address) error {
	return validateCountry(addr.Country)
}

func hasChannel(phone, email string) bool {
	return strings.TrimSpace(phone) != "" || strings.TrimSpace(email) != ""
}

func bundleHasContact(in BundleInput) bool {
	if hasChannel(in.PrimaryContactPhone, in.PrimaryContactEmail) {
		return true
	}
	for _, ct := range in.Contacts {
		if strings.TrimSpace(ct.Name) == "" {
			continue
		}
		if hasChannel(ct.Phone, ct.Email) {
			return true
		}
	}
	return false
}

func countBillingContacts(contacts []ContactInput) int {
	n := 0
	for _, ct := range contacts {
		if ct.IsBillingContact {
			n++
		}
	}
	return n
}

func countAllBilling(in BundleInput) int {
	n := 0
	if in.PrimaryContactIsBilling {
		n++
	}
	n += countBillingContacts(in.Contacts)
	return n
}
