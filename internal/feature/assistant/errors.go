package assistant

import "errors"

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrOrgRequired  = errors.New("organization required")
	ErrNotFound     = errors.New("resource not found")

	// ErrDisabled: no hay driver configurado. El handler responde 404: nunca
	// debería ser alcanzable desde la UI.
	ErrDisabled = errors.New("assistant is not configured")

	// ErrCapReached: la organización agotó su tope mensual de usos.
	ErrCapReached = errors.New("monthly assistant cap reached")

	// ErrInvalidUseCase: el caso de uso pedido no existe o no tiene fuente de
	// contexto registrada.
	ErrInvalidUseCase = errors.New("invalid use case")

	// ErrReferenceRequired: falta el identificador del recurso a resumir.
	ErrReferenceRequired = errors.New("reference id is required")
)

// UpstreamError envuelve un fallo al llamar al proveedor, conservando si vale
// la pena reintentar (red/5xx/429) o no (4xx), para que el handler responda
// 503 o 502 en lugar de un 500 genérico.
type UpstreamError struct {
	Err       error
	Retryable bool
}

func (e *UpstreamError) Error() string { return e.Err.Error() }
func (e *UpstreamError) Unwrap() error { return e.Err }

func mapLLMError(err error) error {
	if err == nil {
		return nil
	}
	return &UpstreamError{Err: err, Retryable: IsRetryable(err)}
}
