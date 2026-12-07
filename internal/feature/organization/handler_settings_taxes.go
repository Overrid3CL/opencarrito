package organization

import (
	"net/http"
	"strconv"

	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
)

type TaxRateDTO struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Percent   float64 `json:"percent"`
	IsDefault bool    `json:"isDefault"`
}

func toTaxRateDTOs(items []TaxRate) []TaxRateDTO {
	out := make([]TaxRateDTO, len(items))
	for i, tr := range items {
		out[i] = TaxRateDTO{ID: tr.ID, Name: tr.Name, Percent: tr.Percent, IsDefault: tr.IsDefault}
	}
	return out
}

func (h *Handler) ShowSettingsTaxes(w http.ResponseWriter, r *http.Request) {
	_, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	rates, err := h.svc.ListTaxRates(r.Context(), org.ID)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	props := h.settingsProps(r, org)
	props["taxRates"] = toTaxRateDTOs(rates)
	_ = inertia.Render(w, r, "Settings/Taxes", props)
}

func (h *Handler) UpdateSettingsTax(w http.ResponseWriter, r *http.Request) {
	member, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	percent, err := strconv.ParseFloat(r.FormValue("percent"), 64)
	if err != nil || percent <= 0 {
		inertia.SetFlash(w, h.cfg, flash.Danger, "Porcentaje inválido", "Ingresa un número mayor que cero.")
		inertia.Redirect(w, r, "/settings/taxes", http.StatusSeeOther)
		return
	}
	isDefault := r.FormValue("is_default") == "true" || r.FormValue("is_default") == "1" || r.FormValue("is_default") == "on"
	if _, err := h.svc.UpsertTaxRate(r.Context(), member.OrgID, r.FormValue("id"), r.FormValue("name"), percent, isDefault); err != nil {
		inertia.SetFlash(w, h.cfg, flash.Danger, "No se pudo guardar la tasa", "Verifica los datos e intenta de nuevo.")
	} else {
		inertia.SetFlash(w, h.cfg, flash.Success, "Tasa guardada", "La tasa de impuesto fue guardada.")
	}
	inertia.Redirect(w, r, "/settings/taxes", http.StatusSeeOther)
}

func (h *Handler) DeleteSettingsTax(w http.ResponseWriter, r *http.Request) {
	member, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteTaxRate(r.Context(), member.OrgID, r.FormValue("id")); err != nil {
		inertia.SetFlash(w, h.cfg, flash.Danger, err.Error())
	} else {
		inertia.SetFlash(w, h.cfg, flash.Success, "Tasa eliminada", "La tasa fue removida de la configuración.")
	}
	inertia.Redirect(w, r, "/settings/taxes", http.StatusSeeOther)
}
