package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Drivers del asistente de IA (ASSISTANT_DRIVER).
const (
	AssistantDriverOff       = "off"
	AssistantDriverAnthropic = "anthropic"
	AssistantDriverFake      = "fake"
	AssistantDriverLog       = "log"
)

// AssistantConfig agrupa los ajustes del módulo `assistant` (puerto de IA con
// drivers intercambiables). Ver docs/asistente-ia.md.
//
// Driver "anthropic" habla con la Messages API de Claude por HTTP directo (sin
// SDK); "fake" es el driver determinista de tests/E2E; "log" es el stub de
// desarrollo sin credenciales; "off" apaga el módulo (rutas sin registrar y la
// UI no muestra los botones).
type AssistantConfig struct {
	Driver  string // anthropic | fake | log | off
	APIKey  string
	Model   string // vacío = modelo por defecto del driver
	BaseURL string // vacío = https://api.anthropic.com
	Timeout time.Duration
	// RateLimitPerMin acota POST /assistant/generate por usuario autenticado.
	RateLimitPerMin int
	// MonthlyCap es el tope de usos por mes y organización (0 = sin tope).
	// Es lo que lee el CapProvider por defecto; se puede reemplazar por un tope
	// por plan sin tocar el resto del módulo.
	MonthlyCap int
}

// Enabled indica si hay un driver activo.
func (a AssistantConfig) Enabled() bool {
	return a.Driver != "" && a.Driver != AssistantDriverOff
}

// loadAssistantConfig resuelve ASSISTANT_DRIVER: un valor explícito siempre
// gana (tests/dev pueden forzar fake/log/off); sin valor, el módulo queda
// apagado salvo que haya ASSISTANT_API_KEY, en cuyo caso usa anthropic.
func loadAssistantConfig() AssistantConfig {
	apiKey := strings.TrimSpace(os.Getenv("ASSISTANT_API_KEY"))
	driver := strings.ToLower(strings.TrimSpace(os.Getenv("ASSISTANT_DRIVER")))
	if driver == "" {
		if apiKey != "" {
			driver = AssistantDriverAnthropic
		} else {
			driver = AssistantDriverOff
		}
	}
	return AssistantConfig{
		Driver:          driver,
		APIKey:          apiKey,
		Model:           strings.TrimSpace(os.Getenv("ASSISTANT_MODEL")),
		BaseURL:         strings.TrimSpace(os.Getenv("ASSISTANT_BASE_URL")),
		Timeout:         durationEnv("ASSISTANT_TIMEOUT", 30*time.Second),
		RateLimitPerMin: intEnv("ASSISTANT_RATE_LIMIT_PER_MIN", 20),
		MonthlyCap:      intEnv("ASSISTANT_MONTHLY_CAP", 0),
	}
}

// validateAssistant rechaza configuraciones incoherentes. En producción los
// drivers fake y log están prohibidos: devolverían texto de relleno a usuarios
// reales sin ningún error visible.
func (c Config) validateAssistant() error {
	a := c.Assistant
	switch a.Driver {
	case "", AssistantDriverOff, AssistantDriverFake, AssistantDriverLog, AssistantDriverAnthropic:
	default:
		return fmt.Errorf("ASSISTANT_DRIVER must be one of anthropic, fake, log, off (got %q)", a.Driver)
	}
	if a.Driver == AssistantDriverAnthropic && a.APIKey == "" {
		return fmt.Errorf("ASSISTANT_API_KEY is required when ASSISTANT_DRIVER=anthropic")
	}
	if c.IsProduction() && (a.Driver == AssistantDriverFake || a.Driver == AssistantDriverLog) {
		return fmt.Errorf("ASSISTANT_DRIVER=%s is not allowed when APP_ENV=production", a.Driver)
	}
	if a.Enabled() {
		if a.Timeout <= 0 {
			return fmt.Errorf("ASSISTANT_TIMEOUT must be greater than zero")
		}
		if a.RateLimitPerMin <= 0 {
			return fmt.Errorf("ASSISTANT_RATE_LIMIT_PER_MIN must be greater than zero")
		}
	}
	if a.MonthlyCap < 0 {
		return fmt.Errorf("ASSISTANT_MONTHLY_CAP must not be negative (0 = no cap)")
	}
	return nil
}
