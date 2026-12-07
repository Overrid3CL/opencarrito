package regioncl

// Region representa una región administrativa de Chile.
type Region struct {
	Code string
	Name string
}

// Datos de ISO 3166-2:CL, fecha de consulta: 2026-12-07.
var regions = []Region{
	{"AP", "Arica y Parinacota"},
	{"TA", "Tarapacá"},
	{"AN", "Antofagasta"},
	{"AT", "Atacama"},
	{"CO", "Coquimbo"},
	{"VS", "Valparaíso"},
	{"RM", "Metropolitana de Santiago"},
	{"LI", "Libertador General Bernardo O'Higgins"},
	{"ML", "Maule"},
	{"NB", "Ñuble"},
	{"BI", "Biobío"},
	{"AR", "La Araucanía"},
	{"LR", "Los Ríos"},
	{"LL", "Los Lagos"},
	{"AI", "Aysén del General Carlos Ibáñez del Campo"},
	{"MA", "Magallanes y de la Antártica Chilena"},
}

func All() []Region {
	result := make([]Region, len(regions))
	copy(result, regions)
	return result
}

func Valid(code string) bool {
	for _, r := range regions {
		if r.Code == code {
			return true
		}
	}
	return false
}

func Name(code string) (string, bool) {
	for _, r := range regions {
		if r.Code == code {
			return r.Name, true
		}
	}
	return "", false
}
