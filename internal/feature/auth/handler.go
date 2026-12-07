package auth

import (
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	gonertia "github.com/romsar/gonertia/v2"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc            *Service
	sess           *session.Store
	audit          AuditLogger
	cfg            config.Config
	export         UserDataExport
	workos         *WorkOSAuthenticator
	postLoginHook  func(w http.ResponseWriter, r *http.Request, userID string)
	invalidateUser func(userID string)
}

func NewHandler(svc *Service, sess *session.Store, cfg config.Config, audit AuditLogger, export UserDataExport, workos *WorkOSAuthenticator) *Handler {
	if audit == nil {
		audit = noopAuditLogger{}
	}
	return &Handler{
		svc:    svc,
		sess:   sess,
		audit:  audit,
		cfg:    cfg,
		export: export,
		workos: workos,
	}
}

func (h *Handler) establishSession(w http.ResponseWriter, r *http.Request, userID string) {
	h.sess.Login(w, r, userID)
	if h.postLoginHook != nil {
		h.postLoginHook(w, r, userID)
	}
}

func (h *Handler) ShowLogin(w http.ResponseWriter, r *http.Request) {
	if h.cfg.AuthDriver == config.AuthDriverDev {
		if err := inertia.Render(w, r, "Auth/DevLogin", nil); err != nil {
			inertia.RenderServerErrorErr(w, r, err)
		}
		return
	}
	// With WorkOS, redirect directly to AuthKit
	h.workos.HandleLogin(w, r)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if h.cfg.AuthDriver == config.AuthDriverDev {
		if err := httpx.EnsureForm(r); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		email := r.PostFormValue("email")
		normalized := strings.ToLower(strings.TrimSpace(email))
		
		addr, err := mail.ParseAddress(normalized)
		if err != nil || addr.Address != normalized {
			_ = inertia.ValidationError(w, r, "Auth/DevLogin", nil, map[string]string{"email": "Correo inválido"})
			return
		}

		user, err := h.svc.repo.FindOrCreateDevUser(r.Context(), normalized, time.Now().UTC())
		if err != nil {
			inertia.RenderServerErrorErr(w, r, err)
			return
		}

		h.establishSession(w, r, user.ID)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	// With WorkOS, redirect to AuthKit (same as ShowLogin)
	h.workos.HandleLogin(w, r)
}

func (h *Handler) ShowRegister(w http.ResponseWriter, r *http.Request) {
	if h.cfg.AuthDriver == config.AuthDriverDev {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	// With WorkOS, redirect directly to AuthKit registration
	h.workos.HandleRegister(w, r)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if h.cfg.AuthDriver == config.AuthDriverDev {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	// With WorkOS, redirect to AuthKit (same as ShowRegister)
	h.workos.HandleRegister(w, r)
}

func (h *Handler) WorkOSCallback(w http.ResponseWriter, r *http.Request) {
	h.workos.HandleCallback(w, r)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if h.cfg.AuthDriver == config.AuthDriverDev {
		h.sess.Clear(w, r)
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	h.workos.HandleLogout(w, r)
}

// Legacy password-based methods removed - WorkOS handles authentication

func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Redirect(w, r, "/login?error=invalid_token", http.StatusFound)
		return
	}
	if err := h.svc.VerifyEmail(r.Context(), token); err != nil {
		http.Redirect(w, r, "/login?error=invalid_token", http.StatusFound)
		return
	}
	flash.SetCookie(w, h.cfg, flash.Success, "Correo verificado", "Ya puedes iniciar sesión.")
	http.Redirect(w, r, "/login", http.StatusFound)
}

func (h *Handler) ShowForgotPassword(w http.ResponseWriter, r *http.Request) {
	if err := inertia.Render(w, r, "Auth/ForgotPassword", gonertia.Props{"sent": r.URL.Query().Get("sent") == "1"}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/forgot-password?error=invalid", http.StatusFound)
		return
	}
	_ = h.svc.RequestPasswordReset(r.Context(), r.FormValue("email"))
	http.Redirect(w, r, "/forgot-password?sent=1", http.StatusFound)
}

func (h *Handler) ShowResetPassword(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Redirect(w, r, "/login?error=invalid_token", http.StatusFound)
		return
	}
	if err := inertia.Render(w, r, "Auth/ResetPassword", gonertia.Props{
		"token": token, "error": r.URL.Query().Get("error"),
	}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/login?error=invalid", http.StatusFound)
		return
	}
	rawToken := r.FormValue("token")
	password := r.FormValue("password")
	if err := h.svc.ResetPassword(r.Context(), rawToken, password); err != nil {
		switch {
		case errors.Is(err, ErrInvalidPassword), errors.Is(err, ErrPasswordTooWeak):
			http.Redirect(w, r, "/reset-password?token="+url.QueryEscape(rawToken)+"&error=password", http.StatusFound)
		default:
			http.Redirect(w, r, "/login?error=invalid_token", http.StatusFound)
		}
		return
	}
	flash.SetCookie(w, h.cfg, flash.Success, "Contraseña actualizada", "Inicia sesión con tu nueva contraseña.")
	http.Redirect(w, r, "/login", http.StatusFound)
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/account?error=invalid", http.StatusFound)
		return
	}
	current := r.FormValue("current_password")
	newPass := r.FormValue("new_password")
	if newPass != r.FormValue("new_password_confirm") {
		http.Redirect(w, r, "/account?tab=access&error=password_mismatch", http.StatusFound)
		return
	}
	if err := h.svc.ChangePassword(r.Context(), user.ID, current, newPass); err != nil {
		switch {
		case errors.Is(err, ErrCurrentPasswordWrong):
			http.Redirect(w, r, "/account?tab=access&error=current", http.StatusFound)
		case errors.Is(err, ErrInvalidPassword), errors.Is(err, ErrPasswordTooWeak), errors.Is(err, ErrPasswordPwned):
			http.Redirect(w, r, "/account?tab=access&error=password", http.StatusFound)
		default:
			inertia.RenderServerErrorErr(w, r, err)
		}
		return
	}
	if rec, ok := h.sess.Get(r); ok {
		_ = h.sess.RevokeOthers(r.Context(), user.ID, rec.ID)
	}
	flash.SetCookie(w, h.cfg, flash.Success, "Contraseña cambiada", "Las demás sesiones fueron cerradas.")
	http.Redirect(w, r, "/account?tab=access", http.StatusFound)
}

func (h *Handler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.UserFromContext(r.Context())
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	sessionID := chi.URLParam(r, "id")
	if err := h.svc.RevokeSession(r.Context(), user.ID, sessionID); err != nil {
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if rec, ok := h.sess.Get(r); ok && rec.ID == sessionID {
		h.sess.Clear(w, r)
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	http.Redirect(w, r, "/account?tab=security", http.StatusFound)
}

func redirectTarget(r *http.Request, fallback string) string {
	next := r.FormValue("next")
	if next == "" {
		next = r.URL.Query().Get("next")
	}
	if next == "" {
		return fallback
	}
	path, err := url.PathUnescape(next)
	if err != nil || path == "" || path[0] != '/' || strings.HasPrefix(path, "//") || path == "/login" || path == "/register" {
		return fallback
	}
	return path
}
