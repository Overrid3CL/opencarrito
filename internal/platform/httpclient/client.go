// Package httpclient is a small wrapper around net/http meant for
// outbound calls to third-party services. It adds:
//
//   - Per-call timeouts and overall retry budget.
//   - Exponential backoff with full jitter, honoring Retry-After.
//   - Pluggable rate limiter (token bucket; composable).
//   - Structured logging via log/slog.
//   - Helpers to send JSON and multipart/form-data payloads.
//
// The package is intentionally small and free of business logic so it can
// be reused by any feature making outbound HTTP calls.
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

// Options configures Client. All fields are optional; sensible defaults
// are applied by New.
type Options struct {
	BaseURL     string
	HTTPClient  *http.Client
	Timeout     time.Duration
	MaxRetries  int
	BaseBackoff time.Duration
	MaxBackoff  time.Duration
	RateLimiter RateLimiter
	Logger      *slog.Logger
	UserAgent   string
	// DefaultHeaders are added to every request (e.g. Authorization).
	DefaultHeaders http.Header
}

// Client is the wrapper. Build it with New.
type Client struct {
	baseURL        string
	http           *http.Client
	timeout        time.Duration
	maxRetries     int
	baseBackoff    time.Duration
	maxBackoff     time.Duration
	limiter        RateLimiter
	logger         *slog.Logger
	userAgent      string
	defaultHeaders http.Header
}

// ErrMaxRetries is returned when all retry attempts have been exhausted.
var ErrMaxRetries = errors.New("httpclient: retries exhausted")

// New constructs a Client with the provided options. All zero values fall
// back to safe defaults: 30s timeout, 3 retries, 200ms base backoff, 5s
// max backoff, no rate limiter, slog default logger.
func New(opts Options) *Client {
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{}
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 30 * time.Second
	}
	if opts.MaxRetries < 0 {
		opts.MaxRetries = 0
	}
	if opts.MaxRetries == 0 {
		opts.MaxRetries = 3
	}
	if opts.BaseBackoff <= 0 {
		opts.BaseBackoff = 200 * time.Millisecond
	}
	if opts.MaxBackoff <= 0 {
		opts.MaxBackoff = 5 * time.Second
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Client{
		baseURL:        opts.BaseURL,
		http:           opts.HTTPClient,
		timeout:        opts.Timeout,
		maxRetries:     opts.MaxRetries,
		baseBackoff:    opts.BaseBackoff,
		maxBackoff:     opts.MaxBackoff,
		limiter:        opts.RateLimiter,
		logger:         opts.Logger,
		userAgent:      opts.UserAgent,
		defaultHeaders: opts.DefaultHeaders.Clone(),
	}
}

// BaseURL returns the configured base URL.
func (c *Client) BaseURL() string { return c.baseURL }

// BodyFactory builds a fresh request body on every retry. Returning nil is
// allowed (e.g. GET requests). The factory may also return a Content-Type
// hint that will be used as the request header when not already set.
type BodyFactory func() (io.Reader, string, error)

// Request bundles the inputs of Do.
type Request struct {
	Method      string
	Path        string // appended to BaseURL; or absolute URL.
	Header      http.Header
	BodyFactory BodyFactory
}

// Do executes req with retry, rate-limiting and timeout. Callers must
// close the returned response body when err == nil.
func (c *Client) Do(ctx context.Context, req Request) (*http.Response, error) {
	if req.Method == "" {
		return nil, errors.New("httpclient: empty method")
	}
	url := req.Path
	if c.baseURL != "" && !isAbsoluteURL(req.Path) {
		url = c.baseURL + req.Path
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if c.limiter != nil {
			if err := c.limiter.Wait(ctx); err != nil {
				return nil, err
			}
		}
		body, contentType, err := buildBody(req.BodyFactory)
		if err != nil {
			return nil, err
		}
		callCtx, cancel := context.WithTimeout(ctx, c.timeout)
		httpReq, err := http.NewRequestWithContext(callCtx, req.Method, url, body)
		if err != nil {
			cancel()
			return nil, fmt.Errorf("httpclient: build request: %w", err)
		}
		applyHeaders(httpReq, c.defaultHeaders, req.Header, contentType, c.userAgent)

		started := time.Now()
		resp, err := c.http.Do(httpReq)
		latency := time.Since(started)
		c.logger.Debug("httpclient request",
			"method", req.Method,
			"url", url,
			"attempt", attempt+1,
			"latency_ms", latency.Milliseconds(),
			"err", err,
			"status", statusOf(resp),
		)

		if err == nil && !shouldRetry(resp.StatusCode) {
			cancel()
			return resp, nil
		}

		// Retry path. Drain & close to allow connection reuse.
		retryAfter := time.Duration(0)
		if resp != nil {
			retryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			lastErr = fmt.Errorf("httpclient: status %d", resp.StatusCode)
		} else {
			lastErr = err
		}
		cancel()

		if attempt == c.maxRetries {
			break
		}
		wait := c.backoff(attempt, retryAfter)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
	if lastErr == nil {
		return nil, ErrMaxRetries
	}
	return nil, fmt.Errorf("%w: %v", ErrMaxRetries, lastErr)
}

// DoJSON sends body marshalled as JSON and decodes the response into
// dest. dest may be nil to discard the body. On non-2xx the response body
// is read and returned as an *Error.
func (c *Client) DoJSON(ctx context.Context, method, path string, body any, dest any) error {
	factory := func() (io.Reader, string, error) {
		if body == nil {
			return nil, "", nil
		}
		buf, err := json.Marshal(body)
		if err != nil {
			return nil, "", fmt.Errorf("httpclient: marshal: %w", err)
		}
		return bytes.NewReader(buf), "application/json", nil
	}
	resp, err := c.Do(ctx, Request{Method: method, Path: path, BodyFactory: factory})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return readError(resp)
	}
	if dest == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(dest); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("httpclient: decode: %w", err)
	}
	return nil
}

// DoBytes is a low-level helper that returns the entire response body as
// a byte slice. Useful when the upstream returns binary (PDF, XML, etc.).
// The caller does not need to close anything; the body is fully read.
func (c *Client) DoBytes(ctx context.Context, req Request) ([]byte, http.Header, error) {
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.Header, fmt.Errorf("httpclient: read: %w", err)
	}
	if resp.StatusCode >= 400 {
		return data, resp.Header, &Error{Status: resp.StatusCode, Body: data, Header: resp.Header}
	}
	return data, resp.Header, nil
}

// Error is returned by helpers when the upstream replies with a non-2xx
// status. The raw body is preserved so callers can decode provider-
// specific error formats.
type Error struct {
	Status int
	Body   []byte
	Header http.Header
}

func (e *Error) Error() string {
	const max = 256
	body := e.Body
	if len(body) > max {
		body = body[:max]
	}
	return fmt.Sprintf("httpclient: status %d: %s", e.Status, string(body))
}

func readError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	return &Error{Status: resp.StatusCode, Body: body, Header: resp.Header}
}

func (c *Client) backoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		if retryAfter > c.maxBackoff*4 {
			return c.maxBackoff * 4
		}
		return retryAfter
	}
	exp := float64(int(1) << attempt)
	d := time.Duration(float64(c.baseBackoff) * exp)
	if d > c.maxBackoff {
		d = c.maxBackoff
	}
	// Full jitter: random in [0, d). math/rand/v2 is fine here since
	// the values do not need to be cryptographically secure; only
	// spread retries to avoid thundering herd.
	// #nosec G404 -- non-security backoff jitter, math/rand is intended.
	jitter := time.Duration(rand.Int64N(int64(d) + 1))
	return jitter
}

func shouldRetry(status int) bool {
	if status == http.StatusTooManyRequests {
		return true
	}
	return status >= 500 && status <= 599
}

func parseRetryAfter(h string) time.Duration {
	if h == "" {
		return 0
	}
	if n, err := strconv.Atoi(h); err == nil && n >= 0 {
		return time.Duration(n) * time.Second
	}
	if t, err := http.ParseTime(h); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0
		}
		return d
	}
	return 0
}

func buildBody(f BodyFactory) (io.Reader, string, error) {
	if f == nil {
		return nil, "", nil
	}
	return f()
}

func applyHeaders(req *http.Request, defaults, override http.Header, contentType, ua string) {
	for k, vs := range defaults {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	for k, vs := range override {
		req.Header.Del(k)
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	if contentType != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", contentType)
	}
	if ua != "" && req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", ua)
	}
}

func statusOf(r *http.Response) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}

func isAbsoluteURL(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ':' && i > 0 {
			return true
		}
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return false
}
