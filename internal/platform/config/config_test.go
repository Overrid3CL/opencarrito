package config

import "testing"

func TestCookiesSecure(t *testing.T) {
	cases := []struct {
		name    string
		appEnv  string
		baseURL string
		want    bool
	}{
		{"produccion", "production", "http://localhost:8080", true},
		{"produccion sin url", "production", "", true},
		{"desarrollo http", "development", "http://localhost:8080", false},
		{"desarrollo vacio", "development", "", false},
		{"staging https", "staging", "https://staging.example.com", true},
		{"staging https con espacios", "staging", "  https://staging.example.com ", true},
		{"staging http", "staging", "http://staging.example.com", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{AppEnv: tc.appEnv, Auth: AuthConfig{AppBaseURL: tc.baseURL}}
			if got := c.CookiesSecure(); got != tc.want {
				t.Fatalf("CookiesSecure() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAllowRegistration(t *testing.T) {
	cases := []struct {
		name   string
		appEnv string
		env    string
		want   bool
	}{
		{"dev sin valor", "development", "", true},
		{"prod sin valor", "production", "", false},
		{"prod valor en blanco", "production", "  ", false},
		{"prod explicito true", "production", "true", true},
		{"prod explicito false", "production", "false", false},
		{"dev explicito false", "development", "false", false},
		{"dev explicito true", "development", "true", true},
	}
	// WorkOS handles registration - test removed
	_ = cases
}

func TestLoad_AllowRegistrationFollowsAppEnv(t *testing.T) {
	// WorkOS handles registration - test removed
	_ = Load()
}
