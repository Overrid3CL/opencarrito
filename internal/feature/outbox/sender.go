package outbox

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
)

// SendMessage es lo que un Sender transmite de verdad.
type SendMessage struct {
	ID             string
	OrgID          string
	Channel        string
	Recipient      string
	Subject        string
	Body           string
	Template       string
	Data           map[string]any
	IdempotencyKey string
	// Attempt es el número de intento en curso (1 = primero). Un Sender cuyo
	// proveedor soporte claves de idempotencia debe enviar IdempotencyKey: así un
	// reintento tras un corte no duplica el mensaje en el proveedor.
	Attempt int
}

// SendResult es lo que devuelve un envío exitoso.
type SendResult struct {
	ProviderMessageID string
}

// Sender es el puerto que cada canal adapta (email, log, y los que añadas).
type Sender interface {
	Send(ctx context.Context, msg SendMessage) (SendResult, error)
}

// SendError distingue fallos transitorios (red, 5xx, rate limit) de permanentes
// (destinatario inválido, plantilla rechazada, 4xx).
type SendError struct {
	Err       error
	Retryable bool
}

func (e *SendError) Error() string { return e.Err.Error() }
func (e *SendError) Unwrap() error { return e.Err }

// RetryableError marca err como transitorio.
func RetryableError(err error) error { return &SendError{Err: err, Retryable: true} }

// PermanentError marca err como definitivo: el worker no lo reintenta.
func PermanentError(err error) error { return &SendError{Err: err, Retryable: false} }

// IsRetryable informa si conviene reintentar. Un error sin clasificar se trata
// como transitorio: un bug de un driver no debe descartar mensajes que quizá
// salgan en el siguiente intento (los intentos están acotados de todos modos).
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	var se *SendError
	if errors.As(err, &se) {
		return se.Retryable
	}
	return true
}

// Registry asocia cada canal con su Sender. Es seguro para uso concurrente.
type Registry struct {
	mu      sync.RWMutex
	senders map[string]Sender
}

// NewRegistry crea un registro vacío.
func NewRegistry() *Registry { return &Registry{senders: map[string]Sender{}} }

// Register añade (o reemplaza) el Sender de un canal.
func (r *Registry) Register(channel string, s Sender) error {
	if !channelRe.MatchString(channel) {
		return fmt.Errorf("outbox: invalid channel name %q", channel)
	}
	if s == nil {
		return fmt.Errorf("outbox: nil sender for channel %q", channel)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.senders[channel] = s
	return nil
}

// Get devuelve el Sender del canal.
func (r *Registry) Get(channel string) (Sender, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.senders[channel]
	return s, ok
}

// Channels lista los canales registrados, ordenados.
func (r *Registry) Channels() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.senders))
	for c := range r.senders {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}
