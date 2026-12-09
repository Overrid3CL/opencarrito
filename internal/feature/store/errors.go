package store

import "errors"

var (
	ErrNotFound       = errors.New("store: not found")
	ErrInvalidKey     = errors.New("store: invalid publishable key")
	ErrDomainExists   = errors.New("store: domain already exists")
	ErrTooManyDomains = errors.New("store: too many domains")
	ErrInvalidHost    = errors.New("store: invalid host")
	ErrForbidden      = errors.New("store: forbidden")
)

// InputError agrupa los campos de un formulario que no se pueden guardar.
type InputError struct {
	Fields map[string]string
}

func (e *InputError) Error() string { return "store: invalid input" }

// FieldErrors devuelve los campos inválidos cuando err es un InputError.
func FieldErrors(err error) map[string]string {
	var ie *InputError
	if errors.As(err, &ie) && len(ie.Fields) > 0 {
		return ie.Fields
	}
	return nil
}
