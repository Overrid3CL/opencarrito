package payment

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
)

// Jobs devuelve la revisión periódica de pagos abiertos.
func (f *Feature) Jobs() []jobs.Job {
	return []jobs.Job{{
		Name:     "payment.reconcile",
		Interval: time.Minute,
		Timeout:  4 * time.Minute,
		RunRows: func(ctx context.Context) (int64, error) {
			return f.Service.ReconcileDue(ctx, f.Service.now())
		},
	}}
}
