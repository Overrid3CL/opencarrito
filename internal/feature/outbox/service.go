package outbox

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
)

// AuditRecorder es el subconjunto de *audit.Recorder usado aquí.
type AuditRecorder interface {
	Record(ctx context.Context, e audit.Entry)
}

// Actor es el operador de plataforma que ejecuta una acción manual.
type Actor struct {
	ID    string
	Email string
	IP    string
}

// Service es la fachada que usan las features (Enqueue) y el panel de operador
// (List, Retry).
type Service struct {
	db    *sql.DB
	repo  *Repository
	audit AuditRecorder
	clock func() time.Time
}

func NewService(db *sql.DB, repo *Repository, rec AuditRecorder) *Service {
	return &Service{db: db, repo: repo, audit: rec, clock: func() time.Time { return time.Now().UTC() }}
}

// Enqueue encola fuera de una transacción de negocio. Si el mensaje debe existir
// solo cuando un cambio de negocio hace commit, usa el Enqueue de paquete con tu
// *sql.Tx.
func (s *Service) Enqueue(ctx context.Context, m Message) (id string, created bool, err error) {
	return Enqueue(ctx, s.db, m)
}

// EnqueueEmail es el atajo para correos: lo usan las features que reciben el
// encolador como interfaz sin importar este paquete (p. ej. subscription).
func (s *Service) EnqueueEmail(ctx context.Context, orgID, idempotencyKey, to, subject, body string) (bool, error) {
	_, created, err := Enqueue(ctx, s.db, Message{
		OrgID: orgID, Channel: ChannelEmail, Recipient: to, Subject: subject, Body: body,
		IdempotencyKey: idempotencyKey,
	})
	return created, err
}

// List devuelve una página para el operador y el total.
func (s *Service) List(ctx context.Context, f ListFilter) ([]Record, int, error) {
	if f.Status != "" && !Status(f.Status).Valid() {
		f.Status = ""
	}
	return s.repo.List(ctx, f)
}

// CountByStatus alimenta los contadores del encabezado.
func (s *Service) CountByStatus(ctx context.Context) (map[Status]int, error) {
	return s.repo.CountByStatus(ctx)
}

// Retry reencola a mano un mensaje failed o dead y lo audita en la organización
// dueña. ErrNotFound / ErrNotRetryable son errores de dominio.
func (s *Service) Retry(ctx context.Context, actor Actor, id string) error {
	prev, err := s.repo.Retry(ctx, id, s.clock())
	if err != nil {
		return err
	}
	if s.audit != nil {
		s.audit.Record(ctx, audit.Entry{
			OrgID:      prev.OrgID,
			Actor:      &audit.Actor{Type: audit.ActorUser, ID: actor.ID, Label: actor.Email},
			Action:     audit.ActionPlatformOutboundMessageRetried,
			EntityType: audit.EntityOutboundMessage,
			EntityID:   id,
			Metadata: map[string]any{
				"channel":         prev.Channel,
				"previous_status": string(prev.Status),
				"attempts":        prev.Attempts,
			},
			IP: actor.IP,
		})
	}
	return nil
}

// IsDomainError informa si err es un error esperado (404/409) y no un fallo.
func IsDomainError(err error) bool {
	return errors.Is(err, ErrNotFound) || errors.Is(err, ErrNotRetryable)
}

// ListByOrg returns the newest messages of a channel for one organization.
func (s *Service) ListByOrg(ctx context.Context, orgID, channel string, limit int) ([]Record, error) {
	return s.repo.ListByOrg(ctx, orgID, channel, limit)
}

// RetryByOrg requeues a failed or dead message of that organization and channel.
// An id from another organization or channel returns ErrNotFound.
func (s *Service) RetryByOrg(ctx context.Context, orgID, channel, id string) error {
	_, err := s.repo.RetryByOrg(ctx, orgID, channel, id, s.clock())
	return err
}
