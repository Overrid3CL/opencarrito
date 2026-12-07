package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/google/uuid"
)

// Entry describe un evento a registrar en audit_log. Solo Action es obligatorio
// en la práctica: la organización, el actor, el impersonador y la IP se toman del
// contexto cuando no se indican.
type Entry struct {
	// OrgID sobrescribe la organización del contexto (p. ej. aceptar una invitación,
	// cuando el usuario aún no tiene organización activa).
	OrgID string
	// Actor sobrescribe el actor derivado del contexto.
	Actor *Actor
	// Action es un código de actions.go.
	Action     string
	EntityType string
	EntityID   string
	// Metadata son datos pequeños del evento (campos cambiados, nombres...). Nunca
	// incluyas tokens, contraseñas ni claves: las claves sensibles se descartan.
	Metadata map[string]any
	// IP sobrescribe la IP del contexto.
	IP string
}

// Row es una fila de audit_log ya resuelta.
type Row struct {
	ID             string
	OrgID          string
	ActorType      string
	ActorID        string
	ActorLabel     string
	ImpersonatorID string
	Action         string
	EntityType     string
	EntityID       string
	Metadata       map[string]any
	IP             string
	OccurredAt     time.Time
}

// ErrNoOrg se devuelve al resolver un evento o una consulta sin organización.
var ErrNoOrg = errors.New("audit: missing organization")

const recordTimeout = 5 * time.Second

// Recorder escribe y lee audit_log. Un *Recorder nil es válido y no hace nada al
// registrar, para que los servicios puedan instrumentarse sin exigir la dependencia
// en sus tests.
type Recorder struct {
	db *sql.DB
}

// NewRecorder crea un Recorder sobre db.
func NewRecorder(db *sql.DB) *Recorder { return &Recorder{db: db} }

// Record registra un evento. Un fallo (sin organización, error de BD) se loguea y
// NO se propaga: la operación de negocio no debe romperse por la auditoría. Usa
// RecordTx cuando el evento deba ser atómico con el cambio.
//
//	s.audit.Record(ctx, audit.Entry{Action: audit.ActionClientCreated, EntityType: audit.EntityClient, EntityID: id})
func (r *Recorder) Record(ctx context.Context, e Entry) {
	if r == nil || r.db == nil {
		return
	}
	row, err := Resolve(ctx, e)
	if err != nil {
		slog.Warn("audit: event dropped", "action", e.Action, "err", err)
		return
	}
	// El evento debe persistir aunque el cliente cierre la conexión a mitad de request.
	wctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	if err := insert(wctx, r.db, row); err != nil {
		slog.Error("audit: record failed", "action", e.Action, "org_id", row.OrgID, "err", err)
	}
}

// Execer lo cumplen *sql.DB y *sql.Tx.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// RecordTx registra el evento dentro de una transacción existente y devuelve el
// error: si falla, quien llama decide hacer rollback del cambio de negocio.
func (r *Recorder) RecordTx(ctx context.Context, tx Execer, e Entry) error {
	if r == nil {
		return nil
	}
	row, err := Resolve(ctx, e)
	if err != nil {
		return err
	}
	return insert(ctx, tx, row)
}

// Resolve completa un Entry con los datos del contexto (organización, actor,
// impersonación, IP) y sanea los metadatos. No toca la base de datos.
func Resolve(ctx context.Context, e Entry) (Row, error) {
	action := strings.TrimSpace(e.Action)
	if action == "" {
		return Row{}, errors.New("audit: empty action")
	}
	orgID := strings.TrimSpace(e.OrgID)
	if orgID == "" {
		if m, ok := orgctx.OrgMemberFromContext(ctx); ok {
			orgID = m.OrgID
		}
	}
	if orgID == "" {
		return Row{}, ErrNoOrg
	}
	actor := resolveActor(ctx, e.Actor)
	row := Row{
		ID:         uuid.NewString(),
		OrgID:      orgID,
		ActorType:  actor.Type,
		ActorID:    actor.ID,
		ActorLabel: actor.Label,
		Action:     action,
		EntityType: e.EntityType,
		EntityID:   e.EntityID,
		Metadata:   SanitizeMetadata(e.Metadata),
		IP:         e.IP,
		OccurredAt: time.Now().UTC(),
	}
	if row.IP == "" {
		row.IP = IPFromContext(ctx)
	}
	// Una impersonación solo aplica cuando actúa un usuario: el admin de soporte
	// actúa "como" ese usuario.
	if imp, ok := authctx.ImpersonationFromContext(ctx); ok && actor.Type == ActorUser {
		row.ImpersonatorID = imp.ImpersonatorID
	}
	return row, nil
}

func resolveActor(ctx context.Context, override *Actor) Actor {
	if override != nil {
		return normalizeActor(*override)
	}
	if a, ok := ActorFromContext(ctx); ok {
		return normalizeActor(a)
	}
	// Petición autenticada con API key: el contexto lleva al creador de la key como
	// usuario (por las FK), pero el actor real es la credencial.
	if k, ok := authctx.APIKeyFromContext(ctx); ok {
		return Actor{Type: ActorAPIKey, ID: k.ID, Label: k.Name}
	}
	if u, ok := authctx.UserFromContext(ctx); ok && u.ID != "" {
		return Actor{Type: ActorUser, ID: u.ID, Label: u.Email}
	}
	return Actor{Type: ActorSystem}
}

func normalizeActor(a Actor) Actor {
	switch a.Type {
	case ActorUser, ActorAPIKey, ActorSystem:
	case "":
		if a.ID != "" {
			a.Type = ActorUser
		} else {
			a.Type = ActorSystem
		}
	default:
		a.Type = ActorSystem
	}
	return a
}

// sensitiveKeyParts: si el nombre de una clave de metadatos contiene alguno de estos
// fragmentos, el valor se descarta (defensa en profundidad contra filtrar secretos).
var sensitiveKeyParts = []string{"password", "passwd", "token", "secret", "api_key", "apikey", "hash", "credential", "authorization", "otp", "totp", "private_key"}

// SanitizeMetadata elimina claves sensibles (a cualquier nivel) y devuelve una copia.
func SanitizeMetadata(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		if isSensitiveKey(k) {
			continue
		}
		out[k] = sanitizeValue(v)
	}
	return out
}

func sanitizeValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return SanitizeMetadata(t)
	case []any:
		cp := make([]any, len(t))
		for i, x := range t {
			cp[i] = sanitizeValue(x)
		}
		return cp
	default:
		return v
	}
}

func isSensitiveKey(k string) bool {
	lk := strings.ToLower(k)
	for _, p := range sensitiveKeyParts {
		if strings.Contains(lk, p) {
			return true
		}
	}
	return false
}

func insert(ctx context.Context, q Execer, row Row) error {
	meta, err := json.Marshal(row.Metadata)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx,
		`INSERT INTO audit_log (id, org_id, actor_type, actor_id, actor_label, impersonator_id,
		                        action, entity_type, entity_id, metadata, ip_address, occurred_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::jsonb,$11,$12)`,
		row.ID, row.OrgID, row.ActorType, row.ActorID, row.ActorLabel, row.ImpersonatorID,
		row.Action, row.EntityType, row.EntityID, string(meta), row.IP, row.OccurredAt.UTC(),
	)
	return err
}
