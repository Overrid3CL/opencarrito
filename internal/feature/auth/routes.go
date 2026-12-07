package auth

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *Handler, sess *session.Store, cfg config.Config, resolver authctx.Resolver, limiter ratelimit.Limiter, extraAuth ...func(http.Handler) http.Handler) {
	_ = limiter // WorkOS handles rate limiting

	// WorkOS AuthKit routes - no session required
	r.Get("/login", h.ShowLogin)
	r.Post("/login", h.Login)
	r.Get("/register", h.ShowRegister)
	r.Post("/register", h.Register)
	r.Get("/auth/callback", h.WorkOSCallback)

	// Authenticated routes
	r.Group(func(r chi.Router) {
		r.Use(appmw.RequireAuth(sess, resolver))
		for _, mw := range extraAuth {
			r.Use(mw)
		}
		r.Post("/logout", h.Logout)
		r.Get("/account", h.ShowAccount)
		r.Get("/account/avatar", h.ServeAvatar)
		r.Post("/account/avatar", h.UploadAvatar)
		r.Post("/account/avatar/delete", h.DeleteAvatar)
		r.Post("/account/profile", h.UpdateProfile)
		r.With(appmw.DenyImpersonation).Post("/account/sessions/revoke-all", h.RevokeAllSessions)
		r.With(appmw.DenyImpersonation).Post("/account/sessions/{id}/revoke", h.RevokeSession)
		r.With(appmw.DenyImpersonation).Get("/account/export", h.ExportAccountData)
		r.With(appmw.DenyImpersonation, appmw.RequireFreshSession(sess, cfg.Session.FreshAge)).Post("/account/delete", h.DeleteAccount)
		r.Post("/account/notifications", h.UpdateNotifications)
		
		// Stubs for removed OAuth/2FA routes (redirects only)
		r.Get("/account/oauth/{provider}/link", h.OAuthLinkStart)
		r.Post("/account/oauth/{provider}/unlink", h.OAuthUnlink)
		r.Post("/account/2fa/backup-codes/regenerate", h.RegenerateBackupCodes)
	})

}
