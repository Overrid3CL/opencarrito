package store

import (
	"context"
	"time"
)

// Repository persiste la tienda. Toda consulta que ya conoce la organización
// filtra por org_id en el SQL. FindActiveKey es la excepción: la clave
// publicable identifica a la tienda, igual que el hash de una API key.
type Repository interface {
	Get(ctx context.Context, orgID string) (Store, error)
	// Ensure crea la fila por defecto (copiando el nombre de la organización) y
	// las claves activas que falten, en una transacción. Es idempotente.
	Ensure(ctx context.Context, orgID string, now time.Time, testKey, liveKey PublishableKey) (Store, error)
	Update(ctx context.Context, s Store) error
	ListDomains(ctx context.Context, orgID string) ([]Domain, error)
	AddDomain(ctx context.Context, d Domain) error
	// RemoveDomain borra el dominio de esa organización y devuelve el host.
	// ErrNotFound si el id no es de la organización.
	RemoveDomain(ctx context.Context, orgID, id string) (host string, err error)
	ActiveKeys(ctx context.Context, orgID string) (testKey, liveKey string, err error)
	RotateKey(ctx context.Context, next PublishableKey) error
	FindActiveKey(ctx context.Context, key string) (KeyInfo, error)
	HasDomain(ctx context.Context, orgID, host string) (bool, error)
}
