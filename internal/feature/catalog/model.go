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
