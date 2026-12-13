package publicapi

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
)

// Mount registers every non-nil route with its middleware chain.
func Mount(r chi.Router, f *Feature, limiter ratelimit.Limiter) {
	if f == nil {
		return
	}
	if limiter == nil {
		limiter = ratelimit.NewMemory()
	}
	apiPerMin := f.cfg.PublicAPIRateLimitPerMin
	if apiPerMin <= 0 {
		apiPerMin = 120
	}
	orderPerMin := f.cfg.PublicOrderRateLimitPerMin
	if orderPerMin <= 0 {
		orderPerMin = 20
	}
	quotePerMin := f.cfg.PublicQuoteRateLimitPerMin
	if quotePerMin <= 0 {
		quotePerMin = 60
	}
	ipLimit := limiter.LimitBy(apiPerMin, time.Minute, nil, tooManyRequests)
	orderLimit := limiter.LimitBy(orderPerMin, time.Minute, nil, tooManyRequests)
	quoteLimit := limiter.LimitBy(quotePerMin, time.Minute, nil, tooManyRequests)
	hookLimit := limiter.LimitBy(apiPerMin, time.Minute, nil, tooManyRequests)

	r.Route(Prefix, func(r chi.Router) {
		r.Use(corsMiddleware)
		r.Use(ipLimit)
		r.NotFound(notFound)
		r.MethodNotAllowed(methodNotAllowed)

		if f.Routes.PaymentReturn != nil {
			r.Get("/orders/{token}/payments/{payment_id}/return", f.Routes.PaymentReturn)
			r.Post("/orders/{token}/payments/{payment_id}/return", f.Routes.PaymentReturn)
		}

		r.Group(func(r chi.Router) {
			r.Use(f.authenticate)
			r.Use(f.authorizeOrigin)
			if f.Routes.Config != nil {
				r.Get("/config", f.Routes.Config)
			}
			if f.Routes.Comunas != nil {
				r.Get("/comunas", f.Routes.Comunas)
			}
			if f.Routes.GetOrder != nil {
				r.Get("/orders/{token}", f.Routes.GetOrder)
			}
			if f.Routes.CreatePayment != nil {
				r.Post("/orders/{token}/payments", f.Routes.CreatePayment)
			}
			if f.Routes.CreateQuote != nil {
				r.With(quoteLimit).Post("/quotes", f.Routes.CreateQuote)
			}
			if f.Routes.CreateOrder != nil {
				r.With(orderLimit).Post("/orders", f.Routes.CreateOrder)
			}
		})
	})

	if f.Routes.GatewayHook != nil {
		r.Route(HooksPrefix, func(r chi.Router) {
			r.Use(hookLimit)
			r.Post("/{gateway}/{payment_id}", f.Routes.GatewayHook)
		})
	}
}
