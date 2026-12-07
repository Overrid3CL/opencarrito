package admin

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts the platform admin panel (/admin/*) and the
// impersonation exit endpoint on the ROOT router.
//
// It must NOT be mounted inside the tenant groups: the routes intentionally sit
// outside RequireTenant and OptionalActiveOrg so an
// operator without an organization (or whose own org has no subscription) can
// still enter, and so that a support session on a tenant with an expired
// subscription can always be exited.
//
// Cada mount recibe el router del grupo /admin para añadir pantallas de otras
// features (p. ej. outbox.Feature.MountAdmin) bajo el mismo rol de plataforma,
// DenyImpersonation y CSRF, sin que admin importe esas features.
func RegisterRoutes(r chi.Router, h *Handler, sess *session.Store, resolver authctx.Resolver, freshAge time.Duration, mounts ...func(chi.Router)) {
	r.Group(func(r chi.Router) {
		r.Use(appmw.RequireAuth(sess, resolver))
		// Defence in depth: support sessions can never reach the panel, and the
		// platform role is checked both from the context and (uncached) from the DB.
		r.Use(appmw.DenyImpersonation)
		r.Use(appmw.RequirePlatformRole(authctx.RoleAdmin))
		r.Use(h.RequireCurrentPlatformAdmin)

		r.Route("/admin", func(r chi.Router) {
			r.Get("/", h.Index)
			r.Get("/organizations", h.Organizations)
			r.Get("/organizations/{id}", h.Organization)
			// Subscription feature removed - no org actions
			r.Get("/users", h.Users)
			r.Post("/users/{id}/unlock", h.UnlockUser)
			r.Post("/users/{id}/revoke-sessions", h.RevokeUserSessions)
			r.With(appmw.RequireFreshSession(sess, freshAge)).Post("/users/{id}/impersonate", h.Impersonate)
			for _, mount := range mounts {
				mount(r)
			}
		})
	})

	// Exit of a support session: any authenticated session may call it (it is a
	// no-op unless the session is an impersonation one).
	r.Group(func(r chi.Router) {
		r.Use(appmw.RequireAuth(sess, resolver))
		r.Post("/impersonation/stop", h.StopImpersonation)
	})
}
