package assistant

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

const defaultServiceMaxTokens = 4096

type Service struct {
	repo      Repository
	llm       LLM
	caps      CapProvider
	clock     func() time.Time
	maxTokens int

	mu      sync.RWMutex
	sources map[UseCase]ContextSource
}

type ServiceOptions struct {
	// LLM es el driver; nil deja el módulo apagado.
	LLM LLM
	// Caps resuelve el tope mensual; nil equivale a sin tope.
	Caps  CapProvider
	Clock func() time.Time
	// MaxTokens acota cada completion (son borradores cortos). Por defecto 4096:
	// con pensamiento adaptativo el límite incluye los tokens de razonamiento.
	MaxTokens int
}

func NewService(repo Repository, opts ServiceOptions) *Service {
	if opts.Clock == nil {
		opts.Clock = func() time.Time { return time.Now().UTC() }
	}
	if opts.MaxTokens <= 0 {
		opts.MaxTokens = defaultServiceMaxTokens
	}
	if opts.Caps == nil {
		opts.Caps = FixedCap(0)
	}
	return &Service{
		repo: repo, llm: opts.LLM, caps: opts.Caps, clock: opts.Clock,
		maxTokens: opts.MaxTokens, sources: map[UseCase]ContextSource{},
	}
}

// RegisterSource registra la fuente de contexto de un caso de uso. Se llama al
// arrancar (cmd/api), después de construir la feature dueña del recurso.
func (s *Service) RegisterSource(src ContextSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sources[src.UseCase()] = src
}

func (s *Service) source(uc UseCase) (ContextSource, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	src, ok := s.sources[uc]
	return src, ok
}

// Enabled indica si hay un driver configurado: la puerta global de la feature.
// Los drivers fake y log cuentan como configurados a propósito: así dev y tests
// encienden el módulo sin API key.
func (s *Service) Enabled() bool { return s != nil && s.llm != nil }

func requireScope(ctx context.Context) (scope.Scope, error) {
	sc, err := scope.RequireOrg(ctx)
	switch {
	case err == nil:
		return sc, nil
	case errors.Is(err, scope.ErrNoActiveOrg):
		return scope.Scope{}, ErrOrgRequired
	default:
		return scope.Scope{}, ErrUnauthorized
	}
}

func periodBounds(t time.Time) (start, end time.Time) {
	t = t.UTC()
	start = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	return start, start.AddDate(0, 1, 0)
}

// Status devuelve el estado del asistente para la organización activa: si está
// habilitado, su tope mensual y los usos del mes en curso (UTC).
func (s *Service) Status(ctx context.Context) (Status, error) {
	if !s.Enabled() {
		return Status{}, nil
	}
	sc, err := requireScope(ctx)
	if err != nil {
		return Status{}, err
	}
	limit, err := s.caps.MonthlyCap(ctx, sc.OrgID)
	if err != nil {
		return Status{}, err
	}
	start, end := periodBounds(s.clock())
	used, err := s.repo.CountUsage(ctx, start, end)
	if err != nil {
		return Status{}, err
	}
	return Status{Enabled: true, Limit: limit, Used: used}, nil
}

// checkCap verifica el tope justo antes de llamar al proveedor (la UI ya puede
// haberlo mostrado, pero una pestaña vieja no debe saltarse el tope). La
// comprobación no es atómica con el registro: dos peticiones simultáneas pueden
// pasar el tope por una unidad, un exceso acotado que se acepta a cambio de no
// bloquear la fila de la organización durante la llamada al proveedor.
func (s *Service) checkCap(ctx context.Context, orgID string) error {
	limit, err := s.caps.MonthlyCap(ctx, orgID)
	if err != nil {
		return err
	}
	if limit <= 0 {
		return nil
	}
	start, end := periodBounds(s.clock())
	used, err := s.repo.CountUsage(ctx, start, end)
	if err != nil {
		return err
	}
	if used >= limit {
		return ErrCapReached
	}
	return nil
}

// Generate produce un borrador para un caso de uso sobre el recurso referenceID.
// Nunca persiste ni aplica nada: el resultado es texto para que la persona lo
// revise.
func (s *Service) Generate(ctx context.Context, uc UseCase, referenceID string) (Draft, error) {
	sc, err := requireScope(ctx)
	if err != nil {
		return Draft{}, err
	}
	if !s.Enabled() {
		return Draft{}, ErrDisabled
	}
	spec, ok := specFor(uc)
	src, hasSource := s.source(uc)
	if !ok || !hasSource {
		return Draft{}, ErrInvalidUseCase
	}
	referenceID = strings.TrimSpace(referenceID)
	if referenceID == "" {
		return Draft{}, ErrReferenceRequired
	}
	if err := s.checkCap(ctx, sc.OrgID); err != nil {
		return Draft{}, err
	}
	c, err := src.Context(ctx, referenceID)
	if err != nil {
		return Draft{}, err
	}
	resp, err := s.llm.Complete(ctx, Request{
		UseCase: uc, System: spec.System,
		Prompt: renderPrompt(spec, c), MaxTokens: s.maxTokens,
	})
	if err != nil {
		slog.WarnContext(ctx, "assistant: llm call failed",
			"use_case", uc, "org_id", sc.OrgID, "retryable", IsRetryable(err), "err", err)
		return Draft{}, mapLLMError(err)
	}
	// Si el registro falla, el proveedor ya cobró: se entrega el borrador y se
	// deja constancia en el log en vez de perder el trabajo.
	if err := s.repo.InsertUsage(ctx, UsageRecord{
		ID: uuid.NewString(), UseCase: string(uc),
		InputTokens: resp.InputTokens, OutputTokens: resp.OutputTokens, CreatedAt: s.clock(),
	}); err != nil {
		slog.ErrorContext(ctx, "assistant: record usage failed",
			"use_case", uc, "org_id", sc.OrgID, "err", err)
	}
	return Draft{Text: strings.TrimSpace(resp.Text), Disclaimer: spec.Disclaimer}, nil
}
