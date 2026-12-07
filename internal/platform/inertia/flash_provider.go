package inertia

import (
	"context"
	"sync"

	gonertia "github.com/romsar/gonertia/v2"
)

// sessionFlash stores validation errors keyed by a request-scoped id (set before redirect).
type sessionFlash struct {
	mu     sync.RWMutex
	errors map[string]gonertia.ValidationErrors
}

func newSessionFlash() *sessionFlash {
	return &sessionFlash{errors: make(map[string]gonertia.ValidationErrors)}
}

type flashKey struct{}

// WithFlashKey attaches a flash session key to context (e.g. user id).
func WithFlashKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, flashKey{}, key)
}

func flashKeyFrom(ctx context.Context) string {
	k, _ := ctx.Value(flashKey{}).(string)
	return k
}

func (p *sessionFlash) FlashErrors(ctx context.Context, errors gonertia.ValidationErrors) error {
	key := flashKeyFrom(ctx)
	if key == "" {
		return nil
	}
	p.mu.Lock()
	p.errors[key] = errors
	p.mu.Unlock()
	return nil
}

func (p *sessionFlash) GetErrors(ctx context.Context) (gonertia.ValidationErrors, error) {
	key := flashKeyFrom(ctx)
	if key == "" {
		return nil, nil
	}
	p.mu.Lock()
	errs := p.errors[key]
	delete(p.errors, key)
	p.mu.Unlock()
	return errs, nil
}

func (p *sessionFlash) FlashClearHistory(ctx context.Context) error {
	return nil
}

func (p *sessionFlash) ShouldClearHistory(ctx context.Context) (bool, error) {
	return false, nil
}
