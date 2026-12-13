package shipping

import "testing"

func TestResumenDeAreasPorRegion(t *testing.T) {
	z := Zone{ID: "z", Name: "Mixta", Areas: []Area{
		{Region: "VS", ComunaCode: "05101"}, {Region: "VS", ComunaCode: "05109"}, {Region: "RM"},
	}}
	dto := toListDTO(z)
	if len(dto.Areas) != 2 {
		t.Fatalf("áreas %+v", dto.Areas)
	}
	// Orden de regioncl: Valparaíso antes que Metropolitana.
	if dto.Areas[0].Region != "VS" || dto.Areas[0].Whole || dto.Areas[0].ComunaCount != 2 || dto.Areas[0].RegionName == "" {
		t.Fatalf("primera %+v", dto.Areas[0])
	}
	if dto.Areas[1].Region != "RM" || !dto.Areas[1].Whole || dto.Areas[1].ComunaCount != 0 {
		t.Fatalf("segunda %+v", dto.Areas[1])
	}
}

func TestDTOFormularioSeparaRegionesYComunas(t *testing.T) {
	n := int64(1000)
	dto := toFormDTO(Zone{ID: "z", Name: "Z",
		Areas: []Area{{Region: "RM"}, {Region: "VS", ComunaCode: "05109"}},
		Rates: []Rate{{MaxWeightGrams: &n, Price: 10}, {Price: 20}}})
	if len(dto.Regions) != 1 || dto.Regions[0] != "RM" || len(dto.Comunas) != 1 || dto.Comunas[0] != "05109" {
		t.Fatalf("dto %+v", dto)
	}
	if dto.Rates[0].MaxWeightGrams == nil || *dto.Rates[0].MaxWeightGrams != 1000 || dto.Rates[1].MaxWeightGrams != nil {
		t.Fatalf("tarifas %+v", dto.Rates)
	}
	empty := toFormDTO(Zone{})
	if empty.Regions == nil || empty.Comunas == nil {
		t.Fatal("las listas vacías deben serializarse como [], no null")
	}
}

func TestListasDeReferencia(t *testing.T) {
	regions, comunas := referenceLists()
	if len(regions) != 16 || len(comunas) < 340 {
		t.Fatalf("regiones %d comunas %d", len(regions), len(comunas))
	}
}
