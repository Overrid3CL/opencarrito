// Package search resuelve la búsqueda global de la cabecera (Ctrl/Cmd+K): una
// sola consulta que atraviesa las fuentes que cada feature registra.
//
// El slice no tiene base de datos propia ni conoce ningún dominio: cada feature
// implementa Source con lo que ya sabe buscar (su repositorio, su scope de
// organización) y la registra en cmd/api/main.go con Service.Register. Agregar
// un tipo de resultado nuevo no obliga a tocar este paquete.
package search

// Hit es una fila del desplegable, ya lista para pintar: el cliente no vuelve
// a consultar nada para mostrarla.
type Hit struct {
	ID string `json:"id"`
	// Título de la fila: el nombre del cliente, el número de documento.
	Title string `json:"title"`
	// Línea secundaria opcional: RUT, correo, etc.
	Subtitle string `json:"subtitle,omitempty"`
	// Etiqueta de estado opcional y su tono semántico (vocabulario de
	// `semanticBadge` en el frontend).
	Badge     string `json:"badge,omitempty"`
	BadgeTone string `json:"badgeTone,omitempty"`
	// Destino al elegir la fila (ruta interna que empieza con "/").
	Href string `json:"href"`
}

// Group son los resultados de una fuente.
type Group struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Hits  []Hit  `json:"hits"`
}

// Results es la respuesta de la búsqueda. Groups solo incluye las fuentes con
// coincidencias, en el orden en que se registraron. Failed lista las claves de
// las fuentes que fallaron o agotaron el tiempo: la UI puede avisar que la
// búsqueda es parcial sin tumbar los grupos que sí respondieron.
type Results struct {
	Query  string   `json:"query"`
	Groups []Group  `json:"groups"`
	Failed []string `json:"failed"`
}

// Empty indica si ninguna fuente devolvió coincidencias.
func (r Results) Empty() bool { return len(r.Groups) == 0 }

const (
	// MaxPerSource topa cada grupo: el desplegable tiene que caber en pantalla
	// y quien necesita la lista completa va al listado de la sección.
	MaxPerSource = 5
	// MinQueryLen evita que la primera tecla dispare una consulta por fuente
	// que devolvería medio catálogo.
	MinQueryLen = 2
	// MaxQueryLen acota el texto que llega a las fuentes (y a sus ILIKE).
	MaxQueryLen = 100
)
