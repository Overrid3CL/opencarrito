// Package assistant es el puerto de IA del opencarrito: un asistente LLM con
// drivers intercambiables (anthropic, fake, log) que genera borradores de texto
// a partir de datos que el usuario ya puede ver. Sin ASSISTANT_DRIVER ni
// ASSISTANT_API_KEY el módulo queda apagado. Ver docs/asistente-ia.md.
package assistant

import (
	"database/sql"
	_ "embed"
	"log/slog"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/215_assistant_usages.sql
var migration215 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "215", Name: "assistant_usages", SQL: migration215},
	}
}

// Feature agrupa handler y service para el cableado (cmd/api).
type Feature struct {
	Handler *Handler
	Service *Service
}

// Options son colaboradores opcionales de New.
type Options struct {
	// Caps reemplaza el tope mensual por defecto (ASSISTANT_MONTHLY_CAP, igual
	// para toda organización), p. ej. por un tope por plan.
	Caps CapProvider
}

// newLLM elige el driver según la configuración. nil significa módulo apagado.
func newLLM(cfg config.Config) LLM {
	a := cfg.Assistant
	switch a.Driver {
	case config.AssistantDriverAnthropic:
		if a.APIKey == "" {
			slog.Warn("assistant: ASSISTANT_DRIVER=anthropic pero ASSISTANT_API_KEY está vacío; asistente apagado")
			return nil
		}
		return NewAnthropicLLM(AnthropicConfig{
			APIKey: a.APIKey, Model: a.Model, BaseURL: a.BaseURL, Timeout: a.Timeout,
		})
	case config.AssistantDriverFake:
		return NewFakeLLM()
	case config.AssistantDriverLog:
		return NewLogLLM()
	default:
		return nil
	}
}

func New(db *sql.DB, cfg config.Config, opts Options) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	caps := opts.Caps
	if caps == nil {
		caps = FixedCap(cfg.Assistant.MonthlyCap)
	}
	svc := NewService(NewPostgresRepository(db), ServiceOptions{LLM: newLLM(cfg), Caps: caps})
	return &Feature{Handler: NewHandler(svc), Service: svc}, nil
}
