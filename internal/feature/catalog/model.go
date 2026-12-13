package catalog

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const (
	PermView    = "catalog.view"
	MaxProducts = 5000
	pageSize    = 50
)

// Límites de las opciones de un producto. Los comparte la validación de la
// sincronización (apiv1) y el cálculo (pricing); @opencarrito/core usa los mismos.
const (
	MaxOptions                = 5
	MaxOptionValues           = 50
	MaxOptionNameLen          = 50
	MaxOptionPriceDelta int64 = int64(amount.Max)
)

// MaxWeightGrams es el peso máximo de un producto: 1 000 kg.
const MaxWeightGrams = 1_000_000

// OptionValue es un valor elegible de una opción. PriceDelta es un int64 con
// signo: un modificador puede ser negativo y amount.Minor no admite negativos.
type OptionValue struct {
	Name       string `json:"name"`
	PriceDelta int64  `json:"price_delta"`
}

// Option es una opción de un producto (por ejemplo «Talla»). El orden de las
// opciones y de los valores es el orden en que se muestran.
type Option struct {
	Name   string        `json:"name"`
	Values []OptionValue `json:"values"`
}

// PriceRange devuelve el precio unitario más bajo y el más alto que se pueden
// formar con base y opciones, en int64 para no desbordar. Con 5 opciones de
// ±999 999 999 999 la suma cabe de sobra en 64 bits.
func PriceRange(base amount.Minor, options []Option) (lowest, highest int64) {
	lowest, highest = int64(base), int64(base)
	for _, o := range options {
		if len(o.Values) == 0 {
			continue
		}
		lo, hi := o.Values[0].PriceDelta, o.Values[0].PriceDelta
		for _, v := range o.Values[1:] {
			lo, hi = min(lo, v.PriceDelta), max(hi, v.PriceDelta)
		}
		lowest += lo
		highest += hi
	}
	return lowest, highest
}

// Product es un producto del catálogo. MaxQuantity nil no tiene tope propio.
// ArchivedAt nil significa activo.
type Product struct {
	ID          string
	Name        string
	Price       amount.Minor
	URL         string
	ImageURL    string
	Description string
	MaxQuantity *int
	// WeightGrams es el peso de una unidad, de 0 a MaxWeightGrams. 0 es «sin
	// peso declarado».
	WeightGrams int
	Options     []Option
	ArchivedAt  *time.Time
	UpdatedAt   time.Time
}

// SyncResult es el resumen de un reemplazo completo del catálogo.
type SyncResult struct {
	Created, Updated, Unchanged, Archived, Total int
}

// SyncRecord es la última sincronización guardada, para el panel.
type SyncRecord struct {
	SyncResult
	CreatedAt time.Time
}

// Page es una página del listado del panel.
type Page struct {
	Items    []Product
	Total    int
	Page     int
	PageSize int
	Query    string
	Status   string
	LastSync *SyncRecord
}
