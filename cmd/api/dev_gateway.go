package main

import (
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment/gateway/fake"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

// installDevGateway registra la pasarela simulada solo fuera de producción.
func installDevGateway(reg *payment.Registry, cfg config.Config) payment.Simulator {
	if cfg.IsProduction() {
		return nil
	}
	gw := fake.New(cfg.Auth.AppBaseURL)
	_ = reg.Register(payment.Registration{Gateway: gw, Config: gw})
	return gw
}
