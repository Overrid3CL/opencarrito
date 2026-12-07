package audit

import (
	"context"
	"database/sql"
	_ "embed"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/google/uuid"
)

//go:embed migrations/052_entity_state_events.sql
var migration052 string

//go:embed migrations/175_audit_log.sql
var migration175 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "052", Name: "entity_state_events", SQL: migration052},
		{Version: "164", Name: "entity_state_events_timestamptz", Apply: func(q database.ExecQuerier) error {
			return database.ConvertTextColumnToTimestamptz(q, "entity_state_events", "occurred_at")
		}},
		{Version: "175", Name: "audit_log", SQL: migration175},
	}
}

// Este paquete tiene dos registros distintos (ver docs/auditoria.md):
//
//   - entity_state_events (Logger, este archivo): transiciones de estado de
//     entidades con snapshot. Se conserva tal cual.
//   - audit_log (Recorder, record.go): acciones administrativas por organización,
//     visibles en Configuración -> Auditoría.

// Event is an immutable state transition record.
type Event struct {
	ID          string
	OrgID       string
	EntityType  string
	EntityID    string
	FromState   string
	ToState     string
	ActorUserID string
	Snapshot    string
	OccurredAt  time.Time
}

// Logger persists state transition events.
type Logger struct {
	db *sql.DB
}

func NewLogger(db *sql.DB) *Logger {
	return &Logger{db: db}
}

func (l *Logger) Record(ctx context.Context, e Event) error {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now().UTC()
	}
	actor := actorParam(e.ActorUserID)
	_, err := l.db.ExecContext(ctx,
		`INSERT INTO entity_state_events (id, org_id, entity_type, entity_id, from_state, to_state, actor_user_id, snapshot, occurred_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		e.ID, e.OrgID, e.EntityType, e.EntityID, e.FromState, e.ToState, actor, e.Snapshot,
		e.OccurredAt.UTC(),
	)
	return err
}

// RecordTx persists within an existing transaction.
func (l *Logger) RecordTx(ctx context.Context, tx *sql.Tx, e Event) error {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now().UTC()
	}
	actor := actorParam(e.ActorUserID)
	_, err := tx.ExecContext(ctx,
		`INSERT INTO entity_state_events (id, org_id, entity_type, entity_id, from_state, to_state, actor_user_id, snapshot, occurred_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		e.ID, e.OrgID, e.EntityType, e.EntityID, e.FromState, e.ToState, actor, e.Snapshot,
		e.OccurredAt.UTC(),
	)
	return err
}

func actorParam(actorUserID string) any {
	if actorUserID == "" || actorUserID == "system" || strings.HasPrefix(actorUserID, "public") {
		return nil
	}
	return actorUserID
}
