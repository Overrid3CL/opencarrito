package middleware

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
)

// ImpersonationBlockedMessage is shown when a sensitive action is attempted
// from a support (impersonation) session.
const ImpersonationBlockedMessage = "Esta acción no está disponible mientras ves la app como otro usuario."

// DenyImpersonation rejects the request with 403 when the session is a support
// session opened by a platform admin ("Entrar como este usuario"). Apply it to
// sensitive account actions (password, email, 2FA, OAuth linking, account
// deletion/export) and to the platform admin panel itself, so a support session
// can neither take over the account nor escalate. It must run after RequireAuth.
func DenyImpersonation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if authctx.IsImpersonating(r.Context()) {
			inertia.RenderForbidden(w, r, ImpersonationBlockedMessage)
			return
		}
		next.ServeHTTP(w, r)
	})
}
