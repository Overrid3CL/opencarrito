package config

// PublicLinkConfig ajusta los enlaces públicos firmados (docs/enlaces-publicos.md).
type PublicLinkConfig struct {
	// MaxDays es la duración máxima, en días, que puede elegir quien crea un
	// enlace (PUBLIC_LINK_MAX_DAYS). Las opciones del selector (1, 7, 30 y 90
	// días) se recortan a este tope.
	MaxDays int
}

// DefaultPublicLinkMaxDays es el tope por defecto: un mes.
const DefaultPublicLinkMaxDays = 30

func loadPublicLinkConfig() PublicLinkConfig {
	days := intEnv("PUBLIC_LINK_MAX_DAYS", DefaultPublicLinkMaxDays)
	if days < 1 {
		days = DefaultPublicLinkMaxDays
	}
	return PublicLinkConfig{MaxDays: days}
}
