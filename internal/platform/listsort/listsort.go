// Package listsort arma la cláusula ORDER BY de los listados a partir de lo
// que pide la UI.
//
// La regla es una sola: lo que viene del cliente NUNCA entra en el SQL. El
// parámetro `sort` se busca en una lista blanca por columna y lo que se
// concatena es la expresión que declaró el repositorio; un valor desconocido
// cae al orden por defecto en vez de fallar, porque un listado que explota
// porque alguien editó la URL es peor que uno ordenado como siempre.
package listsort

import "strings"

const (
	Asc  = "asc"
	Desc = "desc"
)

// Column es la expresión SQL de una columna ordenable.
type Column struct {
	// Expr es lo que va en el ORDER BY, con el alias de tabla ya puesto
	// ("w.created_at"). Nunca contiene datos del usuario.
	Expr string
	// NullsLast ordena los vacíos al final en ambas direcciones: una fecha sin
	// valor no es "la más antigua", es "todavía no pasó".
	NullsLast bool
}

// Spec es el contrato de ordenamiento de un listado.
type Spec struct {
	// Columns son las claves públicas que acepta `?sort=`.
	Columns map[string]Column
	// Default es la cláusula completa cuando no se pide nada (o se pide algo
	// que no está en Columns). Incluye su propio desempate.
	Default string
	// Tiebreak desempata cuando la columna pedida tiene valores repetidos. Sin
	// esto, dos filas iguales pueden alternarse entre páginas y una se pierde.
	Tiebreak string
}

// NormalizeDir deja la dirección en "asc" o "desc"; cualquier otra cosa es
// descendente, que es como se leen casi todos los listados del producto.
func NormalizeDir(dir string) string {
	if strings.EqualFold(strings.TrimSpace(dir), Asc) {
		return Asc
	}
	return Desc
}

// Valid indica si la clave corresponde a una columna ordenable. Lo usan los
// handlers para no publicar en los props un `sort` que el repositorio ignoró:
// la flecha de la cabecera quedaría apuntando a una columna que no se aplicó.
func (s Spec) Valid(sort string) bool {
	_, ok := s.Columns[strings.TrimSpace(sort)]
	return ok
}

// Clause devuelve el ORDER BY completo, con el espacio inicial incluido, listo
// para concatenar después del WHERE.
func (s Spec) Clause(sort, dir string) string {
	col, ok := s.Columns[strings.TrimSpace(sort)]
	if !ok {
		return " ORDER BY " + s.Default
	}

	direction := "DESC"
	if NormalizeDir(dir) == Asc {
		direction = "ASC"
	}

	clause := " ORDER BY " + col.Expr + " " + direction
	if col.NullsLast {
		clause += " NULLS LAST"
	}
	if s.Tiebreak != "" {
		clause += ", " + s.Tiebreak
	}
	return clause
}
