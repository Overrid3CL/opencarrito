package database

import (
	"os"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/testutil/dbenv"
)

// Los tests de este paquete arman su configuración con config.Load(), cuyo
// default de base es `opencarrito` (la de desarrollo). Sin esto, un `go test ./...`
// local escribe en la base con la que se trabaja.
func TestMain(m *testing.M) {
	dbenv.Default()
	os.Exit(m.Run())
}
