package client

import (
	"context"
	"errors"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/search"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/Overrid3CL/opencarrito/internal/platform/terminology"
)

// SearchSource es la fuente de clientes de la búsqueda global (ver
// internal/feature/search). Reutiliza Service.List, así que el alcance por
// organización, el filtro de activos y los campos buscables (nombre, identificador fiscal,
// contacto principal, correo y teléfono, y contactos adicionales) son los
// mismos que en el listado de /clients. La lectura de clientes está permitida
// a cualquier miembro de la organización, por eso no hay chequeo de rol.
type SearchSource struct {
	svc *Service
}

func NewSearchSource(svc *Service) *SearchSource { return &SearchSource{svc: svc} }

func (*SearchSource) Key() string { return "clients" }

// Label es el encabezado del grupo: el plural de la entidad en el vocabulario
// del rubro de la organización ("Clientes", "Pacientes"...).
func (*SearchSource) Label(ctx context.Context) string {
	return terminology.T(ctx, terminology.KeyClientPlural)
}

func searchTerm(q string) string {
	return strings.TrimSpace(q)
}

func (s *SearchSource) Search(ctx context.Context, query string, limit int) ([]search.Hit, error) {
	items, _, err := s.svc.List(ctx, Filter{Query: searchTerm(query), Page: 1, PageSize: limit})
	if err != nil {
		// Sin usuario u organización no hay alcance: el grupo no aparece.
		if errors.Is(err, scope.ErrUnauthorized) || errors.Is(err, scope.ErrNoActiveOrg) {
			return nil, nil
		}
		return nil, err
	}
	hits := make([]search.Hit, 0, len(items))
	for _, it := range items {
		hits = append(hits, search.Hit{
			ID:       it.ID,
			Title:    it.Name,
			Subtitle: searchSubtitle(it.Client),
			Href:     "/clients/" + it.ID,
		})
	}
	return hits, nil
}

// searchSubtitle arma la línea secundaria con lo que ayuda a distinguir entre
// homónimos: identificador fiscal y, si no, el contacto.
func searchSubtitle(c Client) string {
	parts := make([]string, 0, 2)
	if c.TaxID != "" {
		parts = append(parts, c.TaxID)
	}
	switch {
	case c.PrimaryContactEmail != "":
		parts = append(parts, c.PrimaryContactEmail)
	case c.PrimaryContactPhone != "":
		parts = append(parts, c.PrimaryContactPhone)
	case c.PrimaryContactName != "":
		parts = append(parts, c.PrimaryContactName)
	}
	return strings.Join(parts, " · ")
}
