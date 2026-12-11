package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/listsort"
	"github.com/google/uuid"
)

// Execer lo cumplen *sql.DB y *sql.Tx: Enqueue se usa igual dentro y fuera de
// una transacción.
type Execer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Enqueue inserta el mensaje usando q. Pásale la transacción de negocio del
// llamador (*sql.Tx): el mensaje existe si y solo si la transacción hace commit
// (patrón transactional outbox). Devuelve el id y created=false cuando ya existía
// un mensaje con la misma clave de idempotencia en la organización (en ese caso
// id es el del mensaje original).
func Enqueue(ctx context.Context, q Execer, m Message) (id string, created bool, err error) {
	if err := m.validate(); err != nil {
		return "", false, err
	}
	data, err := json.Marshal(nonNilMap(m.Data))
	if err != nil {
		return "", false, fmt.Errorf("%w: data is not JSON-serializable: %v", ErrInvalidMessage, err)
	}
	now := time.Now().UTC()
	next := now
	if !m.NotBefore.IsZero() {
		next = m.NotBefore.UTC()
	}
	newID := uuid.NewString()
	err = q.QueryRowContext(ctx, `
		INSERT INTO outbound_messages
		  (id, org_id, channel, recipient, subject, body, template, data, status,
		   next_attempt_at, idempotency_key, reference_type, reference_id, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,'pending',$9,$10,$11,$12,$13,$13)
		ON CONFLICT (org_id, idempotency_key) DO NOTHING
		RETURNING id`,
		newID, m.OrgID, m.Channel, strings.TrimSpace(m.Recipient), m.Subject, m.Body, m.Template, string(data),
		next, m.IdempotencyKey, m.ReferenceType, m.ReferenceID, now,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		// Ya existía: recuperar el id original.
		if err := q.QueryRowContext(ctx,
			`SELECT id FROM outbound_messages WHERE org_id = $1 AND idempotency_key = $2`,
			m.OrgID, m.IdempotencyKey).Scan(&id); err != nil {
			return "", false, fmt.Errorf("outbox: load existing message: %w", err)
		}
		return id, false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("outbox: enqueue: %w", err)
	}
	return id, true, nil
}

func nonNilMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

// Errores de dominio del repositorio.
var (
	ErrNotFound     = errors.New("outbox: message not found")
	ErrNotRetryable = errors.New("outbox: message is not failed or dead")
)

// Repository accede a outbound_messages.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

const recordColumns = `id, org_id, channel, recipient, subject, body, template, data::text, status, attempts,
	next_attempt_at, locked_at, last_error, idempotency_key, reference_type, reference_id,
	provider_message_id, created_at, updated_at, sent_at`

type rowScanner interface{ Scan(dest ...any) error }

func scanRecord(s rowScanner, extra ...any) (Record, error) {
	var r Record
	var data string
	var status string
	var locked, sent sql.NullTime
	dest := append([]any{&r.ID, &r.OrgID, &r.Channel, &r.Recipient, &r.Subject, &r.Body, &r.Template, &data, &status,
		&r.Attempts, &r.NextAttemptAt, &locked, &r.LastError, &r.IdempotencyKey, &r.ReferenceType, &r.ReferenceID,
		&r.ProviderMessageID, &r.CreatedAt, &r.UpdatedAt, &sent}, extra...)
	err := s.Scan(dest...)
	if err != nil {
		return Record{}, err
	}
	r.Data = []byte(data)
	r.Status = Status(status)
	r.LockedAt = database.NullTimePtr(locked)
	r.SentAt = database.NullTimePtr(sent)
	return r, nil
}

// Claim reserva hasta limit mensajes vencidos: los pasa a "sending" y cuenta el
// intento. Es atómico y usa FOR UPDATE SKIP LOCKED, así que dos workers (o dos
// réplicas) nunca reclaman la misma fila. El intento se cuenta al reclamar y no
// al terminar: si el proceso muere enviando, ese intento no se pierde.
func (r *Repository) Claim(ctx context.Context, now time.Time, limit int) ([]Record, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH due AS (
			SELECT id FROM outbound_messages
			WHERE status = 'pending' AND next_attempt_at <= $1
			ORDER BY next_attempt_at, created_at
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		)
		UPDATE outbound_messages m
		SET status = 'sending', locked_at = $1, attempts = m.attempts + 1, updated_at = $1
		FROM due WHERE m.id = due.id
		RETURNING `+prefixed("m", recordColumns), now.UTC(), limit)
	if err != nil {
		return nil, fmt.Errorf("outbox: claim: %w", err)
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		rec, err := scanRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("outbox: scan claimed: %w", err)
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// prefixed antepone el alias de tabla a cada columna de la lista.
func prefixed(alias, cols string) string {
	parts := strings.Split(cols, ",")
	for i, p := range parts {
		parts[i] = alias + "." + strings.TrimSpace(p)
	}
	return strings.Join(parts, ", ")
}

// RecoverStuck devuelve a la cola los mensajes que llevan en "sending" desde
// antes de staleBefore (el worker murió o se colgó). Si ya agotaron los intentos
// pasan a "dead". Es at-least-once: el envío pudo haber llegado al proveedor
// antes de la caída.
func (r *Repository) RecoverStuck(ctx context.Context, now, staleBefore time.Time, maxAttempts int) (requeued, dead int64, err error) {
	rows, err := r.db.QueryContext(ctx, `
		UPDATE outbound_messages
		SET status = CASE WHEN attempts >= $3 THEN 'dead' ELSE 'pending' END,
		    next_attempt_at = $1, locked_at = NULL, updated_at = $1,
		    last_error = 'worker interrupted while sending (stale lock recovered)'
		WHERE status = 'sending' AND locked_at < $2
		RETURNING status`, now.UTC(), staleBefore.UTC(), maxAttempts)
	if err != nil {
		return 0, 0, fmt.Errorf("outbox: recover stuck: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var st string
		if err := rows.Scan(&st); err != nil {
			return 0, 0, err
		}
		if Status(st) == StatusDead {
			dead++
		} else {
			requeued++
		}
	}
	return requeued, dead, rows.Err()
}

// MarkSent cierra un envío exitoso. attempt es el contador devuelto por Claim:
// actúa como token de fencing, de modo que un worker lento cuyo mensaje ya fue
// recuperado y reclamado por otro no pisa el estado del segundo.
func (r *Repository) MarkSent(ctx context.Context, id string, attempt int, providerID string, now time.Time) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE outbound_messages
		SET status = 'sent', sent_at = $4, locked_at = NULL, last_error = '', provider_message_id = $3, updated_at = $4
		WHERE id = $1 AND status = 'sending' AND attempts = $2`, id, attempt, providerID, now.UTC())
	return affected(res, err)
}

// MarkFailure registra un fallo: status es pending (reintento en nextAttempt),
// failed o dead.
func (r *Repository) MarkFailure(ctx context.Context, id string, attempt int, status Status, nextAttempt time.Time, lastError string, now time.Time) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE outbound_messages
		SET status = $3, next_attempt_at = $4, last_error = $5, locked_at = NULL, updated_at = $6
		WHERE id = $1 AND status = 'sending' AND attempts = $2`,
		id, attempt, string(status), nextAttempt.UTC(), truncate(lastError, 2000), now.UTC())
	return affected(res, err)
}

// Release devuelve a la cola un mensaje reclamado que no llegó a intentarse
// (apagado del worker) sin gastar el intento.
func (r *Repository) Release(ctx context.Context, id string, attempt int, now time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE outbound_messages
		SET status = 'pending', attempts = attempts - 1, locked_at = NULL, updated_at = $3
		WHERE id = $1 AND status = 'sending' AND attempts = $2`, id, attempt, now.UTC())
	return err
}

func affected(res sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return strings.ToValidUTF8(s[:max], "")
}

// PurgeSent borra los mensajes enviados antes de cutoff y devuelve cuántos.
func (r *Repository) PurgeSent(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM outbound_messages WHERE status = 'sent' AND sent_at < $1`, cutoff.UTC())
	if err != nil {
		return 0, fmt.Errorf("outbox: purge sent: %w", err)
	}
	return res.RowsAffected()
}

// Retry reencola un mensaje failed o dead (intentos a cero, de inmediato) y
// devuelve la fila tal como estaba antes, para auditarla.
func (r *Repository) Retry(ctx context.Context, id string, now time.Time) (Record, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Record{}, err
	}
	defer func() { _ = tx.Rollback() }()
	prev, err := scanRecord(tx.QueryRowContext(ctx,
		`SELECT `+recordColumns+` FROM outbound_messages WHERE id = $1 FOR UPDATE`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	if err != nil {
		return Record{}, err
	}
	if !prev.Status.Retryable() {
		return prev, ErrNotRetryable
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE outbound_messages
		SET status = 'pending', attempts = 0, next_attempt_at = $2, locked_at = NULL, updated_at = $2
		WHERE id = $1`, id, now.UTC()); err != nil {
		return Record{}, err
	}
	if err := tx.Commit(); err != nil {
		return Record{}, err
	}
	return prev, nil
}

// Get devuelve un mensaje por id.
func (r *Repository) Get(ctx context.Context, id string) (Record, error) {
	rec, err := scanRecord(r.db.QueryRowContext(ctx,
		`SELECT `+recordColumns+` FROM outbound_messages WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	return rec, err
}

// ListByOrg returns the newest messages of a channel for one organization.
func (r *Repository) ListByOrg(ctx context.Context, orgID, channel string, limit int) ([]Record, error) {
	if limit < 1 {
		limit = 25
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+recordColumns+`
		FROM outbound_messages
		WHERE org_id = $1 AND channel = $2
		ORDER BY created_at DESC, id DESC
		LIMIT $3`, orgID, channel, limit)
	if err != nil {
		return nil, fmt.Errorf("outbox: list by org: %w", err)
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		rec, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// RetryByOrg requeues a failed/dead message belonging to orgID and channel.
func (r *Repository) RetryByOrg(ctx context.Context, orgID, channel, id string, now time.Time) (Record, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Record{}, err
	}
	defer func() { _ = tx.Rollback() }()
	prev, err := scanRecord(tx.QueryRowContext(ctx,
		`SELECT `+recordColumns+` FROM outbound_messages
		 WHERE id = $1 AND org_id = $2 AND channel = $3 FOR UPDATE`, id, orgID, channel))
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	if err != nil {
		return Record{}, err
	}
	if !prev.Status.Retryable() {
		return prev, ErrNotRetryable
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE outbound_messages
		SET status = 'pending', attempts = 0, next_attempt_at = $2, locked_at = NULL, updated_at = $2
		WHERE id = $1 AND org_id = $3 AND channel = $4`, id, now.UTC(), orgID, channel); err != nil {
		return Record{}, err
	}
	if err := tx.Commit(); err != nil {
		return Record{}, err
	}
	return prev, nil
}

// ListFilter filtra el listado del operador.
type ListFilter struct {
	Status   string // "" = todos
	Page     int
	PageSize int
	Sort     string
	SortDir  string
}

// SortSpec es la lista blanca de columnas ordenables del listado.
var SortSpec = listsort.Spec{
	Columns: map[string]listsort.Column{
		"created":  {Expr: "m.created_at"},
		"status":   {Expr: "m.status"},
		"channel":  {Expr: "m.channel"},
		"attempts": {Expr: "m.attempts"},
	},
	Default:  "m.created_at DESC, m.id DESC",
	Tiebreak: "m.id DESC",
}

// List devuelve una página de mensajes (transversal a organizaciones: es la
// vista del operador de plataforma) y el total.
func (r *Repository) List(ctx context.Context, f ListFilter) ([]Record, int, error) {
	where := ""
	var args []any
	if f.Status != "" {
		where = " WHERE m.status = $1"
		args = append(args, f.Status)
	}
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM outbound_messages m`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("outbox: count: %w", err)
	}
	page, size := f.Page, f.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	n := len(args)
	q := `SELECT ` + prefixed("m", recordColumns) + `, COALESCE(o.name, '')
		FROM outbound_messages m LEFT JOIN organizations o ON o.id = m.org_id` + where +
		SortSpec.Clause(f.Sort, f.SortDir) +
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", n+1, n+2)
	args = append(args, size, (page-1)*size)
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("outbox: list: %w", err)
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var orgName string
		rec, err := scanRecord(rows, &orgName)
		if err != nil {
			return nil, 0, err
		}
		rec.OrgName = orgName
		out = append(out, rec)
	}
	return out, total, rows.Err()
}

// CountByStatus devuelve cuántos mensajes hay en cada estado.
func (r *Repository) CountByStatus(ctx context.Context) (map[Status]int, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM outbound_messages GROUP BY status`)
	if err != nil {
		return nil, fmt.Errorf("outbox: count by status: %w", err)
	}
	defer rows.Close()
	out := map[Status]int{}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[Status(st)] = n
	}
	return out, rows.Err()
}
