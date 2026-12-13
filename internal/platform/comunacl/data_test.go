package comunacl

import (
	"regexp"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
)

var codePattern = regexp.MustCompile(`^[0-9]{5}$`)

// Escenario «Cantidad y códigos».
func TestDatos_CantidadYCodigos(t *testing.T) {
	list := All()
	if len(list) != 346 {
		t.Fatalf("hay %d comunas, deben ser 346", len(list))
	}
	seen := map[string]bool{}
	for _, c := range list {
		if !codePattern.MatchString(c.Code) {
			t.Errorf("código %q no tiene 5 dígitos", c.Code)
		}
		if seen[c.Code] {
			t.Errorf("código %q repetido", c.Code)
		}
		seen[c.Code] = true
		if c.Name == "" {
			t.Errorf("la comuna %s no tiene nombre", c.Code)
		}
	}
}

func TestDatos_RegionCoincideConElCodigo(t *testing.T) {
	for _, c := range All() {
		want, ok := regionByNumber[c.Code[:2]]
		if !ok || c.Region != want {
			t.Errorf("%s %s: región %q, los dos primeros dígitos dicen %q", c.Code, c.Name, c.Region, want)
		}
		if !regioncl.Valid(c.Region) {
			t.Errorf("%s: la región %q no existe en regioncl", c.Code, c.Region)
		}
	}
	if len(regionByNumber) != 16 {
		t.Errorf("la tabla de regiones tiene %d entradas, deben ser 16", len(regionByNumber))
	}
}

func TestDatos_NombresPlegadosUnicosPorRegion(t *testing.T) {
	seen := map[string]string{}
	for _, c := range All() {
		key := c.Region + "|" + Fold(c.Name)
		if prev, dup := seen[key]; dup {
			t.Errorf("%s y %s tienen el mismo nombre plegado en %s", prev, c.Code, c.Region)
		}
		seen[key] = c.Code
	}
}

func TestDatos_CantidadPorRegion(t *testing.T) {
	want := map[string]int{
		"AP": 4, "TA": 7, "AN": 9, "AT": 9, "CO": 15, "VS": 38, "RM": 52, "LI": 33,
		"ML": 30, "NB": 21, "BI": 33, "AR": 32, "LR": 12, "LL": 30, "AI": 10, "MA": 11,
	}
	total := 0
	for region, n := range want {
		if got := len(ByRegion(region)); got != n {
			t.Errorf("%s tiene %d comunas, deben ser %d", region, got, n)
		}
		total += n
	}
	if total != 346 {
		t.Errorf("las cantidades suman %d", total)
	}
}

// Fija las correcciones documentadas en el ADR-0011 y en el archivo de datos.
func TestDatos_CorreccionesDelAdr0011(t *testing.T) {
	want := map[string]string{
		"05303": "Rinconada", "06204": "Marchihue",
		"16102": "Bulnes", "16103": "Chillán Viejo", "16104": "El Carmen", "16105": "Pemuco",
		"16106": "Pinto", "16107": "Quillón", "16108": "San Ignacio",
		"16203": "Coelemu", "16204": "Ninhue", "16205": "Portezuelo", "16206": "Ránquil", "16207": "Treguaco",
		"16302": "Coihueco", "16303": "Ñiquén",
	}
	for code, name := range want {
		c, ok := ByCode(code)
		if !ok || c.Name != name {
			t.Errorf("ByCode(%s) = %+v, %v; se esperaba %q", code, c, ok, name)
		}
	}
	if _, ok := Find("NB", "San Nicolás"); !ok {
		t.Error("falta San Nicolás en NB")
	}
}
