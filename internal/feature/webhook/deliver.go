package webhook

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	userAgent       = "Opencarrito-Webhooks/1"
	maxResponseBody = 64 * 1024
	defaultTimeout  = 10 * time.Second
)

// ErrDestinationNotAllowed is a permanent delivery failure from DialControl.
var ErrDestinationNotAllowed = errors.New("destino no permitido")

// Deliverer envía el POST firmado al destino.
type Deliverer struct {
	client       *http.Client
	allowPrivate bool
	now          func() time.Time
}

// DelivererOptions configura el cliente HTTP del entregador.
type DelivererOptions struct {
	AllowPrivate bool
	Timeout      time.Duration
	// Transport opcional; si es nil se arma uno con DialControl.
	Transport http.RoundTripper
	Now       func() time.Time
}

// NewDeliverer arma un http.Client propio (sin platform/httpclient).
func NewDeliverer(opts DelivererOptions) *Deliverer {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	transport := opts.Transport
	if transport == nil {
		dialer := &net.Dialer{Timeout: timeout, Control: DialControl(opts.AllowPrivate)}
		transport = &http.Transport{
			Proxy:       nil,
			DialContext: dialer.DialContext,
		}
	}
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &Deliverer{
		client: &http.Client{
			Timeout:   timeout,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		allowPrivate: opts.AllowPrivate,
		now:          now,
	}
}

// Now returns the clock used for webhook-timestamp (tests may inject it).
func (d *Deliverer) Now() time.Time {
	if d == nil || d.now == nil {
		return time.Now().UTC()
	}
	return d.now()
}

// Deliver POSTs body to ep.URL with Standard Webhooks headers.
// status is the HTTP status when a response was received (0 on network errors).
func (d *Deliverer) Deliver(ctx context.Context, ep Endpoint, id string, body []byte) (status int, err error) {
	ts := d.Now()
	sig := Sign(ep.Secret, id, ts, body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.URL, strings.NewReader(string(body)))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("webhook-id", id)
	req.Header.Set("webhook-timestamp", strconv.FormatInt(ts.Unix(), 10))
	req.Header.Set("webhook-signature", sig)

	host := requestHost(ep.URL)
	resp, err := d.client.Do(req)
	if err != nil {
		slog.Info("webhook delivery failed", "host", host, "err_kind", classifyNetErr(err))
		if isDestinationDenied(err) {
			return 0, ErrDestinationNotAllowed
		}
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxResponseBody))
	slog.Info("webhook delivery", "host", host, "status", resp.StatusCode)
	return resp.StatusCode, nil
}

func requestHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}

func isDestinationDenied(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrDestinationNotAllowed) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "destino no permitido")
}

func classifyNetErr(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline exceeded"):
		return "tiempo agotado"
	case strings.Contains(msg, "connection refused") || strings.Contains(msg, "connect: connection refused"):
		return "conexión rechazada"
	case strings.Contains(msg, "no such host") || strings.Contains(msg, "lookup"):
		return "DNS"
	case strings.Contains(msg, "tls") || strings.Contains(msg, "certificate") || strings.Contains(msg, "x509"):
		return "TLS"
	case isDestinationDenied(err):
		return "destino no permitido"
	default:
		return "red"
	}
}

// RetryableNetMessage is the merchant-visible error without URL path/query.
func RetryableNetMessage(err error) string {
	kind := classifyNetErr(err)
	if kind == "" {
		return "error de red"
	}
	return kind
}

// HTTPStatusError formats a non-2xx response for last_error.
func HTTPStatusError(status int) string {
	return fmt.Sprintf("HTTP %d", status)
}
