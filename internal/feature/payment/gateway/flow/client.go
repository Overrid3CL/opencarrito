package flow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const bodyLimit = 1 << 20

func (g *Gateway) Create(ctx context.Context, cfg payment.GatewayConfig, in payment.CreateInput) (payment.CreateResult, error) {
	apiKey, secret, err := credentials(cfg)
	if err != nil {
		return payment.CreateResult{}, err
	}
	params := map[string]string{
		"apiKey":          apiKey,
		"commerceOrder":   in.PaymentID,
		"subject":         in.Subject,
		"amount":          strconv.FormatInt(int64(in.Amount), 10),
		"email":           in.CustomerEmail,
		"urlConfirmation": in.NotifyURL,
		"urlReturn":       in.ReturnURL,
	}
	if in.Currency != "" {
		params["currency"] = in.Currency
	}
	if secs := timeoutSeconds(in.ExpiresAt); secs >= 1 {
		params["timeout"] = strconv.Itoa(secs)
	}
	params["s"] = sign(params, secret)
	raw, err := g.call(ctx, http.MethodPost, g.base(cfg.Livemode)+pathCreate, params, nil)
	if err != nil {
		return payment.CreateResult{}, opError("create", err)
	}
	var body struct {
		URL   string `json:"url"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.URL == "" || body.Token == "" {
		return payment.CreateResult{}, errors.New("flow: create: invalid response")
	}
	return payment.CreateResult{
		ProviderRef: body.Token,
		RedirectURL: body.URL + "?token=" + url.QueryEscape(body.Token),
	}, nil
}

func (g *Gateway) Fetch(ctx context.Context, cfg payment.GatewayConfig, ref string) (payment.ProviderState, error) {
	apiKey, secret, err := credentials(cfg)
	if err != nil {
		return payment.ProviderState{}, err
	}
	params := map[string]string{
		"apiKey": apiKey,
		"token":  ref,
	}
	params["s"] = sign(params, secret)
	raw, err := g.call(ctx, http.MethodGet, g.base(cfg.Livemode)+pathStatus, nil, params)
	if err != nil {
		return payment.ProviderState{}, opError("fetch", err)
	}
	return parseStatus(raw)
}

func credentials(cfg payment.GatewayConfig) (apiKey, secret string, err error) {
	if cfg.Credentials != nil {
		apiKey = cfg.Credentials["api_key"]
		secret = cfg.Credentials["secret_key"]
	}
	if strings.TrimSpace(apiKey) == "" || strings.TrimSpace(secret) == "" {
		return "", "", errors.New("flow: missing credentials")
	}
	return apiKey, secret, nil
}

func timeoutSeconds(expires time.Time) int {
	if expires.IsZero() {
		return 0
	}
	return int(time.Until(expires).Seconds())
}

type callError struct {
	op     string
	status int
	code   string
	kind   string
}

func (e *callError) Error() string {
	switch e.kind {
	case "timeout":
		return "flow: " + e.op + ": timeout"
	case "request":
		return "flow: " + e.op + ": request failed"
	case "invalid":
		return "flow: " + e.op + ": invalid response"
	default:
		if e.code != "" {
			return fmt.Sprintf("flow: %s: http %d: code=%s", e.op, e.status, e.code)
		}
		return fmt.Sprintf("flow: %s: http %d", e.op, e.status)
	}
}

func opError(op string, err error) error {
	var ce *callError
	if errors.As(err, &ce) {
		ce.op = op
		return ce
	}
	if isTimeout(err) {
		return &callError{op: op, kind: "timeout"}
	}
	return &callError{op: op, kind: "request"}
}

func isTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	var ue *url.Error
	return errors.As(err, &ue) && ue.Timeout()
}

func (g *Gateway) call(ctx context.Context, method, endpoint string, form, query map[string]string) ([]byte, error) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(url.Values(formValues(form)).Encode())
	}
	if query != nil {
		endpoint += "?" + url.Values(formValues(query)).Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, &callError{kind: "request"}
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := g.http.Do(req)
	if err != nil {
		if isTimeout(err) {
			return nil, &callError{kind: "timeout"}
		}
		return nil, &callError{kind: "request"}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, bodyLimit))
	if err != nil {
		return nil, &callError{kind: "invalid"}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &callError{status: resp.StatusCode, code: errorCode(raw)}
	}
	return raw, nil
}

func formValues(params map[string]string) url.Values {
	v := make(url.Values, len(params))
	for k, val := range params {
		v.Set(k, val)
	}
	return v
}

func errorCode(raw []byte) string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var body struct {
		Code json.Number `json:"code"`
	}
	if err := dec.Decode(&body); err != nil || body.Code == "" {
		return ""
	}
	s := body.Code.String()
	if i := strings.IndexByte(s, '.'); i >= 0 {
		frac := strings.TrimRight(s[i+1:], "0")
		if frac != "" {
			return ""
		}
		s = s[:i]
	}
	if _, err := strconv.Atoi(s); err != nil {
		return ""
	}
	return s
}

func parseStatus(raw []byte) (payment.ProviderState, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var body struct {
		FlowOrder   json.Number `json:"flowOrder"`
		Status      json.Number `json:"status"`
		Amount      json.Number `json:"amount"`
		Currency    string      `json:"currency"`
		PaymentData struct {
			Media string `json:"media"`
		} `json:"paymentData"`
	}
	if err := dec.Decode(&body); err != nil {
		return payment.ProviderState{}, errors.New("flow: fetch: invalid response")
	}
	statusN, err := wholeNumber(body.Status)
	if err != nil {
		return payment.ProviderState{}, errors.New("flow: fetch: invalid response")
	}
	st, err := mapStatus(int(statusN))
	if err != nil {
		return payment.ProviderState{}, err
	}
	amt, err := wholeNumber(body.Amount)
	if err != nil {
		return payment.ProviderState{}, errors.New("flow: fetch: invalid amount")
	}
	currency := strings.TrimSpace(body.Currency)
	if currency == "" {
		return payment.ProviderState{}, errors.New("flow: fetch: missing currency")
	}
	flowOrder, err := wholeNumber(body.FlowOrder)
	if err != nil {
		return payment.ProviderState{}, errors.New("flow: fetch: invalid response")
	}
	detail := map[string]any{
		"status":     int(statusN),
		"flow_order": flowOrder,
		"amount":     amt,
		"currency":   currency,
	}
	if media := strings.TrimSpace(body.PaymentData.Media); media != "" {
		detail["media"] = media
	}
	return payment.ProviderState{
		Status:   st,
		Amount:   amount.Minor(amt),
		Currency: currency,
		Detail:   detail,
	}, nil
}

func wholeNumber(n json.Number) (int64, error) {
	s := strings.TrimSpace(n.String())
	if s == "" {
		return 0, errors.New("empty")
	}
	if i := strings.IndexByte(s, '.'); i >= 0 {
		frac := strings.TrimRight(s[i+1:], "0")
		if frac != "" {
			return 0, errors.New("fraction")
		}
		s = s[:i]
	}
	return strconv.ParseInt(s, 10, 64)
}
