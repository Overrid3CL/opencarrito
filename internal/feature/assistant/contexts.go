package assistant

import "context"

// Context es el contenido que un caso de uso entrega al prompt: secciones de
// líneas de texto ya armadas campo por campo por la feature dueña del recurso.
//
// Minimización de datos: la fuente de contexto decide qué viaja al proveedor.
// Debe construirse a mano, campo a campo, nunca reenviando el DTO de la UI, y
// respetar lo que el usuario que genera puede ver (p. ej. sin notas internas si
// no tiene el permiso).
type Context struct {
	Sections []Section
}

// Section agrupa líneas bajo un encabezado ("Datos del cliente", "Sedes"...).
type Section struct {
	Heading string
	Lines   []string
}

// ContextSource entrega el contexto de un caso de uso. Se implementa en la
// feature dueña del recurso (feature -> assistant, nunca al revés; assistant no
// importa a ninguna feature de dominio) y se registra con
// Service.RegisterSource.
//
// La implementación debe reutilizar el servicio de su feature (que ya filtra
// por organización y valida acceso) y devolver ErrNotFound si el recurso no
// existe o es de otra organización.
type ContextSource interface {
	// UseCase es el caso de uso al que sirve esta fuente.
	UseCase() UseCase
	// Context arma el contexto del recurso referenceID para el usuario del ctx.
	Context(ctx context.Context, referenceID string) (Context, error)
}
