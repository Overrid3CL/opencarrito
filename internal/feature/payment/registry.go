package payment

import (
	"context"
	"errors"

	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
)

// Registry holds the gateways in registration order.
type Registry struct {
	order []Registration
	byID  map[string]Registration
}

func NewRegistry() *Registry {
	return &Registry{byID: map[string]Registration{}}
}

// Register rejects a duplicated or empty id.
func (r *Registry) Register(reg Registration) error {
	if r.byID == nil {
		r.byID = map[string]Registration{}
	}
	if reg.Gateway == nil || reg.Config == nil {
		return errors.New("payment: empty gateway id")
	}
	id := reg.Gateway.ID()
	if id == "" {
		return errors.New("payment: empty gateway id")
	}
	if _, ok := r.byID[id]; ok {
		return errors.New("payment: duplicate gateway id")
	}
	r.byID[id] = reg
	r.order = append(r.order, reg)
	return nil
}

// Get returns the registration for id.
func (r *Registry) Get(id string) (Registration, bool) {
	if r == nil {
		return Registration{}, false
	}
	reg, ok := r.byID[id]
	return reg, ok
}

// EnabledGateways implements publicapi.GatewayLister.
func (r *Registry) EnabledGateways(ctx context.Context, orgID string, livemode bool) ([]publicapi.GatewayInfo, error) {
	out := make([]publicapi.GatewayInfo, 0)
	if r == nil {
		return out, nil
	}
	for _, reg := range r.order {
		_, enabled, err := reg.Config.GatewayConfig(ctx, orgID, livemode)
		if err != nil {
			return nil, err
		}
		if !enabled {
			continue
		}
		out = append(out, publicapi.GatewayInfo{ID: reg.Gateway.ID(), Label: reg.Gateway.Label()})
	}
	return out, nil
}
