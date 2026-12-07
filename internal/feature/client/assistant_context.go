package client

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/assistant"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

// Adaptador del asistente de IA (caso de uso client_summary): client -> assistant,
// nunca al revés. La fuente reutiliza Service.Get, así que el filtro por
// organización y el "no encontrado" de otra organización son los de siempre.

// AssistantSource entrega a assistant la ficha de un cliente como contexto.
type AssistantSource struct {
	svc *Service
}

func NewAssistantSource(svc *Service) *AssistantSource { return &AssistantSource{svc: svc} }

func (a *AssistantSource) UseCase() assistant.UseCase { return assistant.UseCaseClientSummary }

// Context arma el contexto campo a campo (nunca reenvía el DTO de la UI).
//
// Minimización: viajan nombre, razón social, tipo, estado, direcciones, sedes y
// el nombre y cargo de los contactos. NO viajan RUT/tax id, teléfonos ni
// correos: el resumen no los necesita.
//
// Redacción: las notas internas (del cliente y de cada sede) se incluyen solo si
// quien genera tiene client.view_internal_notes, la misma regla que redacta la
// ficha en buildShowProps. Sin el permiso, el modelo nunca las recibe.
func (a *AssistantSource) Context(ctx context.Context, clientID string) (assistant.Context, error) {
	detail, err := a.svc.Get(ctx, clientID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return assistant.Context{}, assistant.ErrNotFound
		}
		return assistant.Context{}, err
	}
	return buildAssistantContext(detail, permission.Can(ctx, PermViewInternalNotes)), nil
}

func buildAssistantContext(d ClientDetail, includeInternalNotes bool) assistant.Context {
	c := d.Client
	var sections []assistant.Section

	main := []string{"Nombre: " + c.Name, "Tipo: " + assistantTypeLabel(c.ClientType)}
	if strings.TrimSpace(c.LegalName) != "" {
		main = append(main, "Razón social: "+c.LegalName)
	}
	if c.Status == StatusArchived {
		main = append(main, "Estado: archivado")
	}
	if addr := formatAddress(parseAddressJSON(c.PrimaryAddress)); addr != "" {
		main = append(main, "Dirección principal: "+addr)
	}
	if strings.TrimSpace(c.PrimaryContactName) != "" {
		main = append(main, "Contacto principal: "+contactLabel(c.PrimaryContactName, c.PrimaryContactRole))
	}
	if includeInternalNotes && strings.TrimSpace(c.InternalNotes) != "" {
		main = append(main, "Notas internas: "+c.InternalNotes)
	}
	sections = append(sections, assistant.Section{Heading: "Cliente", Lines: main})

	var locs []string
	for _, l := range d.Locations {
		line := l.Name
		if addr := formatAddress(parseAddressJSON(l.ServiceAddress)); addr != "" {
			line += " (" + addr + ")"
		}
		if strings.TrimSpace(l.AccessNotes) != "" {
			line += ". Acceso: " + l.AccessNotes
		}
		if includeInternalNotes && strings.TrimSpace(l.InternalNotes) != "" {
			line += ". Notas internas: " + l.InternalNotes
		}
		locs = append(locs, line)
	}
	sections = append(sections, assistant.Section{Heading: "Sedes", Lines: locs})

	var contacts []string
	for _, ct := range d.Contacts {
		if strings.TrimSpace(ct.Name) == "" {
			continue
		}
		contacts = append(contacts, contactLabel(ct.Name, ct.Role))
	}
	sections = append(sections, assistant.Section{Heading: "Contactos", Lines: contacts})

	return assistant.Context{Sections: sections}
}

func assistantTypeLabel(t string) string {
	if t == ClientTypeEmpresa {
		return "empresa"
	}
	return "persona natural"
}

func contactLabel(name, role string) string {
	if strings.TrimSpace(role) == "" {
		return name
	}
	return fmt.Sprintf("%s (%s)", name, role)
}

func formatAddress(a Address) string {
	var parts []string
	for _, p := range []string{a.Street1, a.Street2, a.City, a.Province, a.Country} {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, ", ")
}

// AssistantGate es lo único que la ficha necesita saber del asistente: si el
// módulo está encendido.
type AssistantGate interface {
	Enabled() bool
}

// SetAssistant conecta la puerta del asistente (cmd/api). Sin ella, la ficha no
// ofrece el botón.
func (h *Handler) SetAssistant(g AssistantGate) { h.assistant = g }

// AssistantPropsDTO es la prop `assistant` de Clients/Show.
type AssistantPropsDTO struct {
	// Enabled es true solo si el módulo está encendido Y quien mira tiene
	// assistant.use: sin ambos, la UI no muestra el botón.
	Enabled bool `json:"enabled"`
}

func (h *Handler) assistantProps(ctx context.Context) AssistantPropsDTO {
	return AssistantPropsDTO{Enabled: h.assistant != nil && h.assistant.Enabled() && permission.Can(ctx, assistant.PermUse)}
}
