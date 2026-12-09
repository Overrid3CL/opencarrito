package outbox

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/google/uuid"
)

// LogSender es el driver de desarrollo: escribe metadata al log y siempre
// "envía" con éxito. Nunca registra asunto ni cuerpo (pueden llevar datos
// personales) y el destinatario va enmascarado.
type LogSender struct{}

func NewLogSender() *LogSender { return &LogSender{} }

func (LogSender) Send(ctx context.Context, msg SendMessage) (SendResult, error) {
	slog.InfoContext(ctx, "outbox message sent (log driver)",
		"id", msg.ID,
		"org_id", msg.OrgID,
		"channel", msg.Channel,
		"to", MaskRecipient(msg.Recipient),
		"template", msg.Template,
		"body_bytes", len(msg.Body),
	)
	return SendResult{ProviderMessageID: "log-" + uuid.NewString()}, nil
}

// EmailSender adapta internal/platform/mail al puerto Sender. El driver real
// (resend, noop, log) lo decide MAIL_DRIVER; el outbox no lo cambia.
type EmailSender struct {
	mailer mail.Mailer
}

func NewEmailSender(m mail.Mailer) *EmailSender {
	if m == nil {
		m = mail.NewNoopMailer()
	}
	return &EmailSender{mailer: m}
}

var (
	errEmailNoRecipient = errors.New("email: recipient is required")
	errEmailNoContent   = errors.New("email: subject or body is required")
)

func (s *EmailSender) Send(ctx context.Context, msg SendMessage) (SendResult, error) {
	to := strings.TrimSpace(msg.Recipient)
	if to == "" {
		return SendResult{}, PermanentError(errEmailNoRecipient)
	}
	if strings.TrimSpace(msg.Subject) == "" && strings.TrimSpace(msg.Body) == "" {
		return SendResult{}, PermanentError(errEmailNoContent)
	}
	out := mail.Message{To: to, Subject: msg.Subject, Body: msg.Body}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(msg.Body)), "<!doctype html") {
		// Body vacío: el mailer deriva el texto a partir del HTML, como ya hace.
		out = mail.Message{To: to, Subject: msg.Subject, HTML: msg.Body}
	}
	if err := s.mailer.Send(ctx, out); err != nil {
		// mail.Mailer no distingue 4xx de 5xx: se reintenta con backoff y, si el
		// error persiste, el mensaje acaba en "dead" para revisión del operador.
		return SendResult{}, RetryableError(err)
	}
	return SendResult{}, nil
}

// MaskRecipient oculta parte del destinatario para mostrarlo al operador y en
// logs: "maria@empresa.cl" -> "m***@empresa.cl"; "+56912345678" -> "***678".
func MaskRecipient(r string) string {
	r = strings.TrimSpace(r)
	if r == "" {
		return ""
	}
	if at := strings.LastIndex(r, "@"); at > 0 {
		local, domain := []rune(r[:at]), r[at:]
		return string(local[:1]) + "***" + domain
	}
	runes := []rune(r)
	if len(runes) <= 4 {
		return "***"
	}
	return "***" + string(runes[len(runes)-3:])
}
