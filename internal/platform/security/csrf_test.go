package security

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestCSRF_RejectsPOSTWithoutToken(t *testing.T) {
	cfg := config.Config{AppEnv: "development", Session: config.SessionConfig{CSRFSecret: "test-secret"}}
	h := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader("title=x"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status: got %d", rec.Code)
	}
}

func TestCSRF_AllowsPOSTWithValidToken(t *testing.T) {
	cfg := config.Config{AppEnv: "development", Session: config.SessionConfig{CSRFSecret: "test-secret"}}
	var innerCalled bool
	h := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		innerCalled = true
		w.WriteHeader(http.StatusOK)
	}))

	// GET to obtain cookie
	getReq := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	getRec := httptest.NewRecorder()
	h.ServeHTTP(getRec, getReq)
	cookies := getRec.Result().Cookies()
	var token string
	for _, c := range cookies {
		if c.Name == csrfCookieName {
			token = c.Value
		}
	}
	if token == "" {
		t.Fatal("expected csrf cookie from GET")
	}

	postReq := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader("title=x&csrf_token="+token))
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postReq.Header.Set(csrfHeader, token)
	postReq.AddCookie(&http.Cookie{Name: csrfCookieName, Value: token})
	postRec := httptest.NewRecorder()
	h.ServeHTTP(postRec, postReq)

	if postRec.Code != http.StatusOK {
		t.Fatalf("status: got %d body %q", postRec.Code, postRec.Body.String())
	}
	if !innerCalled {
		t.Fatal("handler was not called")
	}
}

func TestCSRF_Exemptions(t *testing.T) {
	cfg := config.Config{AppEnv: "development", Session: config.SessionConfig{CSRFSecret: "test-secret"}}
	h := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	newReq := func(path string, mods func(*http.Request)) *http.Request {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(""))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if mods != nil {
			mods(req)
		}
		return req
	}

	cases := []struct {
		name string
		req  *http.Request
		want int
	}{
		{"webhook is exempt", newReq("/webhooks/provider", nil), http.StatusOK},
		{"api with bearer is exempt", newReq("/api/v1/clients", func(r *http.Request) {
			r.Header.Set("Authorization", "Bearer abc123")
		}), http.StatusOK},
		{"api without cookies is exempt", newReq("/api/v1/clients", nil), http.StatusOK},
		// The API ignores cookies (API-key only), so a browser cookie cannot be
		// abused cross-site and the JSON contract must not get a CSRF text error.
		{"api with session cookie is exempt too", newReq("/api/v1/clients", func(r *http.Request) {
			r.AddCookie(&http.Cookie{Name: "opencarrito_session", Value: "x"})
		}), http.StatusOK},
		{"non-api route with session cookie stays protected", newReq("/clients", func(r *http.Request) {
			r.AddCookie(&http.Cookie{Name: "opencarrito_session", Value: "x"})
		}), http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, tc.req)
			if rec.Code != tc.want {
				t.Fatalf("path %s: got %d want %d", tc.req.URL.Path, rec.Code, tc.want)
			}
		})
	}
}
