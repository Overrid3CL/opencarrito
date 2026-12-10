package flow

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

func TestEstadosConocidos(t *testing.T) {
	cases := []struct {
		flow int
		want payment.ProviderStatus
	}{
		{1, payment.ProviderPending},
		{2, payment.ProviderPaid},
		{3, payment.ProviderFailed},
		{4, payment.ProviderCancelled},
	}
	for _, tc := range cases {
		got, err := mapStatus(tc.flow)
		if err != nil || got != tc.want {
			t.Fatalf("estado %d = %s err=%v, quiero %s", tc.flow, got, err, tc.want)
		}
	}
}

func TestEstadoDesconocido(t *testing.T) {
	for _, v := range []int{0, 5, 9, -1} {
		got, err := mapStatus(v)
		if err == nil || got == payment.ProviderPaid {
			t.Fatalf("estado %d = %s err=%v", v, got, err)
		}
	}
}
