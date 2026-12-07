package client

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	gonertia "github.com/romsar/gonertia/v2"
)

func (h *Handler) renderClientShow(w http.ResponseWriter, r *http.Request, id, flashMessage string, description ...string) {
	inertia.SetFlash(w, h.cfg, flash.Success, flashMessage, description...)
	desc := ""
	if len(description) > 0 {
		desc = description[0]
	}
	r = r.WithContext(flash.WithFlash(r.Context(), flash.Message{Kind: flash.Success, Message: flashMessage, Description: desc}))
	props, err := h.buildShowProps(r, id)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_ = inertia.Render(w, r, "Clients/Show", props)
}

func (h *Handler) buildShowProps(r *http.Request, id string) (gonertia.Props, error) {
	detail, err := h.svc.Get(r.Context(), id)
	if err != nil {
		return nil, err
	}
	dto := toDetailDTO(detail)

	perms := clientPermissionsFromContext(r.Context())
	if !perms.CanViewInternalNotes {
		// Server-side redaction: a role without access must not receive the notes
		// in the Inertia props at all (hiding them in the UI is not enough).
		redactInternalNotes(&dto)
	}
	if detail.Client.Status == StatusArchived {
		perms.CanArchive = false
	}

	props := gonertia.Props{
		"client":      dto,
		"permissions": toPermissionsDTO(perms),
		"assistant":   h.assistantProps(r.Context()),
	}
	return props, nil
}

// redactInternalNotes blanks every internal-only note of the client DTO (client
// level and per location).
func redactInternalNotes(dto *ClientDetailDTO) {
	dto.InternalNotes = ""
	for i := range dto.Locations {
		dto.Locations[i].InternalNotes = ""
	}
}
