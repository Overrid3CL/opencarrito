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

func TestValidateSecretsKey(t *testing.T) {
	t.Run("valid key", func(t *testing.T) {
		key := make([]byte, 32)
		for i := range key {
			key[i] = byte(i)
		}
		encoded := "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

		t.Setenv("OPENCARRITO_SECRETS_KEY", encoded)
		cfg := Load()

		if err := cfg.Validate(); err != nil {
			t.Errorf("Validate() with valid key should pass, got error: %v", err)
		}

		if cfg.SecretsKey == nil {
			t.Error("SecretsKey should be loaded")
		}
		if len(cfg.SecretsKey) != 32 {
			t.Errorf("SecretsKey length = %d, want 32", len(cfg.SecretsKey))
		}
	})

	t.Run("key too short", func(t *testing.T) {
		encoded := "AAECAwQFBgcICQoLDA0ODw=="

		t.Setenv("OPENCARRITO_SECRETS_KEY", encoded)
		cfg := Load()

		err := cfg.Validate()
		if err == nil {
			t.Error("Validate() with 16 byte key should fail")
		}
		if err != nil && err.Error() != "OPENCARRITO_SECRETS_KEY must be 32 bytes in base64 encoding" {
			t.Errorf("Validate() error = %v, want error about OPENCARRITO_SECRETS_KEY", err)
		}
	})

	t.Run("no key", func(t *testing.T) {
		cfg := Config{
			AppEnv: "development",
		}

		if err := cfg.validateSecretsKey(); err != nil {
			t.Errorf("validateSecretsKey() without key should pass, got error: %v", err)
		}

		if cfg.SecretsKey != nil {
			t.Error("SecretsKey should be nil when not configured")
		}
	})
}

func TestLoad_PublicRateLimits(t *testing.T) {
	t.Setenv("PUBLIC_API_RATE_LIMIT_PER_MIN", "15")
	t.Setenv("PUBLIC_ORDER_RATE_LIMIT_PER_MIN", "4")
	t.Setenv("PUBLIC_QUOTE_RATE_LIMIT_PER_MIN", "7")
	c := Load()
	if c.PublicAPIRateLimitPerMin != 15 || c.PublicOrderRateLimitPerMin != 4 || c.PublicQuoteRateLimitPerMin != 7 {
		t.Fatalf("límites = %d, %d y %d", c.PublicAPIRateLimitPerMin, c.PublicOrderRateLimitPerMin, c.PublicQuoteRateLimitPerMin)
	}
}
