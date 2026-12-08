package payment

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

// ProviderStatus is what a gateway says about a charge.
type ProviderStatus string

const (
	ProviderPending   ProviderStatus = "pending"
	ProviderPaid      ProviderStatus = "paid"
	ProviderFailed    ProviderStatus = "failed"
	ProviderCancelled ProviderStatus = "cancelled"
	ProviderExpired   ProviderStatus = "expired"
)

// GatewayConfig is what an adapter needs to talk to the provider for one store and mode.
type GatewayConfig struct {
	OrgID       string
	Livemode    bool
	Credentials map[string]string // decrypted; never log it
}

// CreateInput is one charge to open at the provider.
type CreateInput struct {
	PaymentID     string
	OrderNumber   int64
	Amount        amount.Minor
	Currency      string
	Subject       string
	CustomerEmail string
	ReturnURL     string
	NotifyURL     string
	ExpiresAt     time.Time
}

// CreateResult is the provider's handle for a new charge.
type CreateResult struct {
	ProviderRef string
	RedirectURL string
}

// ProviderState is the authoritative result of Gateway.Fetch.
type ProviderState struct {
	Status   ProviderStatus
	Amount   amount.Minor
	Currency string
	PaidAt   *time.Time
	Reason   string
	Detail   map[string]any
}

// Gateway is a payment provider adapter. It never touches the database and
// never decides order states.
type Gateway interface {
	ID() string
	Label() string
	Create(ctx context.Context, cfg GatewayConfig, in CreateInput) (CreateResult, error)
	Fetch(ctx context.Context, cfg GatewayConfig, providerRef string) (ProviderState, error)
}

// ConfigSource says whether a store can use a gateway in a mode, and with what.
// cfg must be returned whenever credentials exist, even if enabled is false:
// Reconcile needs them to check charges created before the gateway was disabled.
type ConfigSource interface {
	GatewayConfig(ctx context.Context, orgID string, livemode bool) (cfg GatewayConfig, enabled bool, err error)
}

// Registration pairs an adapter with the config of each store.
type Registration struct {
	Gateway Gateway
	Config  ConfigSource
}
