package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
)

// Filter acota un listado. OrgID es obligatorio: toda consulta filtra por
// organización en el SQL.
type Filter struct {
	OrgID   string
	Action  string // código exacto
	ActorID string
	// From es inclusivo y To exclusivo (ambos opcionales).
	From, To time.Time
	Page     int
	PageSize int
}

// ActorOption es un actor distinto que aparece en el log de una organización.
type ActorOption struct {
	Type  string
	ID    string
	Label string
}

func (f Filter) where() (string, []any, error) {
	if strings.TrimSpace(f.OrgID) == "" {
		return "", nil, ErrNoOrg
	}
	where := []string{"org_id = $1"}
	args := []any{f.OrgID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.Action != "" {
		add("action = $%d", f.Action)
	}
	if f.ActorID != "" {
		add("actor_id = $%d", f.ActorID)
	}
	if !f.From.IsZero() {
		add("occurred_at >= $%d", f.From.UTC())
	}
	if !f.To.IsZero() {
		add("occurred_at < $%d", f.To.UTC())
	}
	return strings.Join(where, " AND "), args, nil
}

const selectCols = `id, org_id, actor_type, actor_id, actor_label, impersonator_id, action,
	entity_type, entity_id, metadata, ip_address, occurred_at`

// List devuelve una página de eventos (más recientes primero) y el total filtrado.
func (r *Recorder) List(ctx context.Context, f Filter) ([]Row, int, error) {
	where, args, err := f.where()
	if err != nil {
		return nil, 0, err
	}
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if f.PageSize <= 0 {
		f.PageSize = 25
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := r.queryRows(ctx, fmt.Sprintf(
		`SELECT %s FROM audit_log WHERE %s ORDER BY occurred_at DESC, id DESC LIMIT $%d OFFSET $%d`,
		selectCols, where, len(args)-1, len(args)), args)
	return rows, total, err
}

// Export devuelve hasta limit eventos filtrados (más recientes primero), sin paginar.
func (r *Recorder) Export(ctx context.Context, f Filter, limit int) ([]Row, error) {
	where, args, err := f.where()
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 1
	}
	args = append(args, limit)
	return r.queryRows(ctx, fmt.Sprintf(
		`SELECT %s FROM audit_log WHERE %s ORDER BY occurred_at DESC, id DESC LIMIT $%d`,
		selectCols, where, len(args)), args)
}

func (r *Recorder) queryRows(ctx context.Context, q string, args []any) ([]Row, error) {
	rs, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []Row
	for rs.Next() {
		var row Row
		var meta []byte
		if err := rs.Scan(&row.ID, &row.OrgID, &row.ActorType, &row.ActorID, &row.ActorLabel, &row.ImpersonatorID,
			&row.Action, &row.EntityType, &row.EntityID, &meta, &row.IP, &row.OccurredAt); err != nil {
			return nil, err
		}
		row.OccurredAt = row.OccurredAt.UTC()
		row.Metadata = map[string]any{}
		_ = json.Unmarshal(meta, &row.Metadata)
		out = append(out, row)
	}
	return out, rs.Err()
}

// maxActorOptions acota el selector de actores de la UI.
const maxActorOptions = 200

// ListActors devuelve los actores distintos de la organización (el más reciente
// primero), con la etiqueta de su último evento.
func (r *Recorder) ListActors(ctx context.Context, orgID string) ([]ActorOption, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, ErrNoOrg
	}
	rs, err := r.db.QueryContext(ctx,
		`SELECT actor_type, actor_id, actor_label FROM (
		     SELECT DISTINCT ON (actor_type, actor_id) actor_type, actor_id, actor_label, occurred_at
		     FROM audit_log WHERE org_id = $1 AND actor_id <> ''
		     ORDER BY actor_type, actor_id, occurred_at DESC
		 ) a ORDER BY occurred_at DESC LIMIT $2`, orgID, maxActorOptions)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []ActorOption
	for rs.Next() {
		var a ActorOption
		if err := rs.Scan(&a.Type, &a.ID, &a.Label); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rs.Err()
}

// Cleanup borra los eventos anteriores a cutoff (todas las organizaciones) por lotes
// y devuelve cuántos eliminó.
func (r *Recorder) Cleanup(ctx context.Context, cutoff time.Time) (int64, error) {
	return jobs.DeleteBatched(ctx, r.db, "audit_log", "occurred_at < $1", cutoff.UTC())
}

// CleanupJobs devuelve el job de retención de audit_log. Con retentionDays <= 0
// devuelve nil: se conserva todo el historial (AUDIT_RETENTION_DAYS=0, el valor por
// defecto).
func CleanupJobs(r *Recorder, retentionDays int) []jobs.Job {
	if r == nil || retentionDays <= 0 {
		return nil
	}
	return []jobs.Job{{
		Name:     "audit.log-retention",
		Interval: 24 * time.Hour,
		RunRows: func(ctx context.Context) (int64, error) {
			return r.Cleanup(ctx, time.Now().UTC().AddDate(0, 0, -retentionDays))
		},
	}}
}
