package client

import "strings"

const maxTaxIDLen = 64

func validateTaxID(taxID string) error {
	if len(strings.TrimSpace(taxID)) > maxTaxIDLen {
		return ErrInvalidTaxID
	}
	return nil
}

func sanitizeTaxID(taxID string) string {
	return strings.TrimSpace(taxID)
}
