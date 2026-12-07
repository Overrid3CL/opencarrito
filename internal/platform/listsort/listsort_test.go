package listsort

import "testing"

var spec = Spec{
	Columns: map[string]Column{
		"name":    {Expr: "t.name"},
		"closed": {Expr: "NULLIF(t.closed_at, '')", NullsLast: true},
	},
	Default:  "t.created_at DESC, t.name DESC",
	Tiebreak: "t.name DESC",
}

func TestClause_ColumnaConocida(t *testing.T) {
	got := spec.Clause("name", "asc")
	want := " ORDER BY t.name ASC, t.name DESC"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestClause_NullsLastEnAmbasDirecciones(t *testing.T) {
	for _, dir := range []string{"asc", "desc"} {
		got := spec.Clause("closed", dir)
		if !contains(got, "NULLS LAST") {
			t.Errorf("%s: falta NULLS LAST en %q", dir, got)
		}
	}
}

// Lo que no está en la lista blanca cae al orden por defecto: un listado roto
// por una URL editada a mano sería peor que uno ordenado como siempre.
func TestClause_ColumnaDesconocidaCaeAlDefault(t *testing.T) {
	for _, sort := range []string{"", "   ", "inventada", "t.created_at; DROP TABLE items"} {
		got := spec.Clause(sort, "asc")
		want := " ORDER BY t.created_at DESC, t.name DESC"
		if got != want {
			t.Errorf("%q: got %q want %q", sort, got, want)
		}
	}
}

// Ninguna entrada del usuario puede terminar dentro del SQL.
func TestClause_NuncaInterpolaLaEntrada(t *testing.T) {
	got := spec.Clause("name", "asc; DROP TABLE items")
	if contains(got, "DROP") {
		t.Fatalf("la dirección se interpoló: %q", got)
	}
	if !contains(got, "DESC") {
		t.Errorf("una dirección inválida debe caer a DESC: %q", got)
	}
}

func TestNormalizeDir(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"asc", Asc},
		{"ASC", Asc},
		{"  asc  ", Asc},
		{"desc", Desc},
		{"", Desc},
		{"cualquier cosa", Desc},
	} {
		if got := NormalizeDir(tc.in); got != tc.want {
			t.Errorf("NormalizeDir(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestValid(t *testing.T) {
	if !spec.Valid("name") {
		t.Error("name debería ser ordenable")
	}
	if spec.Valid("inventada") {
		t.Error("una columna fuera de la lista blanca no es válida")
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (func() bool {
		for i := 0; i+len(needle) <= len(haystack); i++ {
			if haystack[i:i+len(needle)] == needle {
				return true
			}
		}
		return false
	})()
}
