// Package comunacl es la lista de comunas de Chile: 346, cada una con su
// Código Único Territorial, su nombre y el código de su región (el de
// regioncl). No usa base de datos. El origen de los datos, que no es una
// fuente del Estado, y sus correcciones están en data.go.
package comunacl

import "sort"

// Comuna es una comuna de Chile.
type Comuna struct {
	Code   string // Código Único Territorial, 5 dígitos, p. ej. "13101"
	Name   string // nombre oficial, con tildes
	Region string // código de regioncl, p. ej. "RM"
}

// regionByNumber relaciona los dos primeros dígitos del código territorial con
// el código de regioncl.
var regionByNumber = map[string]string{
	"01": "TA", "02": "AN", "03": "AT", "04": "CO", "05": "VS", "06": "LI",
	"07": "ML", "08": "BI", "09": "AR", "10": "LL", "11": "AI", "12": "MA",
	"13": "RM", "14": "LR", "15": "AP", "16": "NB",
}

var (
	all      []Comuna
	byCode   = map[string]Comuna{}
	byRegion = map[string][]Comuna{}
	// byFold indexa por región y nombre plegado.
	byFold = map[string]map[string]Comuna{}
)

func init() {
	for _, raw := range rawComunas {
		region, ok := regionByNumber[raw.code[:2]]
		if !ok {
			panic("comunacl: región desconocida para el código " + raw.code)
		}
		c := Comuna{Code: raw.code, Name: raw.name, Region: region}
		all = append(all, c)
		byCode[c.Code] = c
		byRegion[region] = append(byRegion[region], c)
		if byFold[region] == nil {
			byFold[region] = map[string]Comuna{}
		}
		byFold[region][Fold(c.Name)] = c
	}
	for _, list := range byRegion {
		sort.Slice(list, func(i, j int) bool {
			fi, fj := Fold(list[i].Name), Fold(list[j].Name)
			if fi != fj {
				return fi < fj
			}
			return list[i].Name < list[j].Name
		})
	}
}

// All devuelve las 346 comunas, ordenadas por código.
func All() []Comuna {
	out := make([]Comuna, len(all))
	copy(out, all)
	return out
}

// ByRegion devuelve las comunas de una región (código de regioncl) en orden
// alfabético. Una región desconocida devuelve una lista vacía.
func ByRegion(region string) []Comuna {
	list := byRegion[region]
	out := make([]Comuna, len(list))
	copy(out, list)
	return out
}

// ByCode busca una comuna por su código territorial.
func ByCode(code string) (Comuna, bool) {
	c, ok := byCode[code]
	return c, ok
}

// Find busca una comuna por su nombre dentro de una región, sin distinguir
// mayúsculas, tildes, diéresis, ñ de n ni espacios sobrantes. Devuelve la
// comuna con su nombre oficial. No encuentra comunas de otra región.
func Find(region, name string) (Comuna, bool) {
	c, ok := byFold[region][Fold(name)]
	return c, ok
}
