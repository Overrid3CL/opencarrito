// Package fake es una pasarela de pago en memoria, solo para desarrollo y pruebas.
package fake

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const ID = "fake"

type charge struct {
	Amount      amount.Minor
	Currency    string
	OrderNumber int64
	ReturnURL   string
	State       payment.ProviderState
}

// Gateway cobra en memoria y no habla con la red.
type Gateway struct {
	mu       sync.Mutex
	base     string
	charges  map[string]*charge
	failNext error
	fetchErr error
	creates  int
	block    chan struct{}
	entered  chan struct{}
}

func New(appBaseURL string) *Gateway {
	return &Gateway{
		base:    strings.TrimRight(strings.TrimSpace(appBaseURL), "/"),
		charges: map[string]*charge{},
	}
}

func (g *Gateway) ID() string    { return ID }
func (g *Gateway) Label() string { return "Pago de prueba" }

func (g *Gateway) Create(ctx context.Context, _ payment.GatewayConfig, in payment.CreateInput) (payment.CreateResult, error) {
	if err := ctx.Err(); err != nil {
		return payment.CreateResult{}, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.creates++
	if g.failNext != nil {
		err := g.failNext
		g.failNext = nil
		return payment.CreateResult{}, err
	}
	ref := in.PaymentID
	g.charges[ref] = &charge{
		Amount: in.Amount, Currency: in.Currency, OrderNumber: in.OrderNumber, ReturnURL: in.ReturnURL,
		State: payment.ProviderState{Status: payment.ProviderPending, Amount: in.Amount, Currency: in.Currency},
	}
	return payment.CreateResult{ProviderRef: ref, RedirectURL: g.base + "/api/dev/fake-gateway/" + ref}, nil
}

func (g *Gateway) Fetch(ctx context.Context, _ payment.GatewayConfig, providerRef string) (payment.ProviderState, error) {
	g.mu.Lock()
	block := g.block
	entered := g.entered
	if entered != nil {
		select {
		case <-entered:
		default:
			close(entered)
		}
	}
	g.mu.Unlock()
	if block != nil {
		select {
		case <-ctx.Done():
			return payment.ProviderState{}, ctx.Err()
		case <-block:
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return payment.ProviderState{}, err
	}
	if g.fetchErr != nil {
		return payment.ProviderState{}, g.fetchErr
	}
	ch, ok := g.charges[providerRef]
	if !ok {
		return payment.ProviderState{}, errors.New("fake: cobro inexistente")
	}
	return cloneState(ch.State), nil
}

// GatewayConfig habilita la pasarela solo en modo de prueba.
func (g *Gateway) GatewayConfig(_ context.Context, orgID string, livemode bool) (payment.GatewayConfig, bool, error) {
	return payment.GatewayConfig{OrgID: orgID, Livemode: livemode}, !livemode, nil
}

// SetState fija el resultado que devolverá Fetch.
func (g *Gateway) SetState(ref string, st payment.ProviderState) {
	g.mu.Lock()
	defer g.mu.Unlock()
	ch, ok := g.charges[ref]
	if !ok {
		g.charges[ref] = &charge{Amount: st.Amount, Currency: st.Currency, State: cloneState(st)}
		return
	}
	ch.State = cloneState(st)
}

// FailNextCreate hace que la próxima creación falle y luego se olvida el error.
func (g *Gateway) FailNextCreate(err error) {
	g.mu.Lock()
	g.failNext = err
	g.mu.Unlock()
}

// FailFetch fija el error de las consultas. nil lo restablece.
func (g *Gateway) FailFetch(err error) {
	g.mu.Lock()
	g.fetchErr = err
	g.mu.Unlock()
}

// CreateCalls cuenta las creaciones, también las que fallan.
func (g *Gateway) CreateCalls() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.creates
}

// BlockFetch hace que Fetch espere hasta que se llame a release.
func (g *Gateway) BlockFetch() (release func()) {
	block := make(chan struct{})
	entered := make(chan struct{})
	g.mu.Lock()
	g.block = block
	g.entered = entered
	g.mu.Unlock()
	return func() {
		g.mu.Lock()
		if g.block == block {
			g.block = nil
			g.entered = nil
		}
		g.mu.Unlock()
		close(block)
	}
}

// WaitFetch espera a que una consulta haya llegado al bloqueo.
func (g *Gateway) WaitFetch(ctx context.Context) error {
	g.mu.Lock()
	entered := g.entered
	g.mu.Unlock()
	if entered == nil {
		return errors.New("fake: BlockFetch no fue llamado")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-entered:
		return nil
	}
}

func cloneState(st payment.ProviderState) payment.ProviderState {
	if st.PaidAt != nil {
		t := *st.PaidAt
		st.PaidAt = &t
	}
	if st.Detail != nil {
		cp := make(map[string]any, len(st.Detail))
		for k, v := range st.Detail {
			cp[k] = v
		}
		st.Detail = cp
	}
	return st
}
