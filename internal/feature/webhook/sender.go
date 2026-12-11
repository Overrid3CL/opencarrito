package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
)

// Sender cumple outbox.Sender para el canal "webhook".
type Sender struct {
	store    *Store
	deliver  *Deliverer
}

// NewSender arma el adaptador del outbox.
func NewSender(store *Store, deliver *Deliverer) *Sender {
	return &Sender{store: store, deliver: deliver}
}

// Send entrega el mensaje del outbox al destino vigente.
func (s *Sender) Send(ctx context.Context, msg outbox.SendMessage) (outbox.SendResult, error) {
	livemode, eventID, err := parseWebhookData(msg.Data)
	if err != nil {
		return outbox.SendResult{}, outbox.PermanentError(err)
	}
	ep, ok, err := s.store.Get(ctx, msg.OrgID, livemode)
	if err != nil {
		return outbox.SendResult{}, err
	}
	if !ok || !ep.Enabled {
		return outbox.SendResult{}, outbox.PermanentError(fmt.Errorf("destino no disponible"))
	}
	status, err := s.deliver.Deliver(ctx, ep, eventID, []byte(msg.Body))
	if err != nil {
		if isDestinationDenied(err) {
			return outbox.SendResult{}, outbox.PermanentError(fmt.Errorf("destino no permitido"))
		}
		slog.Info("webhook send failed", "host", requestHost(ep.URL), "kind", classifyNetErr(err))
		return outbox.SendResult{}, outbox.RetryableError(fmt.Errorf("%s", RetryableNetMessage(err)))
	}
	if status >= 200 && status < 300 {
		return outbox.SendResult{ProviderMessageID: eventID}, nil
	}
	return outbox.SendResult{}, outbox.RetryableError(fmt.Errorf("%s", HTTPStatusError(status)))
}

func parseWebhookData(data map[string]any) (livemode bool, eventID string, err error) {
	if data == nil {
		return false, "", fmt.Errorf("webhook: data vacío")
	}
	if v, ok := data["event_id"]; ok {
		eventID, _ = v.(string)
	}
	if eventID == "" {
		return false, "", fmt.Errorf("webhook: falta event_id")
	}
	switch v := data["livemode"].(type) {
	case bool:
		livemode = v
	case string:
		livemode = v == "true"
	default:
		// JSON numbers from some paths; treat missing as false after marshal roundtrip.
		if raw, ok := data["livemode"]; ok && raw != nil {
			b, _ := json.Marshal(raw)
			_ = json.Unmarshal(b, &livemode)
		}
	}
	return livemode, eventID, nil
}
