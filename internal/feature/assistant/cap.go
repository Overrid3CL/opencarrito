package assistant

import "context"

// CapProvider resuelve el tope mensual de usos del asistente de una
// organización. 0 significa sin tope.
//
// La implementación por defecto (FixedCap) lee ASSISTANT_MONTHLY_CAP y aplica el
// mismo valor a toda organización. Para un tope por plan, implementa este puerto
// leyendo el plan de la organización (p. ej. una columna en subscription_plans)
// y pásalo en Options.Caps al construir la feature; nada más cambia. Un error
// del proveedor bloquea el uso (falla cerrado): es preferible a gastar sin tope.
type CapProvider interface {
	MonthlyCap(ctx context.Context, orgID string) (int, error)
}

// FixedCap es el CapProvider por defecto: el mismo tope para toda organización.
type FixedCap int

func (c FixedCap) MonthlyCap(context.Context, string) (int, error) {
	if c < 0 {
		return 0, nil
	}
	return int(c), nil
}
