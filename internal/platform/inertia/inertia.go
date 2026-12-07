package inertia

import (
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"sync"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	gonertia "github.com/romsar/gonertia/v2"
)

//go:embed root.html
var rootHTML string

var (
	mu     sync.RWMutex
	engine *gonertia.Inertia
	flashP *sessionFlash
)

// Init configures the global Inertia engine and Vite integration.
func Init(cfg config.Config) error {
	version, err := assetVersion()
	if err != nil {
		slog.Warn("inertia asset version fallback", "err", err)
		version = "dev"
	}

	flashP = newSessionFlash()
	i, err := gonertia.New(rootHTML,
		gonertia.WithVersion(version),
		gonertia.WithFlashProvider(flashP),
	)
	if err != nil {
		return err
	}

	shareProps(i, cfg)

	if err := i.ShareTemplateFunc("opencarritoViteHead", func() (template.HTML, error) {
		return viteHeadHTML()
	}); err != nil {
		return fmt.Errorf("share opencarritoViteHead: %w", err)
	}

	mu.Lock()
	engine = i
	mu.Unlock()
	return nil
}

func shareProps(i *gonertia.Inertia, _ config.Config) {
	i.ShareProp("appName", "Opencarrito")
	i.ShareProp("csrfToken", csrfProp{})
	i.ShareProp("auth", authProp{})
	i.ShareProp("flash", flashProp{})
	i.ShareProp("nav", navProp{})
	i.ShareProp("impersonation", impersonationProp{})
}

type ctxRequestKey struct{}

func requestFromContext(ctx context.Context) (*http.Request, bool) {
	r, ok := ctx.Value(ctxRequestKey{}).(*http.Request)
	return r, ok
}

// Middleware attaches request to context for shared props and wraps Inertia responses.
func Middleware(next http.Handler) http.Handler {
	mu.RLock()
	i := engine
	mu.RUnlock()
	if i == nil {
		return next
	}
	return i.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := contextWithRequest(r)
		if u, ok := authctx.UserFromContext(r.Context()); ok {
			ctx = WithFlashKey(ctx, u.ID)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	}))
}

func contextWithRequest(r *http.Request) context.Context {
	ctx := r.Context()
	return context.WithValue(ctx, ctxRequestKey{}, r)
}
