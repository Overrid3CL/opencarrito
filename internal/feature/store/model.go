package store

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

// Modos de despacho de la tienda (stores.shipping_mode).
const (
	ShippingModeFlat  = "flat"  // costo fijo para todo Chile
	ShippingModeZones = "zones" // tarifa por zona y peso
)

// Store es la configuración de comercio de una organización.
type Store struct {
	OrgID              string
	PublicName         string
	NotificationEmail  string
	Currency           string // siempre "CLP"
	DeliveryEnabled    bool
	ShippingFlatCost   amount.Minor
	ShippingMode       string // ShippingModeFlat | ShippingModeZones
	PickupEnabled      bool
	PickupInstructions string
	// InvoiceEnabled indica si el checkout ofrece pedir factura.
	InvoiceEnabled bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Domain es un host permitido para el widget.
type Domain struct {
	ID        string
	OrgID     string
	Host      string
	CreatedAt time.Time
}

// PublishableKey es una clave pk_test_ o pk_live_ de la tienda.
type PublishableKey struct {
	ID        string
	OrgID     string
	Livemode  bool
	Key       string
	CreatedAt time.Time
	RevokedAt *time.Time
}

// KeyInfo identifica la tienda y el modo de una clave activa.
type KeyInfo struct {
	OrgID    string
	Livemode bool
}

// UpdateInput son los datos que envía el formulario de la tienda.
// ShippingFlatCost es el texto crudo: "3.990" y "-1" son inválidos.
type UpdateInput struct {
	PublicName         string
	NotificationEmail  string
	DeliveryEnabled    bool
	ShippingFlatCost   string
	PickupEnabled      bool
	PickupInstructions string
	InvoiceEnabled     bool
}
