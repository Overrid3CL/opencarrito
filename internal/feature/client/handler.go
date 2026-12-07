package client

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/listsort"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/pagination"
	gonertia "github.com/romsar/gonertia/v2"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc  *Service
	repo *PostgresRepository
	cfg  config.Config
	// assistant es la puerta del asistente de IA (SetAssistant); nil = sin botón.
	assistant AssistantGate
}

func NewHandler(svc *Service, repo *PostgresRepository, cfg config.Config) *Handler {
	return &Handler{svc: svc, repo: repo, cfg: cfg}
}

func (h *Handler) GetDetailDTO(r *http.Request, id string) (ClientDetailDTO, error) {
	detail, err := h.svc.Get(r.Context(), id)
	if err != nil {
		return ClientDetailDTO{}, err
	}
	dto := toDetailDTO(detail)
	if !clientPermissionsFromContext(r.Context()).CanViewInternalNotes {
		redactInternalNotes(&dto)
	}
	return dto, nil
}

func (h *Handler) formProps(r *http.Request, detail *ClientDetailDTO) (gonertia.Props, error) {
	sources, err := h.svc.ListLeadSources(r.Context())
	if err != nil {
		return nil, err
	}
	props := gonertia.Props{
		"leadSources": toLeadSourceDTOList(sources),
	}
	if detail != nil {
		props["client"] = *detail
	}
	return props, nil
}

func (h *Handler) indexProps(r *http.Request, list ListPageDTO) gonertia.Props {
	return gonertia.Props{
		"list":        list,
		"permissions": toPermissionsDTO(clientPermissionsFromContext(r.Context())),
	}
}

// appliedSort devuelve el orden que el repositorio aplicará: una clave fuera de
// la lista blanca cae al orden por defecto y así la cabecera no marca una
// columna que no se ordenó.
func appliedSort(f Filter) ListSortDTO {
	if !listSortSpec.Valid(f.Sort) {
		return ListSortDTO{}
	}
	return ListSortDTO{By: strings.TrimSpace(f.Sort), Dir: listsort.NormalizeDir(f.SortDir)}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if h.repo != nil {
		if member, ok := orgctx.OrgMemberFromContext(r.Context()); ok {
			_ = h.repo.EnsureLeadSources(r.Context(), member.OrgID)
		}
	}
	q := r.URL.Query()
	f := Filter{
		Query:      q.Get("q"),
		Type:       q.Get("type"),
		ListFilter: q.Get("filter"),
		Page:       pagination.ParsePage(q.Get("page")),
		PageSize:   pagination.ParsePageSize(q.Get("page_size")),
		Sort:       q.Get("sort"),
		SortDir:    q.Get("dir"),
	}
	page := f.Page
	emptyList := ListPageDTO{Items: []ClientListDTO{}, Page: page, PageSize: f.PageSize}

	items, total, err := h.svc.List(r.Context(), f)
	if err != nil {
		if errors.Is(err, ErrOrgRequired) {
			props := h.indexProps(r, emptyList)
			props["orgWarning"] = "Selecciona una organización activa en el selector del menú lateral."
			_ = inertia.Render(w, r, "Clients/Index", props)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_ = inertia.Render(w, r, "Clients/Index", h.indexProps(r, ListPageDTO{
		Items: toListDTO(items), Total: total, Page: page, PageSize: f.PageSize,
		Query: f.Query, TypeFilter: f.Type, ListFilter: f.ListFilter,
		Sort: appliedSort(f),
	}))
}

func (h *Handler) CreateForm(w http.ResponseWriter, r *http.Request) {
	d := emptyDetailDTO()
	props, err := h.formProps(r, &d)
	if err != nil {
		if errors.Is(err, ErrOrgRequired) {
			inertia.Redirect(w, r, "/clients")
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_ = inertia.Render(w, r, "Clients/Create", props)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	in, err := ParseBundleFromRequest(r)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_, err = h.svc.Create(r.Context(), in)
	if err != nil {
		if fields := ValidationFieldErrors(err); fields != nil {
			d := bundleToDetailDTO(in)
			props, _ := h.formProps(r, &d)
			_ = inertia.ValidationError(w, r, "Clients/Create", props, fields)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Cliente creado", "El cliente fue agregado al sistema.")
	inertia.Redirect(w, r, "/clients")
}

func (h *Handler) Show(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	props, err := h.buildShowProps(r, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_ = inertia.Render(w, r, "Clients/Show", props)
}

func (h *Handler) EditForm(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	detail, err := h.svc.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	dto := toDetailDTO(detail)
	props, err := h.formProps(r, &dto)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_ = inertia.Render(w, r, "Clients/Edit", props)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := r.ParseForm(); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	fromShow := r.FormValue("_from") == "show"
	in, err := ParseBundleFromRequest(r)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_, err = h.svc.Update(r.Context(), id, in)
	if err != nil {
		if fields := ValidationFieldErrors(err); fields != nil {
			if fromShow {
				props, perr := h.buildShowProps(r, id)
				if perr != nil {
					inertia.RenderServerErrorErr(w, r, perr)
					return
				}
				_ = inertia.ValidationError(w, r, "Clients/Show", props, fields)
				return
			}
			d := bundleToDetailDTO(in)
			d.ID = id
			props, _ := h.formProps(r, &d)
			_ = inertia.ValidationError(w, r, "Clients/Edit", props, fields)
			return
		}
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if fromShow {
		h.renderClientShow(w, r, id, "Cliente actualizado", "Los cambios del cliente fueron guardados.")
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Cliente actualizado", "Los cambios del cliente fueron guardados.")
	inertia.Redirect(w, r, "/clients/"+id)
}

func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Archive(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Cliente archivado", "El cliente fue movido al archivo.")
	inertia.Redirect(w, r, "/clients/"+id)
}

func (h *Handler) Restore(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Restore(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Cliente restaurado", "El cliente está activo nuevamente.")
	inertia.Redirect(w, r, "/clients/"+id)
}

func (h *Handler) PatchInternalNotes(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := r.ParseForm(); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	notes := r.FormValue("internal_notes")
	if err := h.svc.UpdateInternalNotes(r.Context(), id, notes); err != nil {
		if errors.Is(err, ErrArchived) {
			_ = inertia.ValidationError(w, r, "Clients/Show", gonertia.Props{}, map[string]string{
				"internal_notes": "No se pueden editar notas de un cliente archivado.",
			})
			return
		}
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if r.Header.Get("X-Inertia") != "" {
		props, err := h.buildShowProps(r, id)
		if err != nil {
			inertia.RenderServerErrorErr(w, r, err)
			return
		}
		_ = inertia.Render(w, r, "Clients/Show", props)
		return
	}
	inertia.Redirect(w, r, "/clients/"+id)
}

func bundleToDetailDTO(in BundleInput) ClientDetailDTO {
	locDTOs := make([]LocationDTO, len(in.Locations))
	for i, loc := range in.Locations {
		ba := loc.BillingAddress
		if loc.BillingSameAsService {
			ba = loc.ServiceAddress
		}
		locDTOs[i] = LocationDTO{
			ID: loc.ID, Name: loc.Name,
			ServiceAddress: toAddressDTO(loc.ServiceAddress), TaxRateID: loc.TaxRateID,
			BillingSameAsService: loc.BillingSameAsService, BillingAddress: toAddressDTO(ba),
			AccessNotes: loc.AccessNotes, InternalNotes: loc.InternalNotes, CustomData: loc.CustomData,
		}
	}
	ctDTOs := make([]ContactDTO, len(in.Contacts))
	for i, ct := range in.Contacts {
		ctDTOs[i] = ContactDTO{
			ID: ct.ID, ClientLocationID: ct.ClientLocationID, Name: ct.Name, Role: ct.Role,
			Email: ct.Email, Phone: ct.Phone, IsBillingContact: ct.IsBillingContact, CustomData: ct.CustomData,
		}
	}
	cd := in.CustomData
	if cd == "" {
		cd = "{}"
	}
	return ClientDetailDTO{
		ClientType: in.ClientType, Name: in.Name, LegalName: in.LegalName, TaxID: in.TaxID,
		PrimaryAddress: toAddressDTO(in.PrimaryAddress), InternalNotes: in.InternalNotes, SourceID: in.SourceID,
		PrimaryContactName: in.PrimaryContactName, PrimaryContactPhone: in.PrimaryContactPhone,
		PrimaryContactEmail: in.PrimaryContactEmail, PrimaryContactRole: in.PrimaryContactRole,
		PrimaryContactIsBilling: in.PrimaryContactIsBilling,
		CustomData: cd, Locations: locDTOs, Contacts: ctDTOs,
	}
}
