package assistant

import (
	"context"
	"time"
)

// Repository persiste las filas de assistant_usages; no hay otro estado: ni
// prompts ni borradores tocan la base de datos.
//
// Toda operación resuelve la organización con scope.RequireOrg(ctx): no existe
// forma de consultar o escribir usos de otra organización.
type Repository interface {
	// InsertUsage registra un uso de la organización y el usuario del contexto
	// (los campos OrgID/UserID de rec se ignoran).
	InsertUsage(ctx context.Context, rec UsageRecord) error
	// CountUsage cuenta los usos de la organización del contexto en [from, to).
	CountUsage(ctx context.Context, from, to time.Time) (int, error)
}
