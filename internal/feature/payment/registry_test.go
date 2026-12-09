package payment

import (
	"context"
	"errors"
	"testing"
)

type stubGateway struct {
	id, label string
}

func (g stubGateway) ID() string    { return g.id }
func (g stubGateway) Label() string { return g.label }
func (g stubGateway) Create(context.Context, GatewayConfig, CreateInput) (CreateResult, error) {
	return CreateResult{}, nil
}
func (g stubGateway) Fetch(context.Context, GatewayConfig, string) (ProviderState, error) {
	return ProviderState{}, nil
}

type stubConfig struct {
	enabled bool
	err     error
}

func (c stubConfig) GatewayConfig(context.Context, string, bool) (GatewayConfig, bool, error) {
	return GatewayConfig{}, c.enabled, c.err
}

func TestRegistro_IdVacio(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(Registration{Gateway: stubGateway{}, Config: stubConfig{enabled: true}}); err == nil {
		t.Fatal("aceptó un id vacío")
	}
	if err := r.Register(Registration{Config: stubConfig{}}); err == nil {
		t.Fatal("aceptó una pasarela nula")
	}
}

func TestRegistro_IdDuplicado(t *testing.T) {
	r := NewRegistry()
	reg := Registration{Gateway: stubGateway{id: "flow", label: "Flow"}, Config: stubConfig{enabled: true}}
	if err := r.Register(reg); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(reg); err == nil {
		t.Fatal("aceptó un id duplicado")
	}
}

func TestEnabledGateways_OrdenDeRegistro(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(Registration{Gateway: stubGateway{id: "alfa", label: "Alfa"}, Config: stubConfig{enabled: true}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(Registration{Gateway: stubGateway{id: "beta", label: "Beta"}, Config: stubConfig{enabled: false}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(Registration{Gateway: stubGateway{id: "gamma", label: "Gamma"}, Config: stubConfig{enabled: true}}); err != nil {
		t.Fatal(err)
	}
	got, err := r.EnabledGateways(context.Background(), "org", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "alfa" || got[0].Label != "Alfa" || got[1].ID != "gamma" || got[1].Label != "Gamma" {
		t.Fatalf("gateways %#v", got)
	}
	_, err = r.EnabledGateways(context.Background(), "org", false)
	boom := NewRegistry()
	_ = boom.Register(Registration{Gateway: stubGateway{id: "rota", label: "Rota"}, Config: stubConfig{err: errors.New("boom")}})
	if _, err = boom.EnabledGateways(context.Background(), "org", false); err == nil {
		t.Fatal("ocultó el error de la configuración")
	}
}
