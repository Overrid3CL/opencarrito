package coupon

import (
	"errors"
	"strings"
	"time"
)

const (
	KindPercent = "percent"
	KindFixed   = "fixed"

	// MaxValue es el máximo de un monto (amount.Max).
	MaxValue = 999_999_999_999
	// MaxUsesLimit es el tope más alto que cabe en INTEGER.
	MaxUsesLimit = 2_147_483_647
)

var (
	ErrNotFound      = errors.New("coupon: not found")
	ErrDuplicateCode = errors.New("coupon: duplicate code")
)

// Coupon es un código de descuento de una organización.
type Coupon struct {
	ID          string
	OrgID       string
	Code        string
	Kind        string
	Value       int64
	MinSubtotal int64
	MaxUses     *int
	StartsAt    *time.Time
	EndsAt      *time.Time
	Enabled     bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Usage son los usos de un cupón: pedidos pagados o pendientes y vigentes, por modo.
type Usage struct {
	Live int
	Test int
}

// Available dice si el cupón se puede usar en el instante now, dado cuántos
// usos lleva en el modo del pedido.
func (c Coupon) Available(now time.Time, uses int) bool {
	if !c.Enabled {
		return false
	}
	if c.StartsAt != nil && c.StartsAt.After(now) {
		return false
	}
	if c.EndsAt != nil && !now.Before(*c.EndsAt) {
		return false
	}
	return c.MaxUses == nil || uses < *c.MaxUses
}

// Estados de la lista del panel.
const (
	StatusActive    = "active"
	StatusDisabled  = "disabled"
	StatusScheduled = "scheduled"
	StatusExpired   = "expired"
	StatusExhausted = "exhausted"
)

// Status resume el estado para la lista. liveUses son los usos en modo real.
// Orden: deshabilitado, vencido, programado, agotado, activo.
func (c Coupon) Status(now time.Time, liveUses int) string {
	switch {
	case !c.Enabled:
		return StatusDisabled
	case c.EndsAt != nil && !now.Before(*c.EndsAt):
		return StatusExpired
	case c.StartsAt != nil && c.StartsAt.After(now):
		return StatusScheduled
	case c.MaxUses != nil && liveUses >= *c.MaxUses:
		return StatusExhausted
	default:
		return StatusActive
	}
}

// NormalizeCode recorta espacios y pasa a mayúsculas. ok es falso si el
// resultado no cumple ^[A-Z0-9_-]{3,40}$.
func NormalizeCode(raw string) (code string, ok bool) {
	code = strings.ToUpper(strings.TrimSpace(raw))
	if len(code) < 3 || len(code) > 40 {
		return code, false
	}
	for i := 0; i < len(code); i++ {
		c := code[i]
		if (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '_' && c != '-' {
			return code, false
		}
	}
	return code, true
}

// Input es lo que el panel envía al crear o editar. En la edición Code se ignora.
type Input struct {
	Code        string
	Kind        string
	Value       int64
	MinSubtotal int64
	MaxUses     *int
	StartsAt    *time.Time
	EndsAt      *time.Time
}

// ValidationError lleva un mensaje por campo.
type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "coupon: validation" }
