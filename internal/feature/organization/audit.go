package organization

import (
	"context"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
)

// changedOrgFields devuelve los nombres (no los valores) de los campos de identidad
// que cambian con upd respecto de before.
func changedOrgFields(before Organization, upd OrgUpdate) []string {
	var out []string
	check := func(name, old, next string) {
		if strings.TrimSpace(old) != strings.TrimSpace(next) {
			out = append(out, name)
		}
	}
	check("name", before.Name, upd.Name)
	check("legal_name", before.LegalName, upd.LegalName)
	check("trade_name", before.TradeName, upd.TradeName)
	check("address_line1", before.AddressLine1, upd.AddressLine1)
	check("city", before.City, upd.City)
	check("province", before.Province, upd.Province)
	check("email", before.Email, upd.Email)
	check("phone", before.Phone, upd.Phone)
	// Industry: "" means "unchanged" in an OrgUpdate. The stored code is read
	// through the registry so a legacy/unknown value compares as the default.
	if upd.IndustryCode != "" && upd.IndustryCode != industry.Get(before.IndustryCode).Code {
		out = append(out, "industry_code")
	}
	return out
}

// recordTaxRate registra un evento de tasa de impuesto con nombre y porcentaje.
func (s *Service) recordTaxRate(ctx context.Context, action string, tr TaxRate) {
	s.audit.Record(ctx, audit.Entry{OrgID: tr.OrgID, Action: action,
		EntityType: audit.EntityTaxRate, EntityID: tr.ID,
		Metadata: map[string]any{"name": tr.Name, "percent": tr.Percent, "is_default": tr.IsDefault}})
}
