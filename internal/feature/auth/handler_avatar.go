package auth

import (
	"errors"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
)

const avatarFormField = "avatar"

func (h *Handler) ServeAvatar(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	obj, err := h.svc.OpenAvatar(r.Context(), user.ID)
	if err != nil {
		if errors.Is(err, ErrNoAvatar) {
			http.NotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	defer obj.Reader.Close()
	storage.ServeHTTP(w, r, "", obj)
}

func (h *Handler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := r.ParseMultipartForm(avatarMaxBytes + (1 << 20)); err != nil {
		h.avatarUploadFailed(w, r, "invalid")
		return
	}
	file, header, err := r.FormFile(avatarFormField)
	if err != nil {
		h.avatarUploadFailed(w, r, "invalid")
		return
	}
	defer file.Close()

	if header != nil && header.Filename != "" && !allowedAvatarExtension(header.Filename) {
		h.avatarUploadFailed(w, r, "type")
		return
	}

	if err := h.svc.SaveAvatar(r.Context(), user.ID, file, header.Size); err != nil {
		switch {
		case errors.Is(err, ErrAvatarTooLarge):
			h.avatarUploadFailed(w, r, "size")
		case errors.Is(err, ErrInvalidAvatar):
			h.avatarUploadFailed(w, r, "type")
		default:
			inertia.RenderServerErrorErr(w, r, err)
		}
		return
	}
	if h.invalidateUser != nil {
		h.invalidateUser(user.ID)
	}
	h.avatarUploadSuccess(w, r)
}

func (h *Handler) avatarUploadSuccess(w http.ResponseWriter, r *http.Request) {
	inertia.SetFlash(w, h.cfg, flash.Success, "Avatar actualizado", "Tu foto de perfil fue actualizada.")
	inertia.Redirect(w, r, "/account?tab=profile")
}

func (h *Handler) avatarUploadFailed(w http.ResponseWriter, r *http.Request, code string) {
	inertia.SetFlash(w, h.cfg, flash.Danger, avatarErrorMessage(code))
	inertia.Redirect(w, r, "/account?tab=profile&error=avatar_"+code)
}

func avatarErrorMessage(code string) string {
	switch code {
	case "size":
		return "El avatar no puede superar 5 MB."
	case "type":
		return "Formato no permitido. Usa PNG, JPEG o WebP."
	default:
		return "No se pudo subir el avatar."
	}
}
