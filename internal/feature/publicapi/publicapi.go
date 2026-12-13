// Package publicapi es la superficie /api/public/v1 que consume el widget.
// Es el único lugar donde se registran esas rutas: las demás features entregan handlers.
package publicapi

import (
	"context"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

const (
	Prefix      = "/api/public/v1"
	HooksPrefix = "/api/hooks"
	KeyHeader   = "X-Opencarrito-Key"
)

// Routes holds the handlers of the public surface. A nil handler is not
// mounted. Paths are fixed in Mount; features only provide handlers.
type Routes struct {
	Config        http.HandlerFunc // GET  {Prefix}/config
	Comunas       http.HandlerFunc // GET  {Prefix}/comunas
	CreateQuote   http.HandlerFunc // POST {Prefix}/quotes
	CreateOrder   http.HandlerFunc // POST {Prefix}/orders
	GetOrder      http.HandlerFunc // GET  {Prefix}/orders/{token}
	CreatePayment http.HandlerFunc // POST {Prefix}/orders/{token}/payments
	PaymentReturn http.HandlerFunc // GET and POST {Prefix}/orders/{token}/payments/{payment_id}/return — no key
	GatewayHook   http.HandlerFunc // POST {HooksPrefix}/{gateway}/{payment_id} — no key
}

// GatewayInfo is one entry of Config.gateways.
type GatewayInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// GatewayLister tells which gateways a store can charge with in a mode.
// f1a-04-pagos provides the implementation; nil means "none".
type GatewayLister interface {
	EnabledGateways(ctx context.Context, orgID string, livemode bool) ([]GatewayInfo, error)
}

// Feature agrupa las rutas públicas y la tienda que las autentica.
type Feature struct {
	Routes   Routes
	Gateways GatewayLister
	stores   *store.Service
	cfg      config.Config
}

func New(stores *store.Service, cfg config.Config) *Feature {
	return &Feature{stores: stores, cfg: cfg}
}
