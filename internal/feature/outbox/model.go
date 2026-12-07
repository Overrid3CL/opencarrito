package outbox

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Status es el ciclo de vida de un mensaje:
//
//	pending -> sending -> sent
//	                   -> pending (fallo transitorio, con backoff)
//	                   -> failed  (error permanente: no se reintenta)
//	                   -> dead    (intentos agotados)
//
// failed y dead solo salen de ahí con el reintento manual (/admin).
type Status string

const (
	StatusPending Status = "pending"
	StatusSending Status = "sending"
	StatusSent    Status = "sent"
	StatusFailed  Status = "failed"
	StatusDead    Status = "dead"
)

// AllStatuses lista los estados en el orden en que se muestran en la UI.
func AllStatuses() []Status {
	return []Status{StatusPending, StatusSending, StatusSent, StatusFailed, StatusDead}
}

// Valid indica si s es un estado conocido.
func (s Status) Valid() bool {
	for _, v := range AllStatuses() {
		if s == v {
			return true
		}
	}
	return false
}

// Retryable indica si el operador puede reencolar el mensaje a mano.
func (s Status) Retryable() bool { return s == StatusFailed || s == StatusDead }

// Canales incluidos. Un canal nuevo es solo una cadena más: se registra su
// Sender en el Registry (ver docs/outbox.md).
const (
	ChannelEmail = "email"
	ChannelLog   = "log"
)

var channelRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

// Límites defensivos de lo que se persiste.
const (
	maxRecipientLen = 320
	maxSubjectLen   = 998
	maxBodyLen      = 256 * 1024
	maxKeyLen       = 255
)

// ErrInvalidMessage envuelve los errores de validación de Enqueue.
var ErrInvalidMessage = errors.New("outbox: invalid message")

// Message es lo que una feature encola. Solo OrgID, Channel, Recipient e
// IdempotencyKey son obligatorios; el resto depende del canal (el de email
// necesita Subject o Body).
//
// El cuerpo se guarda en claro en la base: no encoles secretos (tokens de
// verificación, enlaces de reseteo...). Esos correos se envían directo.
type Message struct {
	OrgID     string
	Channel   string
	Recipient string
	Subject   string
	Body      string
	// Template y Data son para canales con plantillas aprobadas (WhatsApp...):
	// el Sender decide cómo usarlas. Data debe ser serializable a JSON.
	Template string
	Data     map[string]any
	// IdempotencyKey identifica el mensaje lógico dentro de la organización:
	// encolar dos veces la misma clave no duplica. Construye la clave con lo que
	// hace único el aviso (tipo + entidad + destinatario), nunca con un valor
	// aleatorio.
	IdempotencyKey string
	// ReferenceType/ReferenceID enlazan el mensaje con la entidad de negocio
	// (opcional, solo para trazabilidad).
	ReferenceType string
	ReferenceID   string
	// NotBefore pospone el primer intento (cero = ahora).
	NotBefore time.Time
}

func (m Message) validate() error {
	fail := func(format string, a ...any) error {
		return fmt.Errorf("%w: %s", ErrInvalidMessage, fmt.Sprintf(format, a...))
	}
	switch {
	case strings.TrimSpace(m.OrgID) == "":
		return fail("org_id is required")
	case !channelRe.MatchString(m.Channel):
		return fail("channel %q must match %s", m.Channel, channelRe)
	case strings.TrimSpace(m.Recipient) == "":
		return fail("recipient is required")
	case len(m.Recipient) > maxRecipientLen:
		return fail("recipient too long")
	case len(m.Subject) > maxSubjectLen:
		return fail("subject too long")
	case len(m.Body) > maxBodyLen:
		return fail("body too long")
	case strings.TrimSpace(m.IdempotencyKey) == "":
		return fail("idempotency key is required")
	case len(m.IdempotencyKey) > maxKeyLen:
		return fail("idempotency key too long")
	}
	return nil
}

// Record es una fila de outbound_messages.
type Record struct {
	ID                string
	OrgID             string
	Channel           string
	Recipient         string
	Subject           string
	Body              string
	Template          string
	Data              []byte // JSON
	Status            Status
	Attempts          int
	NextAttemptAt     time.Time
	LockedAt          *time.Time
	LastError         string
	IdempotencyKey    string
	ReferenceType     string
	ReferenceID       string
	ProviderMessageID string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	SentAt            *time.Time
	// OrgName solo lo rellena List (join con organizations).
	OrgName string
}
