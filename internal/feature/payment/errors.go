package payment

import "errors"

var (
	ErrNotFound            = errors.New("payment: not found")
	ErrGatewayUnavailable  = errors.New("payment: gateway unavailable")
	ErrReturnURLNotAllowed = errors.New("payment: return url not allowed")
	ErrOrderNotPayable     = errors.New("payment: order not payable")
	ErrPaymentInProgress   = errors.New("payment: in progress")
	ErrGatewayError        = errors.New("payment: gateway error")
)

// ValidationError es un cuerpo con campos inválidos.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "payment: validation" }

// bodyError es un cuerpo que no se puede leer como pago.
type bodyError struct{}

func (e *bodyError) Error() string { return "payment: invalid body" }
