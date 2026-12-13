package shipping

import (
	"github.com/Overrid3CL/opencarrito/internal/platform/comunacl"
	"github.com/Overrid3CL/opencarrito/internal/platform/regioncl"
)

type rateDTO struct {
	MaxWeightGrams *int64 `json:"maxWeightGrams"` // null: sin límite de peso
	Price          int64  `json:"price"`
}

// areaSummaryDTO resume las áreas de una región en una zona para la lista.
type areaSummaryDTO struct {
	Region      string `json:"region"`
	RegionName  string `json:"regionName"`
	Whole       bool   `json:"whole"`
	ComunaCount int    `json:"comunaCount"`
}

// zoneListDTO es una fila de la lista de zonas.
type zoneListDTO struct {
	ID    string           `json:"id"`
	Name  string           `json:"name"`
	Areas []areaSummaryDTO `json:"areas"`
	Rates []rateDTO        `json:"rates"`
}

// zoneFormDTO es la zona completa para el formulario de edición.
type zoneFormDTO struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Regions []string  `json:"regions"` // regiones completas
	Comunas []string  `json:"comunas"` // códigos de comuna
	Rates   []rateDTO `json:"rates"`
}

type regionDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type comunaDTO struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Region string `json:"region"`
}

func toRateDTOs(rates []Rate) []rateDTO {
	out := make([]rateDTO, len(rates))
	for i, r := range rates {
		out[i] = rateDTO{MaxWeightGrams: r.MaxWeightGrams, Price: r.Price}
	}
	return out
}

func toListDTO(z Zone) zoneListDTO {
	counts := map[string]int{}
	whole := map[string]bool{}
	var order []string
	for _, a := range z.Areas {
		if _, seen := counts[a.Region]; !seen {
			counts[a.Region] = 0
			order = append(order, a.Region)
		}
		if a.Whole() {
			whole[a.Region] = true
		} else {
			counts[a.Region]++
		}
	}
	areas := make([]areaSummaryDTO, 0, len(order))
	// El orden de las regiones es el de regioncl (norte a sur).
	for _, reg := range regioncl.All() {
		if _, ok := counts[reg.Code]; !ok {
			continue
		}
		areas = append(areas, areaSummaryDTO{
			Region: reg.Code, RegionName: reg.Name, Whole: whole[reg.Code], ComunaCount: counts[reg.Code],
		})
	}
	return zoneListDTO{ID: z.ID, Name: z.Name, Areas: areas, Rates: toRateDTOs(z.Rates)}
}

func toListDTOs(zs []Zone) []zoneListDTO {
	out := make([]zoneListDTO, len(zs))
	for i, z := range zs {
		out[i] = toListDTO(z)
	}
	return out
}

func toFormDTO(z Zone) zoneFormDTO {
	out := zoneFormDTO{ID: z.ID, Name: z.Name, Regions: []string{}, Comunas: []string{}, Rates: toRateDTOs(z.Rates)}
	for _, a := range z.Areas {
		if a.Whole() {
			out.Regions = append(out.Regions, a.Region)
		} else {
			out.Comunas = append(out.Comunas, a.ComunaCode)
		}
	}
	return out
}

// referenceLists son las regiones y las comunas que el formulario ofrece.
func referenceLists() ([]regionDTO, []comunaDTO) {
	regions := make([]regionDTO, 0, 16)
	for _, r := range regioncl.All() {
		regions = append(regions, regionDTO{Code: r.Code, Name: r.Name})
	}
	all := comunacl.All()
	comunas := make([]comunaDTO, len(all))
	for i, c := range all {
		comunas[i] = comunaDTO{Code: c.Code, Name: c.Name, Region: c.Region}
	}
	return regions, comunas
}
