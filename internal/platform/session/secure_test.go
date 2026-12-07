package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

// El flag Secure de la cookie de sesión sigue al esquema real (CookiesSecure),
// no solo a APP_ENV.
func TestStore_CookieSecureFollowsScheme(t *testing.T) {
	cases := []struct {
		name    string
		appEnv  string
		baseURL string
		want    bool
	}{
		{"produccion", "production", "http://localhost", true},
		{"desarrollo http", "development", "http://localhost:8080", false},
		{"staging https", "staging", "https://staging.example.com", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore(config.Config{
				AppEnv: tc.appEnv,
				Auth:   config.AuthConfig{AppBaseURL: tc.baseURL},
				Session: config.SessionConfig{
					Secret: "test-session-secret-key-32bytes!",
					TTL:    time.Hour,
				},
			}, NewMemoryBackend())
			rec := httptest.NewRecorder()
			store.Set(rec, httptest.NewRequest(http.MethodGet, "/", nil), "user-1")
			cookies := rec.Result().Cookies()
			if len(cookies) == 0 {
				t.Fatal("expected session cookie")
			}
			for _, c := range cookies {
				if c.Secure != tc.want {
					t.Fatalf("cookie %q Secure = %v, want %v", c.Name, c.Secure, tc.want)
				}
			}
		})
	}
}
