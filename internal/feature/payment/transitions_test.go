package payment

import "testing"

// TestTransiciones_TablaDeEstados recorre las 60 combinaciones de la tabla de design.md:
// 6 estados actuales × 5 estados observados × vencido o no.
func TestTransiciones_TablaDeEstados(t *testing.T) {
	currents := []string{StatusCreated, StatusPending, StatusPaid, StatusFailed, StatusCancelled, StatusExpired}
	observed := []ProviderStatus{ProviderPending, ProviderPaid, ProviderFailed, ProviderCancelled, ProviderExpired}
	wants := map[string]string{
		key(StatusPending, ProviderPaid, false):      StatusPaid,
		key(StatusPending, ProviderPaid, true):       StatusPaid,
		key(StatusPending, ProviderFailed, false):    StatusFailed,
		key(StatusPending, ProviderFailed, true):     StatusFailed,
		key(StatusPending, ProviderCancelled, false): StatusCancelled,
		key(StatusPending, ProviderCancelled, true):  StatusCancelled,
		key(StatusPending, ProviderExpired, false):   StatusExpired,
		key(StatusPending, ProviderExpired, true):    StatusExpired,
		key(StatusPending, ProviderPending, true):    StatusExpired,
		key(StatusFailed, ProviderPaid, false):       StatusPaid,
		key(StatusFailed, ProviderPaid, true):        StatusPaid,
		key(StatusCancelled, ProviderPaid, false):    StatusPaid,
		key(StatusCancelled, ProviderPaid, true):     StatusPaid,
		key(StatusExpired, ProviderPaid, false):      StatusPaid,
		key(StatusExpired, ProviderPaid, true):       StatusPaid,
	}
	n := 0
	for _, cur := range currents {
		for _, obs := range observed {
			for _, expired := range []bool{false, true} {
				n++
				got := next(cur, obs, expired)
				if got != wants[key(cur, obs, expired)] {
					t.Errorf("next(%s, %s, vencido=%v) = %q, want %q", cur, obs, expired, got, wants[key(cur, obs, expired)])
				}
			}
		}
	}
	if n != 60 {
		t.Fatalf("combinaciones %d, want 60", n)
	}
}

func key(current string, observed ProviderStatus, expired bool) string {
	flag := "no"
	if expired {
		flag = "si"
	}
	return current + "|" + string(observed) + "|" + flag
}
