package assistant

import (
	"context"
	"errors"
)

// UseCase identifica qué prompt versionado produjo una Request, para que los
// drivers, los logs y los tests puedan atribuir el coste por caso de uso sin
// parsear el texto del prompt.
type UseCase string

// UseCaseClientSummary es el caso de uso de ejemplo: resumen de la ficha de un
// cliente. Un caso nuevo suma una constante aquí, una entrada en prompts.go y
// una ContextSource (ver docs/asistente-ia.md).
const UseCaseClientSummary UseCase = "client_summary"

// Request es una petición de un solo turno: todo caso de uso es un system
// prompt más un prompt de usuario ya renderizado, nunca un chat.
type Request struct {
	UseCase   UseCase
	System    string
	Prompt    string
	MaxTokens int
}

// Response es lo que produjo el LLM más el uso de tokens que reportó el
// proveedor, que alimenta assistant_usages.
type Response struct {
	Text         string
	InputTokens  int
	OutputTokens int
}

// LLM es el puerto al que se adapta cada proveedor.
type LLM interface {
	Complete(ctx context.Context, req Request) (Response, error)
}

// LLMError distingue los fallos reintentables (429/5xx/red) de los permanentes
// (4xx: petición inválida, autenticación, rechazo del modelo).
type LLMError struct {
	Err       error
	Retryable bool
}

func (e *LLMError) Error() string { return e.Err.Error() }
func (e *LLMError) Unwrap() error { return e.Err }

func NewRetryableError(err error) error { return &LLMError{Err: err, Retryable: true} }
func NewPermanentError(err error) error { return &LLMError{Err: err, Retryable: false} }

// IsRetryable indica si vale la pena reintentar. Un error no reconocido se
// considera reintentable: un bug del driver no debe tragarse una petición que
// podría funcionar en el siguiente intento.
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	var le *LLMError
	if errors.As(err, &le) {
		return le.Retryable
	}
	return true
}
