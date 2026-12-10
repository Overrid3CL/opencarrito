package flow

import (
	"fmt"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

// statuses traduce el entero de Flow. Cualquier otro valor es un error.
// Fuente: docs/pasarelas/flow.md, tabla Estados.
var statuses = map[int]payment.ProviderStatus{
	1: payment.ProviderPending,
	2: payment.ProviderPaid,
	3: payment.ProviderFailed,
	4: payment.ProviderCancelled,
}

func mapStatus(v int) (payment.ProviderStatus, error) {
	s, ok := statuses[v]
	if !ok {
		return "", fmt.Errorf("flow: status: unknown %d", v)
	}
	return s, nil
}
