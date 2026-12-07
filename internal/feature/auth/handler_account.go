package auth

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	gonertia "github.com/romsar/gonertia/v2"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) ShowAccount(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	data, err := h.buildAccountDTO(r, user.ID, r.URL.Query().Get("error"))
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if err := inertia.Render(w, r, "Account/Index", gonertia.Props{"account": data}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

func (h *Handler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	_ = h.svc.ResendVerification(r.Context(), user.ID)
	inertia.SetFlash(w, h.cfg, flash.Success, "Correo enviado", "Revisa tu bandeja para verificar tu dirección.")
	inertia.Redirect(w, r, "/account")
}

func (h *Handler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := h.svc.RemoveAvatar(r.Context(), user.ID); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if h.invalidateUser != nil {
		h.invalidateUser(user.ID)
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Avatar eliminado", "Tu foto de perfil fue eliminada.")
	inertia.Redirect(w, r, "/account?tab=profile")
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		inertia.Redirect(w, r, "/account?tab=profile&error=invalid")
		return
	}
	if err := h.svc.UpdateDisplayName(r.Context(), user.ID, r.FormValue("display_name")); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if h.invalidateUser != nil {
		h.invalidateUser(user.ID)
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Perfil actualizado", "Tu nombre fue actualizado.")
	inertia.Redirect(w, r, "/account?tab=profile")
}

func (h *Handler) SetPassword(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		inertia.Redirect(w, r, "/account?tab=access&error=invalid")
		return
	}
	newPass := r.FormValue("new_password")
	if newPass != r.FormValue("new_password_confirm") {
		inertia.Redirect(w, r, "/account?tab=access&error=password_mismatch")
		return
	}
	if err := h.svc.SetPassword(r.Context(), user.ID, newPass); err != nil {
		switch {
		case errors.Is(err, ErrInvalidPassword), errors.Is(err, ErrPasswordTooWeak), errors.Is(err, ErrPasswordPwned):
			inertia.Redirect(w, r, "/account?tab=access&error=password")
		default:
			inertia.RenderServerErrorErr(w, r, err)
		}
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Contraseña establecida", "Ahora puedes iniciar sesión con tu nueva contraseña.")
	inertia.Redirect(w, r, "/account?tab=access")
}

func (h *Handler) RevokeAllSessions(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	currentID := ""
	if rec, ok := h.sess.Get(r); ok {
		currentID = rec.ID
	}
	n, err := h.svc.RevokeOtherSessions(r.Context(), user.ID, currentID)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Sesiones cerradas", "Se cerraron "+formatInt(n)+" sesiones activas.")
	inertia.Redirect(w, r, "/account?tab=security")
}

// Backup codes removed - WorkOS AuthKit handles MFA
func (h *Handler) RegenerateBackupCodes(w http.ResponseWriter, r *http.Request) {
	inertia.Redirect(w, r, "/account?tab=security")
}

// OAuth removed - WorkOS handles authentication
func (h *Handler) OAuthLinkStart(w http.ResponseWriter, r *http.Request) {
	inertia.Redirect(w, r, "/account?tab=access")
}

func (h *Handler) OAuthUnlink(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := h.svc.UnlinkOAuth(r.Context(), user.ID, chi.URLParam(r, "provider")); err != nil {
		if errors.Is(err, ErrCannotUnlinkLastAuth) {
			inertia.Redirect(w, r, "/account?tab=access&error=oauth_last")
		} else {
			inertia.Redirect(w, r, "/account?tab=access&error=oauth")
		}
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Cuenta desvinculada", "El proveedor fue desconectado de tu cuenta.")
	inertia.Redirect(w, r, "/account?tab=access")
}

func (h *Handler) RequestEmailChange(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		inertia.Redirect(w, r, "/account?tab=access&error=invalid")
		return
	}
	if err := h.svc.RequestEmailChange(r.Context(), user.ID, r.FormValue("new_email")); err != nil {
		inertia.Redirect(w, r, "/account?tab=access&error=email")
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Confirmación pendiente", "Revisa tu nuevo correo para confirmar el cambio.")
	inertia.Redirect(w, r, "/account?tab=access")
}

func (h *Handler) ConfirmEmailChange(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.ConfirmEmailChange(r.Context(), r.URL.Query().Get("token")); err != nil {
		inertia.Redirect(w, r, "/login?error=token")
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Correo actualizado", "Inicia sesión con tu nuevo correo.")
	h.sess.Clear(w, r)
	inertia.Redirect(w, r, "/login")
}

func (h *Handler) ExportAccountData(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	data, err := h.svc.ExportUserData(r.Context(), user.ID, h.export)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="opencarrito-export.json"`)
	_, _ = w.Write(data)
}

func (h *Handler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		inertia.Redirect(w, r, "/account?tab=privacy&error=invalid")
		return
	}
	if err := h.svc.DeleteAccount(r.Context(), user.ID, r.FormValue("confirm_email"), r.FormValue("password"), r.FormValue("code")); err != nil {
		inertia.Redirect(w, r, "/account?tab=privacy&error=delete")
		return
	}
	h.sess.Clear(w, r)
	inertia.Redirect(w, r, "/login")
}

func (h *Handler) UpdateNotifications(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		inertia.Redirect(w, r, "/account?tab=notifications&error=invalid")
		return
	}
	product := r.FormValue("notify_product") == "1"
	if err := h.svc.SetNotificationPrefs(r.Context(), user.ID, true, product); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Preferencias guardadas", "Tus preferencias de notificaciones fueron actualizadas.")
	inertia.Redirect(w, r, "/account?tab=notifications")
}

func formatInt(n int) string {
	return strconv.Itoa(n)
}
