package dbenv

import (
	"os"
	"testing"
)

func TestDefault_UsesTestDatabaseWhenUnset(t *testing.T) {
	t.Setenv("DB_DATABASE", "")
	if err := os.Unsetenv("DB_DATABASE"); err != nil {
		t.Fatalf("unset: %v", err)
	}
	Default()
	if got := os.Getenv("DB_DATABASE"); got != "opencarrito_test" {
		t.Fatalf("DB_DATABASE = %q, want opencarrito_test", got)
	}
}

// CI fija DB_DATABASE=opencarrito y no tiene una base opencarrito_test: pisar ese valor
// dejaría la suite apuntando a una base que no existe.
func TestDefault_KeepsExplicitValue(t *testing.T) {
	t.Setenv("DB_DATABASE", "opencarrito")
	Default()
	if got := os.Getenv("DB_DATABASE"); got != "opencarrito" {
		t.Fatalf("DB_DATABASE = %q, want opencarrito", got)
	}
}
