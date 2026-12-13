package store

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type storeDTO struct {
	PublicName         string `json:"publicName"`
	NotificationEmail  string `json:"notificationEmail"`
	DeliveryEnabled    bool   `json:"deliveryEnabled"`
	ShippingFlatCost   int64  `json:"shippingFlatCost"`
	ShippingMode       string `json:"shippingMode"`
	PickupEnabled      bool   `json:"pickupEnabled"`
	PickupInstructions string `json:"pickupInstructions"`
	InvoiceEnabled     bool   `json:"invoiceEnabled"`
}

type domainDTO struct {
	ID   string `json:"id"`
	Host string `json:"host"`
}

func toStoreDTO(s Store) storeDTO {
	return storeDTO{
		PublicName:         s.PublicName,
		NotificationEmail:  s.NotificationEmail,
		DeliveryEnabled:    s.DeliveryEnabled,
		ShippingFlatCost:   int64(s.ShippingFlatCost),
		ShippingMode:       s.ShippingMode,
		PickupEnabled:      s.PickupEnabled,
		PickupInstructions: s.PickupInstructions,
		InvoiceEnabled:     s.InvoiceEnabled,
	}
}

func toDomainDTOs(domains []Domain) []domainDTO {
	out := make([]domainDTO, 0, len(domains))
	for _, d := range domains {
		out = append(out, domainDTO{ID: d.ID, Host: d.Host})
	}
	return out
}

func chiParam(r *http.Request, name string) string { return chi.URLParam(r, name) }
