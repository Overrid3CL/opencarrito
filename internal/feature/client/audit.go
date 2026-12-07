package client

import (
	"context"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// changedClientFields devuelve los nombres (no los valores) de los campos del
// cliente que difieren entre before y after, más "locations"/"contacts" cuando
// cambia su cantidad.
func changedClientFields(before, after Client, beforeLocs, afterLocs, beforeContacts, afterContacts int) []string {
	var out []string
	check := func(name, old, next string) {
		if old != next {
			out = append(out, name)
		}
	}
	check("client_type", before.ClientType, after.ClientType)
	check("name", before.Name, after.Name)
	check("legal_name", before.LegalName, after.LegalName)
	check("tax_id", before.TaxID, after.TaxID)
	check("primary_address", before.PrimaryAddress, after.PrimaryAddress)
	check("internal_notes", before.InternalNotes, after.InternalNotes)
	check("source_id", before.SourceID, after.SourceID)
	check("primary_contact_name", before.PrimaryContactName, after.PrimaryContactName)
	check("primary_contact_phone", before.PrimaryContactPhone, after.PrimaryContactPhone)
	check("primary_contact_email", before.PrimaryContactEmail, after.PrimaryContactEmail)
	check("primary_contact_role", before.PrimaryContactRole, after.PrimaryContactRole)
	if beforeLocs != afterLocs {
		out = append(out, "locations")
	}
	if beforeContacts != afterContacts {
		out = append(out, "contacts")
	}
	return out
}

// recordAuditLog escribe el evento en audit_log (visible en Configuración ->
// Auditoría). Es complementario a recordAudit (entity_state_events).
func (s *Service) recordAuditLog(ctx context.Context, sc scope.Scope, action, clientID, name string, extra map[string]any) {
	meta := map[string]any{"name": name}
	for k, v := range extra {
		meta[k] = v
	}
	s.auditLog.Record(ctx, audit.Entry{OrgID: sc.OrgID, Action: action,
		EntityType: audit.EntityClient, EntityID: clientID, Metadata: meta})
}
