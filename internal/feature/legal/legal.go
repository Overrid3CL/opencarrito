// Package legal sirve los documentos legales públicos: términos y condiciones
// y política de privacidad.
//
// El pie de las pantallas de auth y el registro enlazan a /terms y /privacy.
// El texto es una plantilla: hay que revisarlo antes de producción.
//
// IMPORTANTE: el texto que viene en web/pages/Legal/ es una PLANTILLA genérica
// y está marcada como tal en pantalla. Debe ser reemplazada (y revisada por un
// abogado) antes de salir a producción; ver docs/paginas-legales.md.
//
// El contenido vive en el frontend y no en la base: son documentos versionados
// con el código, que es lo que permite auditar «qué términos estaban vigentes
// en esta fecha».
package legal

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	gonertia "github.com/romsar/gonertia/v2"
)

// LastUpdated es la fecha (YYYY-MM-DD) de la última revisión de ambos
// documentos. Al cambiar el texto, actualízala: es el dato que permite saber
// qué versión estaba vigente cuando un cliente contrató.
const LastUpdated = "2026-11-13"

// Entity son los datos del responsable del servicio. Se inyectan desde la
// config (LEGAL_*) para no recompilar al constituir la sociedad o cambiar el
// domicilio. Todos los campos son opcionales.
type Entity struct {
	LegalName string
	Address   string
	Email     string
}

type Handler struct {
	entity Entity
}

func NewHandler(entity Entity) *Handler {
	return &Handler{entity: entity}
}

func (h *Handler) props() gonertia.Props {
	return gonertia.Props{
		"lastUpdated": LastUpdated,
		"entity": map[string]string{
			"legalName": h.entity.LegalName,
			"address":   h.entity.Address,
			"email":     h.entity.Email,
		},
	}
}

// Terms renderiza Legal/Terms.
func (h *Handler) Terms(w http.ResponseWriter, r *http.Request) {
	if err := inertia.Render(w, r, "Legal/Terms", h.props()); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// Privacy renderiza Legal/Privacy.
func (h *Handler) Privacy(w http.ResponseWriter, r *http.Request) {
	if err := inertia.Render(w, r, "Legal/Privacy", h.props()); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}
