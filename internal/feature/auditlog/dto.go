package auditlog

import (
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
)

// EntryDTO es una fila del registro tal como la consume Settings/Audit.
type EntryDTO struct {
	ID         string `json:"id"`
	OccurredAt string `json:"occurredAt"` // RFC3339 UTC
	ActorType  string `json:"actorType"`
	ActorID    string `json:"actorId"`
	ActorLabel string `json:"actorLabel"`
	// ViaSupport es true cuando un admin de plataforma actuaba como el usuario.
	ViaSupport  bool           `json:"viaSupport"`
	Action      string         `json:"action"`
	EntityType  string         `json:"entityType"`
	EntityID    string         `json:"entityId"`
	EntityLabel string         `json:"entityLabel"`
	IP          string         `json:"ip"`
	Metadata    map[string]any `json:"metadata"`
}

// ListDTO es la página de resultados más los filtros aplicados.
type ListDTO struct {
	Items    []EntryDTO `json:"items"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
	Action   string     `json:"action"`
	Actor    string     `json:"actor"`
	From     string     `json:"from"`
	To       string     `json:"to"`
}

// ActorDTO es una opción del filtro por actor.
type ActorDTO struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Label string `json:"label"`
}

func toEntryDTOs(rows []audit.Row) []EntryDTO {
	out := make([]EntryDTO, len(rows))
	for i, r := range rows {
		out[i] = EntryDTO{
			ID: r.ID, OccurredAt: r.OccurredAt.UTC().Format(time.RFC3339),
			ActorType: r.ActorType, ActorID: r.ActorID, ActorLabel: r.ActorLabel,
			ViaSupport: r.ImpersonatorID != "",
			Action:     r.Action, EntityType: r.EntityType, EntityID: r.EntityID,
			EntityLabel: entityLabel(r.Metadata), IP: r.IP, Metadata: r.Metadata,
		}
	}
	return out
}

func toActorDTOs(in []audit.ActorOption) []ActorDTO {
	out := make([]ActorDTO, len(in))
	for i, a := range in {
		out[i] = ActorDTO{ID: a.ID, Type: a.Type, Label: a.Label}
	}
	return out
}

// entityLabel elige un nombre legible para la entidad a partir de los metadatos.
func entityLabel(meta map[string]any) string {
	for _, k := range []string{"name", "email", "label"} {
		if s, ok := meta[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}
