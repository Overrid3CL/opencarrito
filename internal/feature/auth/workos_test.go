package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/workos/workos-go/v10"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestWorkOSAuthKitFlow(t *testing.T) {
	var gotVerifier string
	var revoked string
	access := jwtWithSID("session_abc")
	const refresh = "refresh_secret_value"

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/user_management/authenticate":
			var req struct {
				GrantType    string `json:"grant_type"`
				Code         string `json:"code"`
				CodeVerifier string `json:"code_verifier"`
			}
			if err := json.Unmarshal(body, &req); err != nil {
				t.Errorf("decode authenticate: %v", err)
			}
			if req.GrantType != "authorization_code" || req.Code == "" || req.CodeVerifier == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			gotVerifier = req.CodeVerifier
			if r.URL.Query().Get("fail") == "1" || strings.Contains(string(body), `"code":"bad"`) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"message":"invalid_grant"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  access,
				"refresh_token": refresh,
				"user": map[string]any{
					"id":             "user_1",
					"email":          "ada@example.com",
					"first_name":     "Ada",
					"last_name":      "Lovelace",
					"email_verified": true,
					"created_at":     "2026-01-01T00:00:00.000Z",
					"updated_at":     "2026-01-01T00:00:00.000Z",
				},
			})
		case "/user_management/sessions/revoke":
			var req struct {
				SessionID string `json:"session_id"`
			}
			_ = json.Unmarshal(body, &req)
			revoked = req.SessionID
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	authn := newWorkOSAuthenticator(config.WorkOSConfig{
		APIKey:         "sk_test",
		ClientID:       "client_test",
		RedirectURI:    "http://localhost:8080/auth/callback",
		CookiePassword: "0123456789abcdef0123456789abcdef",
	}, newMockRepo(), false, api.URL)

	var loggedIn string
	authn.SetSessionHooks(func(_ http.ResponseWriter, _ *http.Request, userID string) {
		loggedIn = userID
	}, func(http.ResponseWriter, *http.Request) {})

	t.Run("login uses s256 pkce", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/login?next=/clients", nil)
		authn.HandleLogin(rec, req)
		if rec.Code != http.StatusFound {
			t.Fatalf("status %d", rec.Code)
		}
		loc, err := url.Parse(rec.Header().Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		q := loc.Query()
		if !strings.HasSuffix(loc.Path, "/user_management/authorize") {
			t.Fatalf("path %s", loc.Path)
		}
		if q.Get("provider") != "authkit" || q.Get("screen_hint") != "sign-in" || q.Get("code_challenge_method") != "S256" {
			t.Fatalf("query %s", loc.RawQuery)
		}
		verifier := cookieValue(rec, workosVerifierCookie)
		if verifier == "" || verifier == q.Get("code_challenge") {
			t.Fatal("expected a verifier distinct from the challenge")
		}
		sum := sha256.Sum256([]byte(verifier))
		want := base64.RawURLEncoding.EncodeToString(sum[:])
		if q.Get("code_challenge") != want {
			t.Fatalf("challenge %q want %q", q.Get("code_challenge"), want)
		}
		if cookieValue(rec, workosStateCookie) != q.Get("state") {
			t.Fatal("state cookie does not match the authorization URL")
		}
	})

	t.Run("callback seals session", func(t *testing.T) {
		login := httptest.NewRecorder()
		authn.HandleLogin(login, httptest.NewRequest(http.MethodGet, "/login?next=/clients", nil))
		state := cookieValue(login, workosStateCookie)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=ok&state="+url.QueryEscape(state), nil)
		copyCookies(req, login)
		authn.HandleCallback(rec, req)
		if rec.Code != http.StatusFound {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Location") != "/clients" {
			t.Fatalf("next %q", rec.Header().Get("Location"))
		}
		if gotVerifier != cookieValue(login, workosVerifierCookie) {
			t.Fatalf("verifier sent %q", gotVerifier)
		}
		if loggedIn != "id-ada@example.com" {
			t.Fatalf("local user %q", loggedIn)
		}
		sealed := cookieValue(rec, workosSessionCookie)
		if sealed == "" || strings.Contains(sealed, refresh) {
			t.Fatal("session cookie must be sealed and must not carry the refresh token in clear")
		}
		data, err := workos.Unseal[workos.SessionData](sealed, authn.cfg.CookiePassword)
		if err != nil {
			t.Fatal(err)
		}
		if data.RefreshToken != refresh || data.AccessToken != access {
			t.Fatalf("unsealed %+v", data)
		}
	})

	t.Run("callback rejects a mismatched state", func(t *testing.T) {
		login := httptest.NewRecorder()
		authn.HandleLogin(login, httptest.NewRequest(http.MethodGet, "/login", nil))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=ok&state=nope", nil)
		copyCookies(req, login)
		authn.HandleCallback(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d", rec.Code)
		}
	})

	t.Run("callback maps an auth error to 401", func(t *testing.T) {
		login := httptest.NewRecorder()
		authn.HandleLogin(login, httptest.NewRequest(http.MethodGet, "/login", nil))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=bad&state="+url.QueryEscape(cookieValue(login, workosStateCookie)), nil)
		copyCookies(req, login)
		authn.HandleCallback(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("logout revokes and redirects to workos", func(t *testing.T) {
		login := httptest.NewRecorder()
		authn.HandleLogin(login, httptest.NewRequest(http.MethodGet, "/login", nil))
		cb := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=ok&state="+url.QueryEscape(cookieValue(login, workosStateCookie)), nil)
		copyCookies(req, login)
		authn.HandleCallback(cb, req)

		rec := httptest.NewRecorder()
		out := httptest.NewRequest(http.MethodPost, "http://app.example/logout", nil)
		out.AddCookie(&http.Cookie{Name: workosSessionCookie, Value: cookieValue(cb, workosSessionCookie)})
		authn.HandleLogout(rec, out)
		if rec.Code != http.StatusFound {
			t.Fatalf("status %d", rec.Code)
		}
		if revoked != "session_abc" {
			t.Fatalf("revoked %q", revoked)
		}
		loc := rec.Header().Get("Location")
		if !strings.Contains(loc, "/user_management/sessions/logout") || !strings.Contains(loc, "session_id=session_abc") {
			t.Fatalf("logout url %s", loc)
		}
		if !strings.Contains(loc, "return_to=") {
			t.Fatalf("logout url missing return_to: %s", loc)
		}
	})
}

func jwtWithSID(sid string) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"none"}`)) + "." + enc([]byte(`{"sid":"`+sid+`"}`)) + ".sig"
}

func cookieValue(rec *httptest.ResponseRecorder, name string) string {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

func copyCookies(dst *http.Request, src *httptest.ResponseRecorder) {
	for _, c := range src.Result().Cookies() {
		dst.AddCookie(c)
	}
}
