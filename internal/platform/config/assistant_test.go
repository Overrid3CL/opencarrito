package config

import (
	"strings"
	"testing"
	"time"
)

func clearAssistantEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"ASSISTANT_DRIVER", "ASSISTANT_API_KEY", "ASSISTANT_MODEL", "ASSISTANT_BASE_URL",
		"ASSISTANT_TIMEOUT", "ASSISTANT_RATE_LIMIT_PER_MIN", "ASSISTANT_MONTHLY_CAP",
	} {
		t.Setenv(k, "")
	}
}

func TestLoadAssistantConfig_Defaults(t *testing.T) {
	clearAssistantEnv(t)
	a := loadAssistantConfig()
	if a.Driver != AssistantDriverOff || a.Enabled() {
		t.Errorf("no env must leave the module off: %+v", a)
	}
	if a.Timeout != 30*time.Second || a.RateLimitPerMin != 20 || a.MonthlyCap != 0 || a.Model != "" {
		t.Errorf("defaults: %+v", a)
	}
}

func TestLoadAssistantConfig_KeyImpliesAnthropicButExplicitDriverWins(t *testing.T) {
	clearAssistantEnv(t)
	t.Setenv("ASSISTANT_API_KEY", " k ")
	if a := loadAssistantConfig(); a.Driver != AssistantDriverAnthropic || a.APIKey != "k" || !a.Enabled() {
		t.Errorf("key only: %+v", a)
	}
	t.Setenv("ASSISTANT_DRIVER", " FAKE ")
	if a := loadAssistantConfig(); a.Driver != AssistantDriverFake {
		t.Errorf("explicit driver: %+v", a)
	}
	t.Setenv("ASSISTANT_DRIVER", "off")
	if a := loadAssistantConfig(); a.Enabled() {
		t.Errorf("explicit off must win over the key: %+v", a)
	}
}

func TestLoadAssistantConfig_Overrides(t *testing.T) {
	clearAssistantEnv(t)
	t.Setenv("ASSISTANT_MODEL", "claude-haiku-5-5")
	t.Setenv("ASSISTANT_TIMEOUT", "5s")
	t.Setenv("ASSISTANT_RATE_LIMIT_PER_MIN", "7")
	t.Setenv("ASSISTANT_MONTHLY_CAP", "250")
	a := loadAssistantConfig()
	if a.Model != "claude-haiku-5-5" || a.Timeout != 5*time.Second || a.RateLimitPerMin != 7 || a.MonthlyCap != 250 {
		t.Errorf("overrides: %+v", a)
	}
}

func TestValidateAssistant(t *testing.T) {
	ok := AssistantConfig{Driver: AssistantDriverAnthropic, APIKey: "k", Timeout: time.Second, RateLimitPerMin: 5}
	cases := []struct {
		name    string
		env     string
		a       AssistantConfig
		wantErr string
	}{
		{"off", "production", AssistantConfig{Driver: AssistantDriverOff}, ""},
		{"zero value", "production", AssistantConfig{}, ""},
		{"anthropic ok in prod", "production", ok, ""},
		{"fake ok in dev", "development", AssistantConfig{Driver: AssistantDriverFake, Timeout: time.Second, RateLimitPerMin: 5}, ""},
		{"unknown driver", "development", AssistantConfig{Driver: "gpt"}, "ASSISTANT_DRIVER must be one of"},
		{"anthropic without key", "development", AssistantConfig{Driver: AssistantDriverAnthropic, Timeout: time.Second, RateLimitPerMin: 5}, "ASSISTANT_API_KEY is required"},
		{"fake in prod", "production", AssistantConfig{Driver: AssistantDriverFake, Timeout: time.Second, RateLimitPerMin: 5}, "not allowed when APP_ENV=production"},
		{"log in prod", "production", AssistantConfig{Driver: AssistantDriverLog, Timeout: time.Second, RateLimitPerMin: 5}, "not allowed when APP_ENV=production"},
		{"bad timeout", "development", AssistantConfig{Driver: AssistantDriverLog, RateLimitPerMin: 5}, "ASSISTANT_TIMEOUT"},
		{"bad rate limit", "development", AssistantConfig{Driver: AssistantDriverLog, Timeout: time.Second}, "ASSISTANT_RATE_LIMIT_PER_MIN"},
		{"negative cap", "development", AssistantConfig{Driver: AssistantDriverOff, MonthlyCap: -1}, "ASSISTANT_MONTHLY_CAP"},
	}
	for _, c := range cases {
		err := Config{AppEnv: c.env, Assistant: c.a}.validateAssistant()
		switch {
		case c.wantErr == "" && err != nil:
			t.Errorf("%s: unexpected error %v", c.name, err)
		case c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)):
			t.Errorf("%s: err=%v, want %q", c.name, err, c.wantErr)
		}
	}
}
