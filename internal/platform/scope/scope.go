// Package scope resuelve la identidad de acceso a datos (usuario + organización
// activa) que los features con datos de tenant deben usar en servicios y handlers.
//
// Aislamiento entre tenants: toda consulta sobre una tabla de tenant filtra por
// org_id/organization_id dentro del SQL. Este paquete garantiza que el OrgID con
// el que se filtra nunca esté vacío: no existe un scope "personal" sin organización.
package scope

import (
	"context"
	"errors"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

var (
	// ErrUnauthorized indica que no hay usuario autenticado en el contexto.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrNoActiveOrg indica que hay usuario pero ninguna organización activa
	// validada (membresía comprobada) en el contexto.
	ErrNoActiveOrg = errors.New("organization required")
)

// Scope identifica al usuario y a la organización activa sobre la que opera.
// Un Scope obtenido con RequireOrg siempre tiene UserID y OrgID no vacíos.
type Scope struct {
	UserID string
	OrgID  string
	// APIKeyID is set only when the request was authenticated with an API key
	// (/api/v1). In that case UserID is the key's creator (the effective actor
	// for FKs) and APIKeyID tells audit code that the real actor is the key.
	APIKeyID string
}

// RequireOrg devuelve el Scope del request. Falla con ErrUnauthorized si no hay
// usuario autenticado y con ErrNoActiveOrg si no hay organización activa cuya
// membresía haya sido validada por el middleware. Es la única forma soportada de
// construir un Scope desde el contexto: úsala en servicios y handlers de features
// con datos de tenant en lugar de leer orgctx directamente.
func RequireOrg(ctx context.Context) (Scope, error) {
	userID, ok := authctx.UserID(ctx)
	if !ok || userID == "" {
		return Scope{}, ErrUnauthorized
	}
	m, ok := orgctx.OrgMemberFromContext(ctx)
	if !ok || m.OrgID == "" {
		return Scope{}, ErrNoActiveOrg
	}
	sc := Scope{UserID: userID, OrgID: m.OrgID}
	if k, ok := authctx.APIKeyFromContext(ctx); ok {
		sc.APIKeyID = k.ID
	}
	return sc, nil
}
