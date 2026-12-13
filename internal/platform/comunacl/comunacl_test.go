package comunacl

import (
	"sort"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
)

// Escenario «Región de cada comuna».
func TestByCode_RegionDeCadaComuna(t *testing.T) {
	c, ok := ByCode("13101")
	if !ok || c.Name != "Santiago" || c.Region != "RM" {
		t.Fatalf("ByCode(13101) = %+v, %v", c, ok)
	}
	if _, ok := ByCode("99999"); ok {
		t.Error("ByCode(99999) no debería existir")
	}
	if _, ok := ByCode(""); ok {
		t.Error("ByCode(\"\") no debería existir")
	}
}

// Escenario «Comunas de una región».
func TestByRegion_ComunasDeUnaRegion(t *testing.T) {
	list := ByRegion("AP")
	if len(list) != 4 {
		t.Fatalf("AP tiene %d comunas, deben ser 4", len(list))
	}
	names := make([]string, len(list))
	found := false
	for i, c := range list {
		names[i] = Fold(c.Name)
		if c.Name == "Arica" {
			found = true
		}
	}
	if !found {
		t.Error("AP no incluye Arica")
	}
	if !sort.StringsAreSorted(names) {
		t.Errorf("AP no está en orden alfabético: %v", names)
	}
}

func TestByRegion_OrdenAlfabeticoEnTodasLasRegiones(t *testing.T) {
	for _, r := range regioncl.All() {
		list := ByRegion(r.Code)
		names := make([]string, len(list))
		for i, c := range list {
			names[i] = Fold(c.Name)
		}
		if !sort.StringsAreSorted(names) {
			t.Errorf("%s no está en orden alfabético", r.Code)
		}
	}
	list := ByRegion("RM")
	var iNunoa, iPenalolen int
	for i, c := range list {
		switch c.Name {
		case "Ñuñoa":
			iNunoa = i
		case "Peñalolén":
			iPenalolen = i
		}
	}
	if iNunoa >= iPenalolen {
		t.Errorf("Ñuñoa (%d) debe ir antes de Peñalolén (%d)", iNunoa, iPenalolen)
	}
}

// Escenario «Toda región tiene comunas».
func TestByRegion_TodaRegionTieneComunas(t *testing.T) {
	for _, r := range regioncl.All() {
		if len(ByRegion(r.Code)) == 0 {
			t.Errorf("la región %s no tiene comunas", r.Code)
		}
	}
	if got := ByRegion("XX"); len(got) != 0 {
		t.Errorf("ByRegion(XX) = %v", got)
	}
}

func TestAll_DevuelveUnaCopia(t *testing.T) {
	a := All()
	a[0].Name = "Alterada"
	if All()[0].Name == "Alterada" {
		t.Error("All() expone su estado interno")
	}
	r := ByRegion("RM")
	r[0].Name = "Alterada"
	if ByRegion("RM")[0].Name == "Alterada" {
		t.Error("ByRegion() expone su estado interno")
	}
}

// Escenario «Sin tildes y en minúsculas».
func TestFind_SinTildesYEnMinusculas(t *testing.T) {
	c, ok := Find("RM", "nunoa")
	if !ok || c.Name != "Ñuñoa" || c.Code != "13120" {
		t.Fatalf("Find(RM, nunoa) = %+v, %v", c, ok)
	}
}

// Escenario «Espacios sobrantes».
func TestFind_EspaciosSobrantes(t *testing.T) {
	c, ok := Find("VS", "  Viña   del Mar ")
	if !ok || c.Name != "Viña del Mar" {
		t.Fatalf("Find(VS, ...) = %+v, %v", c, ok)
	}
}

// Escenario «Otra región».
func TestFind_OtraRegion(t *testing.T) {
	if c, ok := Find("RM", "Arica"); ok {
		t.Fatalf("Find(RM, Arica) encontró %+v", c)
	}
	if _, ok := Find("AP", "Arica"); !ok {
		t.Fatal("Find(AP, Arica) debe encontrarla")
	}
}

// Escenario «Nombre inexistente».
func TestFind_NombreInexistente(t *testing.T) {
	for _, name := range []string{"Santiago Centro", "", "   ", "Stgo Centro"} {
		if c, ok := Find("RM", name); ok {
			t.Errorf("Find(RM, %q) encontró %+v", name, c)
		}
	}
	if _, ok := Find("XX", "Santiago"); ok {
		t.Error("una región desconocida no debe encontrar nada")
	}
}

func TestFind_ApostrofoTipografico(t *testing.T) {
	c, ok := Find("AI", "o’higgins")
	if !ok || c.Name != "O'Higgins" {
		t.Fatalf("Find(AI, o’higgins) = %+v, %v", c, ok)
	}
}
