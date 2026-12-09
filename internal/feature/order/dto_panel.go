package order

import "github.com/Overrid3CL/opencarrito/internal/platform/amount"

// PanelEvent es una línea de la bitácora que sí puede ver el panel.
// El detalle crudo de la pasarela no viaja al navegador.
type PanelEvent struct {
	Source         string `json:"source"`
	Kind           string `json:"kind"`
	FromStatus     string `json:"fromStatus"`
	ToStatus       string `json:"toStatus"`
	ProviderStatus string `json:"providerStatus"`
	CreatedAt      string `json:"createdAt"`
}

// PanelPayment es un intento de pago, plano, para el detalle del pedido.
type PanelPayment struct {
	ID            string       `json:"id"`
	Attempt       int          `json:"attempt"`
	Gateway       string       `json:"gateway"`
	Status        string       `json:"status"`
	Amount        amount.Minor `json:"amount"`
	Currency      string       `json:"currency"`
	FailureReason string       `json:"failureReason"`
	ProviderRef   string       `json:"providerRef"`
	CreatedAt     string       `json:"createdAt"`
	UpdatedAt     string       `json:"updatedAt"`
	ExpiresAt     string       `json:"expiresAt"`
	PaidAt        string       `json:"paidAt,omitempty"`
	Events        []PanelEvent `json:"events"`
}
