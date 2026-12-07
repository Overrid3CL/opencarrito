package config

import (
	"os"
	"strings"
)

// LegalConfig identifica al responsable del servicio en las páginas legales
// públicas (/terms y /privacy). Va por entorno y no en el código para no tener
// que recompilar al constituir la sociedad o cambiar el domicilio. Todos los
// campos son opcionales: los que queden vacíos no se muestran.
type LegalConfig struct {
	// LegalName es la razón social (LEGAL_ENTITY_NAME).
	LegalName string
	// Address es el domicilio (LEGAL_ENTITY_ADDRESS).
	Address string
	// Email es el contacto para consultas legales y de privacidad
	// (LEGAL_CONTACT_EMAIL; por defecto, la dirección de MAIL_FROM).
	Email string
}

func loadLegalConfig() LegalConfig {
	email := strings.TrimSpace(os.Getenv("LEGAL_CONTACT_EMAIL"))
	if email == "" {
		email = bareEmail(os.Getenv("MAIL_FROM"))
	}
	return LegalConfig{
		LegalName: strings.TrimSpace(os.Getenv("LEGAL_ENTITY_NAME")),
		Address:   strings.TrimSpace(os.Getenv("LEGAL_ENTITY_ADDRESS")),
		Email:     email,
	}
}

// bareEmail extrae la dirección de un valor «Nombre <correo@dominio>» (el
// formato de MAIL_FROM); sin ángulos devuelve el valor recortado.
func bareEmail(from string) string {
	from = strings.TrimSpace(from)
	if start := strings.LastIndex(from, "<"); start >= 0 {
		if end := strings.Index(from[start:], ">"); end > 0 {
			return strings.TrimSpace(from[start+1 : start+end])
		}
	}
	return from
}
