package organization

import (
	"errors"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/terminology"
	gonertia "github.com/romsar/gonertia/v2"
)

func (h *Handler) settingsProps(r *http.Request, org Organization) gonertia.Props {
	member, _ := orgctx.OrgMemberFromContext(r.Context())
	dto := toOrgSettingsDTO(org)
	if tr, err := h.svc.GetDefaultTaxRate(r.Context(), org.ID); err == nil {
		item := toTaxRateDTOs([]TaxRate{tr})[0]
		dto.DefaultTaxRate = &item
	}
	return gonertia.Props{
		"org":        dto,
		"viewer":     ViewerRoleDTO{OrgID: member.OrgID, UserID: member.UserID, Role: member.Role},
		"industries": IndustryOptions(),
	}
}

func (h *Handler) requireSettingsOrg(w http.ResponseWriter, r *http.Request) (orgctx.OrgMember, Organization, bool) {
	member, ok := orgctx.OrgMemberFromContext(r.Context())
	if !ok {
		inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
		return orgctx.OrgMember{}, Organization{}, false
	}
	org, err := h.svc.GetOrgByID(r.Context(), member.OrgID)
	if err != nil {
		inertia.RenderNotFound(w, r)
		return orgctx.OrgMember{}, Organization{}, false
	}
	return member, org, true
}

func (h *Handler) ShowSettingsIndex(w http.ResponseWriter, r *http.Request) {
	_, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	_ = inertia.Render(w, r, "Settings/Index", h.settingsProps(r, org))
}

func (h *Handler) ShowSettingsGeneral(w http.ResponseWriter, r *http.Request) {
	_, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	props := h.settingsProps(r, org)
	_ = inertia.Render(w, r, "Settings/General", props)
}

func (h *Handler) UpdateSettingsGeneral(w http.ResponseWriter, r *http.Request) {
	member, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	upd := OrgUpdate{
		Name:         r.FormValue("name"),
		LegalName:    r.FormValue("legal_name"),
		TradeName:    r.FormValue("trade_name"),
		AddressLine1: r.FormValue("address_line1"),
		City:         r.FormValue("city"),
		Province:     r.FormValue("province"),
		Email:        r.FormValue("email"),
		Phone:        r.FormValue("phone"),
		// "" (field absent) leaves the industry as it is.
		IndustryCode: r.FormValue("industry_code"),
	}
	updated, err := h.svc.UpdateOrg(r.Context(), member.OrgID, upd)
	if err != nil {
		fieldErrors := map[string]string{}
		switch {
		case errors.Is(err, ErrInvalidIndustry):
			fieldErrors["industry_code"] = err.Error()
		case errors.Is(err, ErrInvalidName):
			fieldErrors["name"] = err.Error()
		case errors.Is(err, ErrInvalidLegalName):
			fieldErrors["legal_name"] = err.Error()
		case errors.Is(err, ErrSlugTaken):
			fieldErrors["name"] = err.Error()
		default:
			fieldErrors["name"] = err.Error()
		}
		props := h.settingsProps(r, org)
		props["org"] = toOrgSettingsDTO(org)
		_ = inertia.ValidationError(w, r, "Settings/General", props, fieldErrors)
		return
	}
	if industry.Get(org.IndustryCode).Code != industry.Get(updated.IndustryCode).Code {
		// The vocabulary is part of the shared nav props: drop the cached
		// resolver and the cached nav of every member so the next request of the
		// organization speaks the new industry.
		terminology.InvalidateCache(member.OrgID)
		inertia.InvalidateNavCacheForOrg(member.OrgID)
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Configuración actualizada", "Los datos de la organización fueron guardados.")
	inertia.Redirect(w, r, "/settings/general", http.StatusSeeOther)
}

func (h *Handler) ShowSettingsModules(w http.ResponseWriter, r *http.Request) {
	_, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	props := h.settingsProps(r, org)
	props["modules"] = toModuleDTOs(org.EnabledModules, org.ModuleSettings)
	_ = inertia.Render(w, r, "Settings/Modules", props)
}

func (h *Handler) UpdateSettingsModule(w http.ResponseWriter, r *http.Request) {
	member, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	code := r.FormValue("module")
	enabled := r.FormValue("enabled") == "true" || r.FormValue("enabled") == "1" || r.FormValue("enabled") == "on"
	_, err := h.svc.SetModuleEnabled(r.Context(), member.OrgID, code, enabled)
	if err != nil {
		fieldErrors := map[string]string{}
		if errors.Is(err, ErrInvalidModule) {
			fieldErrors["module"] = "Módulo no reconocido"
		} else {
			fieldErrors["module"] = err.Error()
		}
		props := h.settingsProps(r, org)
		props["modules"] = toModuleDTOs(org.EnabledModules, org.ModuleSettings)
		_ = inertia.ValidationError(w, r, "Settings/Modules", props, fieldErrors)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Módulos actualizados", "Los cambios están activos para toda la organización.")
	inertia.Redirect(w, r, "/settings/modules", http.StatusSeeOther)
}

func (h *Handler) UpdateSettingsModuleFlag(w http.ResponseWriter, r *http.Request) {
	member, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	code := r.FormValue("module")
	flag := r.FormValue("flag")
	enabled := r.FormValue("enabled") == "true" || r.FormValue("enabled") == "1" || r.FormValue("enabled") == "on"
	_, err := h.svc.SetModuleFlag(r.Context(), member.OrgID, code, flag, enabled)
	if err != nil {
		fieldErrors := map[string]string{}
		if errors.Is(err, ErrInvalidModuleFlag) {
			fieldErrors["flag"] = "Opción no reconocida"
		} else {
			fieldErrors["flag"] = err.Error()
		}
		props := h.settingsProps(r, org)
		props["modules"] = toModuleDTOs(org.EnabledModules, org.ModuleSettings)
		_ = inertia.ValidationError(w, r, "Settings/Modules", props, fieldErrors)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Opción actualizada", "La configuración fue guardada.")
	inertia.Redirect(w, r, "/settings/modules", http.StatusSeeOther)
}

func (h *Handler) ShowSettingsDanger(w http.ResponseWriter, r *http.Request) {
	_, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	_ = inertia.Render(w, r, "Settings/Danger", h.settingsProps(r, org))
}

func (h *Handler) DeleteSettingsOrg(w http.ResponseWriter, r *http.Request) {
	member, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteOrg(r.Context(), member.OrgID); err != nil {
		inertia.SetFlash(w, h.cfg, flash.Danger, err.Error())
		inertia.Redirect(w, r, "/settings/danger", http.StatusSeeOther)
		return
	}
	orgcookie.Clear(w, h.cfg.CookiesSecure())
	inertia.SetFlash(w, h.cfg, flash.Success, "Espacio de trabajo eliminado", "El workspace fue removido del sistema.")
	if h.cfg.Multitenant {
		inertia.Redirect(w, r, "/onboarding/organization", http.StatusSeeOther)
	} else {
		inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
	}
}
