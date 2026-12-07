package migrateall_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
)

var updateGolden = flag.Bool("update-catalog-golden", false,
	"reescribe testdata/catalog.golden con el catálogo actual")

// El runner de migraciones decide si algo ya corrió mirando SOLO la versión
// (schema_migrations está indexada por version). Si un número se reutiliza para
// otra migración, en toda base que ya tenía el número viejo la migración NUEVA
// se salta en silencio y el deploy queda verde con el esquema incompleto: así
// se pierde una columna sin que nada falle.
//
// Este golden congela el mapa versión→nombre. Agregar migraciones al final no
// lo rompe; renombrar o reutilizar un número sí.
//
// Para agregar migraciones nuevas:
//
//	go test ./internal/platform/migrateall -run TestCatalog_GoldenVersions -update-catalog-golden
//
// y revisa el diff: solo deben aparecer LÍNEAS NUEVAS. Si cambió una línea
// existente, estás renumerando y vas a romper las bases ya desplegadas.
func TestCatalog_GoldenVersions(t *testing.T) {
	catalog := migrateall.Catalog(nil)
	var b strings.Builder
	for _, m := range catalog {
		b.WriteString(m.Version)
		b.WriteString(" ")
		b.WriteString(m.Name)
		b.WriteString("\n")
	}
	got := b.String()

	path := filepath.Join("testdata", "catalog.golden")
	if *updateGolden {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatalf("mkdir testdata: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatalf("escribir golden: %v", err)
		}
		t.Logf("golden actualizado: %s", path)
		return
	}

	wantBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("leer golden (%s): %v", path, err)
	}
	want := strings.ReplaceAll(string(wantBytes), "\r\n", "\n")
	if got == want {
		return
	}

	wantLines := strings.Split(strings.TrimRight(want, "\n"), "\n")
	gotLines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	wantByVersion := map[string]string{}
	for _, line := range wantLines {
		v, n, _ := strings.Cut(line, " ")
		wantByVersion[v] = n
	}
	for _, line := range gotLines {
		v, n, _ := strings.Cut(line, " ")
		if prev, ok := wantByVersion[v]; ok && prev != n {
			t.Errorf("la versión %s cambió de nombre: golden %q, catálogo %q. "+
				"Reutilizar un número hace que la migración nueva se salte en las "+
				"bases que ya tenían la vieja: dale un número libre",
				v, prev, n)
		}
		delete(wantByVersion, v)
	}
	for v, n := range wantByVersion {
		t.Errorf("la versión %s (%s) desapareció del catálogo; su número queda quemado "+
			"en las bases desplegadas y no se puede reutilizar", v, n)
	}
	if !t.Failed() {
		t.Errorf("el catálogo tiene migraciones nuevas sin registrar en el golden.\n"+
			"Corre: go test ./internal/platform/migrateall -run %s -update-catalog-golden",
			t.Name())
	}
}
