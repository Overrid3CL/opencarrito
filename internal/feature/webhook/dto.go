package webhook

import (
	"encoding/json"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
)

type endpointDTO struct {
	Mode       string `json:"mode"`
	URL        string `json:"url"`
	Enabled    bool   `json:"enabled"`
	Configured bool   `json:"configured"`
}

type deliveryDTO struct {
	ID           string `json:"id"`
	CreatedAt    string `json:"createdAt"`
	Type         string `json:"type"`
	OrderID      string `json:"orderId,omitempty"`
	OrderNumber  int64  `json:"orderNumber,omitempty"`
	Livemode     bool   `json:"livemode"`
	Status       string `json:"status"`
	StatusLabel  string `json:"statusLabel"`
	Attempts     int    `json:"attempts"`
	LastError    string `json:"lastError"`
	CanRetry     bool   `json:"canRetry"`
}

type testResultDTO struct {
	Mode    string `json:"mode"`
	Message string `json:"message"`
}

func toDeliveryDTO(rec outbox.Record) deliveryDTO {
	var data map[string]any
	_ = json.Unmarshal(rec.Data, &data)
	livemode, _ := data["livemode"].(bool)
	dto := deliveryDTO{
		ID:          rec.ID,
		CreatedAt:   rec.CreatedAt.UTC().Format(time.RFC3339),
		Type:        rec.Subject,
		OrderID:     rec.ReferenceID,
		Livemode:    livemode,
		Status:      string(rec.Status),
		StatusLabel: deliveryStatusLabel(rec.Status, rec.Attempts),
		Attempts:    rec.Attempts,
		LastError:   rec.LastError,
		CanRetry:    rec.Status.Retryable(),
	}
	var body struct {
		Data struct {
			Order struct {
				Number int64 `json:"number"`
			} `json:"order"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(rec.Body), &body); err == nil {
		dto.OrderNumber = body.Data.Order.Number
	}
	return dto
}

func deliveryStatusLabel(st outbox.Status, attempts int) string {
	switch st {
	case outbox.StatusSent:
		return "Entregado"
	case outbox.StatusSending:
		return "Reintentando"
	case outbox.StatusPending:
		if attempts > 0 {
			return "Reintentando"
		}
		return "Pendiente"
	case outbox.StatusFailed, outbox.StatusDead:
		return "Falló"
	default:
		return string(st)
	}
}
