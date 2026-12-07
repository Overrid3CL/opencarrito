package flash

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

type Kind string

const (
	Success Kind = "success"
	Danger  Kind = "danger"
	Warning Kind = "warning"
	Info    Kind = "info"

	cookieName = "opencarrito_flash"
)

type Message struct {
	Message     string
	Description string
	Kind        Kind
}

type ctxKey int

const flashCtxKey ctxKey = iota

type cookiePayload struct {
	Kind        Kind   `json:"kind"`
	Message     string `json:"message"`
	Description string `json:"description,omitempty"`
}

func WithFlash(ctx context.Context, msg Message) context.Context {
	return context.WithValue(ctx, flashCtxKey, msg)
}

func FromContext(ctx context.Context) (Message, bool) {
	v, ok := ctx.Value(flashCtxKey).(Message)
	return v, ok
}

func Trigger(w http.ResponseWriter, kind Kind, message string) {
	payload := map[string]any{
		"showFlash": map[string]string{
			"message": message,
			"kind":    string(kind),
		},
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	w.Header().Set("HX-Trigger", string(b))
}

func SetCookie(w http.ResponseWriter, cfg config.Config, kind Kind, message string, description ...string) {
	p := cookiePayload{Kind: kind, Message: message}
	if len(description) > 0 {
		p.Description = description[0]
	}
	payload, err := json.Marshal(p)
	if err != nil {
		return
	}
	value := base64.RawURLEncoding.EncodeToString(payload)
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   cfg.CookiesSecure(),
		MaxAge:   60,
	})
}

func Middleware(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if msg, ok := consumeCookie(r, w, cfg); ok {
				r = r.WithContext(WithFlash(r.Context(), msg))
			}
			next.ServeHTTP(w, r)
		})
	}
}

func consumeCookie(r *http.Request, w http.ResponseWriter, cfg config.Config) (Message, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return Message{}, false
	}
	clearCookie(w, cfg)

	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return Message{}, false
	}
	var payload cookiePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return Message{}, false
	}
	if payload.Message == "" || payload.Kind == "" {
		return Message{}, false
	}
	return Message{Message: payload.Message, Description: payload.Description, Kind: payload.Kind}, true
}

func clearCookie(w http.ResponseWriter, cfg config.Config) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   cfg.CookiesSecure(),
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}
