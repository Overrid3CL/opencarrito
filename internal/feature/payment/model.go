package payment

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const (
	StatusCreated   = "created"
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
	StatusExpired   = "expired"

	TTL            = 30 * time.Minute
	GatewayTimeout = 15 * time.Second
	CreateGrace    = 60 * time.Second
	RecheckEvery   = 2 * time.Minute
	JobBatch       = 50
)

const (
	SourceCreate  = "create"
	SourceWebhook = "webhook"
	SourceReturn  = "return"
	SourceJob     = "job"
)

const (
	ReasonAmountMismatch   = "amount_mismatch"
	ReasonDuplicatePayment = "duplicate_payment"
	ReasonOrderNotPayable  = "order_not_payable"
	ReasonGatewayError     = "gateway_error"
	ReasonCreateAbandoned  = "create_abandoned"
)

const (
	kindCreated    = "created"
	kindTransition = "transition"
	kindReview     = "review"
)

// Payment es un intento de cobro de un pedido.
type Payment struct {
	ID            string
	OrgID         string
	OrderID       string
	Livemode      bool
	Attempt       int
	Gateway       string
	Status        string
	Amount        amount.Minor
	Currency      string
	ProviderRef   string
	RedirectURL   string
	ReturnURL     string
	FailureReason string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	ExpiresAt     time.Time
	LastCheckedAt *time.Time
	PaidAt        *time.Time
}

// Event es una línea de la bitácora de un pago.
type Event struct {
	ID             string
	OrgID          string
	PaymentID      string
	Source         string
	Kind           string
	FromStatus     string
	ToStatus       string
	ProviderStatus string
	Detail         map[string]any
	CreatedAt      time.Time
}

// StartInput es un inicio de pago ya validado en formato.
type StartInput struct {
	Gateway   string
	ReturnURL string
}
