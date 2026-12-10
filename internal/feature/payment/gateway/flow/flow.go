package flow

import (
	"net/http"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
)

const ID = "flow"

// URLs y rutas documentadas en docs/pasarelas/flow.md.
const (
	baseURLTest = "https://sandbox.flow.cl/api"
	baseURLLive = "https://www.flow.cl/api"
	pathCreate  = "/payment/create"
	pathStatus  = "/payment/getStatus"
)

// Options configura las URL y el cliente. Los vacíos usan los valores documentados.
type Options struct {
	BaseURLTest string
	BaseURLLive string
	HTTPClient  *http.Client
}

// Gateway cobra con Flow. No guarda estado y no reintenta.
type Gateway struct {
	testURL string
	liveURL string
	http    *http.Client
}

func New(opts Options) *Gateway {
	testURL := strings.TrimRight(strings.TrimSpace(opts.BaseURLTest), "/")
	if testURL == "" {
		testURL = baseURLTest
	}
	liveURL := strings.TrimRight(strings.TrimSpace(opts.BaseURLLive), "/")
	if liveURL == "" {
		liveURL = baseURLLive
	}
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &Gateway{testURL: testURL, liveURL: liveURL, http: client}
}

func (g *Gateway) ID() string    { return ID }
func (g *Gateway) Label() string { return "Flow" }

func (g *Gateway) CredentialFields() []payment.CredentialField {
	return []payment.CredentialField{
		{Key: "api_key", Label: "API Key", Secret: false, Hint: true},
		{Key: "secret_key", Label: "Secret Key", Secret: true, Hint: false},
	}
}

// LiveReady es falso hasta la compra de prueba de f1a-12-verificar-flow.
func (g *Gateway) LiveReady() bool { return false }

func (g *Gateway) base(livemode bool) string {
	if livemode {
		return g.liveURL
	}
	return g.testURL
}
