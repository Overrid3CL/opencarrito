package flash

import (
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestSetCookie_SecureFollowsScheme(t *testing.T) {
	cases := []struct {
		name    string
		appEnv  string
		baseURL string
		want    bool
	}{
		{"produccion", "production", "", true},
		{"desarrollo http", "development", "http://localhost:8080", false},
		{"staging https", "staging", "https://staging.example.com", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.Config{AppEnv: tc.appEnv, Auth: config.AuthConfig{AppBaseURL: tc.baseURL}}
			rec := httptest.NewRecorder()
			SetCookie(rec, cfg, Success, "ok")
			cookies := rec.Result().Cookies()
			if len(cookies) == 0 {
				t.Fatal("expected flash cookie")
			}
			if cookies[0].Secure != tc.want {
				t.Fatalf("Secure = %v, want %v", cookies[0].Secure, tc.want)
			}

			rec = httptest.NewRecorder()
			clearCookie(rec, cfg)
			if got := rec.Result().Cookies()[0].Secure; got != tc.want {
				t.Fatalf("clear Secure = %v, want %v", got, tc.want)
			}
		})
	}
}
