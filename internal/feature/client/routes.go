package client

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts client routes on a router that already has RequireAuth and
// the active organization. Reads are open to every member; every mutation is
// authorized on the server by permission key (see permissions.go).
func RegisterRoutes(r chi.Router, h *Handler) {
	canCreate := appmw.RequirePermission(PermCreate)
	canEdit := appmw.RequirePermission(PermEdit)
	canArchive := appmw.RequirePermission(PermArchive)
	canRestore := appmw.RequirePermission(PermRestore)
	// Editing internal notes needs both abilities: seeing them and editing.
	canViewNotes := appmw.RequirePermission(PermViewInternalNotes)

	r.Route("/clients", func(r chi.Router) {
		r.Get("/", h.List)
		r.With(canCreate).Get("/create", h.CreateForm)
		r.With(canCreate).Post("/", h.Create)
		r.Get("/{id}", h.Show)
		r.With(canEdit).Get("/{id}/edit", h.EditForm)
		r.With(canEdit).Put("/{id}", h.Update)
		r.With(canArchive).Post("/{id}/archive", h.Archive)
		r.With(canRestore).Post("/{id}/restore", h.Restore)
		r.With(canEdit, canViewNotes).Patch("/{id}/internal-notes", h.PatchInternalNotes)
	})
}
