package payment

// next returns the status a payment in current moves to when the provider
// reports observed at time now, or "" when nothing changes.
// created no cambia aquí: lo resuelve el flujo de creación.
func next(current string, observed ProviderStatus, expired bool) string {
	switch current {
	case StatusPending:
		switch observed {
		case ProviderPaid:
			return StatusPaid
		case ProviderFailed:
			return StatusFailed
		case ProviderCancelled:
			return StatusCancelled
		case ProviderExpired:
			return StatusExpired
		case ProviderPending:
			if expired {
				return StatusExpired
			}
			return ""
		default:
			return ""
		}
	case StatusFailed, StatusCancelled, StatusExpired:
		if observed == ProviderPaid {
			return StatusPaid
		}
		return ""
	default:
		return ""
	}
}
