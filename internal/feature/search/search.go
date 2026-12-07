package search

// Feature agrupa el servicio y el handler de la búsqueda global.
//
// No recibe *sql.DB: este slice no tiene tablas propias. Cada feature registra
// su fuente con Service.Register desde cmd/api/main.go (ver ports.go).
type Feature struct {
	Service *Service
	Handler *Handler
}

func New() *Feature {
	svc := NewService()
	return &Feature{Service: svc, Handler: NewHandler(svc)}
}
