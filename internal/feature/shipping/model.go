package shipping

import (
	"errors"
	"time"
)

// Límites de las zonas de una organización.
const (
	MaxZones        = 100
	MaxRatesPerZone = 20
	MaxNameLen      = 60

	// MaxWeightGrams es el mayor límite de peso de una tarifa (100 000 t).
	MaxWeightGrams int64 = 100_000_000_000
	// MaxPrice es el mayor precio de una tarifa (amount.Max).
	MaxPrice int64 = 999_999_999_999
)

var (
	ErrNotFound      = errors.New("shipping: not found")
	ErrForbidden     = errors.New("shipping: forbidden")
	ErrDuplicateName = errors.New("shipping: duplicate zone name")
	// ErrAreaTaken lo devuelve el repositorio cuando una región o comuna ya está
	// en otra zona y el chequeo previo no la vio (dos altas a la vez).
	ErrAreaTaken = errors.New("shipping: area already in another zone")
	// ErrNoZones: no se puede activar el modo por zonas sin ninguna zona.
	ErrNoZones = errors.New("shipping: no zones")
	// ErrLastZone: no se puede eliminar la última zona con el modo por zonas.
	ErrLastZone = errors.New("shipping: last zone while mode is zones")
)

// Area es una región completa (ComunaCode vacío) o una comuna. Region es el
// código de regioncl; ComunaCode, el de comunacl.
type Area struct {
	Region     string
	ComunaCode string
}

// Whole dice si el área es una región completa.
func (a Area) Whole() bool { return a.ComunaCode == "" }

// Rate es una tarifa: hasta MaxWeightGrams cuesta Price pesos. Un
// MaxWeightGrams nil es «sin límite de peso».
type Rate struct {
	ID             string
	MaxWeightGrams *int64
	Price          int64
}

// Zone es una zona de despacho de una organización.
type Zone struct {
	ID        string
	OrgID     string
	Name      string
	Areas     []Area
	Rates     []Rate // por límite ascendente; el sin límite al final
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Input es lo que envía el formulario de una zona. Los números llegan como
// texto crudo para poder marcar el campo exacto cuando son inválidos.
type Input struct {
	Name    string
	Regions []string // regiones completas (código de regioncl)
	Comunas []string // códigos de comuna (comunacl)
	Rates   []RateInput
}

// RateInput es una fila de la tabla de tarifas. MaxWeightGrams vacío es «sin
// límite de peso».
type RateInput struct {
	MaxWeightGrams string
	Price          string
}

// ValidationError lleva un mensaje por campo.
type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return "shipping: validation" }
