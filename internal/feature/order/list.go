package order

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const listPerPage = 25

// ListFilter acota el listado del panel. Page empieza en 1. PerPage es 25.
type ListFilter struct {
	Livemode    bool
	Status      string // "" = todos
	Fulfillment string // "", "unfulfilled", "fulfilled"
	NeedsReview bool   // true = solo marcados
	Invoice     bool   // true = solo los que pidieron factura
	Query       string
	Page        int
	PerPage     int
}

// ListRow es una fila del listado, sin líneas ni dirección.
type ListRow struct {
	ID                string
	Number            int64
	Status            string
	Total             amount.Minor
	CustomerName      string
	CustomerEmail     string
	NeedsReview       bool
	CreatedAt         time.Time
	FulfillmentStatus string
	ShippingMethod    string
	HasInvoice        bool
}

// List devuelve los pedidos de una organización, del más reciente al más antiguo.
// Un estado o entrega que no existe se ignora.
func (s *Service) List(ctx context.Context, orgID string, f ListFilter) ([]ListRow, int, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage <= 0 {
		f.PerPage = listPerPage
	}
	f.Query = strings.TrimSpace(f.Query)
	f.Status = normalizeStatus(f.Status)
	f.Fulfillment = normalizeFulfillment(f.Fulfillment)
	return s.repo.list(ctx, orgID, f)
}

func normalizeStatus(status string) string {
	switch status {
	case StatusPendingPayment, StatusPaid, StatusExpired, StatusCancelled:
		return status
	default:
		return ""
	}
}

func normalizeFulfillment(v string) string {
	switch v {
	case FulfillmentUnfulfilled, FulfillmentFulfilled:
		return v
	default:
		return ""
	}
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// escapeLike escapa los comodines de ILIKE para buscarlos como texto.
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
