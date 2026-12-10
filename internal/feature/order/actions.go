package order

import (
	"context"
	"database/sql"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// Tracking son los datos opcionales de seguimiento de un despacho.
type Tracking struct {
	Carrier string // hasta 80
	Number  string // hasta 80
	URL     string // vacío o URL absoluta http/https, hasta 500
}

// CancelInput es la petición de cancelación desde el panel.
type CancelInput struct {
	ExpectedStatus string // el estado que el formulario mostraba
	Reason         string // opcional, hasta 500
	NotifyBuyer    bool
}

// FulfillInput es la petición de marcar la entrega.
type FulfillInput struct {
	Tracking    Tracking // se ignora si el pedido es pickup
	NotifyBuyer bool     // se ignora si el pedido es pickup
}

// ActionEvent es lo que reciben los ganchos, dentro de la transacción.
type ActionEvent struct {
	Order       Order // ya con el cambio aplicado y con sus líneas
	WasPaid     bool  // solo en cancelación: el pedido estaba pagado
	NotifyBuyer bool
}

// ActionHook corre dentro de la transacción de Cancel o Fulfill.
type ActionHook func(ctx context.Context, tx *sql.Tx, ev ActionEvent) error

// SetAudit registra las acciones del panel. Un recorder nil no hace nada.
func (s *Service) SetAudit(rec *audit.Recorder) {
	if s != nil {
		s.audit = rec
	}
}

// OnCancelled registra una acción que corre al cancelar un pedido.
func (s *Service) OnCancelled(h ActionHook) {
	s.onCancelled = append(s.onCancelled, h)
}

// OnFulfilled registra una acción que corre al marcar la entrega.
func (s *Service) OnFulfilled(h ActionHook) {
	s.onFulfilled = append(s.onFulfilled, h)
}

// Cancel pasa el pedido a cancelled si aún se puede.
func (s *Service) Cancel(ctx context.Context, sc scope.Scope, id string, in CancelInput) (Order, error) {
	in.Reason = strings.TrimSpace(in.Reason)
	if utf8.RuneCountInString(in.Reason) > 500 {
		return Order{}, &ValidationError{Fields: map[string]string{
			"reason": "El motivo no puede superar los 500 caracteres.",
		}}
	}

	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	o, err := s.repo.getForUpdate(ctx, tx, sc.OrgID, id)
	if err != nil {
		return Order{}, err
	}
	if o.Status != in.ExpectedStatus {
		return Order{}, ErrStale
	}
	if (o.Status != StatusPendingPayment && o.Status != StatusPaid) || o.FulfillmentStatus != FulfillmentUnfulfilled {
		return Order{}, ErrNotCancellable
	}

	wasPaid := o.Status == StatusPaid
	now := s.now().UTC()
	if err := s.repo.cancel(ctx, tx, sc.OrgID, o.ID, in.Reason, now); err != nil {
		return Order{}, err
	}
	o.Status = StatusCancelled
	o.CancelledAt = &now
	o.CancelReason = in.Reason
	o.UpdatedAt = now

	if err := s.audit.RecordTx(ctx, tx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionOrderCancelled,
		EntityType: audit.EntityOrder,
		EntityID:   o.ID,
		Metadata: map[string]any{
			"number":   o.Number,
			"livemode": o.Livemode,
			"was_paid": wasPaid,
		},
	}); err != nil {
		return Order{}, err
	}

	items, err := queryItems(ctx, tx, o.OrgID, o.ID)
	if err != nil {
		return Order{}, err
	}
	o.Items = items
	ev := ActionEvent{Order: o, WasPaid: wasPaid, NotifyBuyer: in.NotifyBuyer}
	for _, h := range s.onCancelled {
		if err := h(ctx, tx, ev); err != nil {
			return Order{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Order{}, err
	}
	return o, nil
}

// Fulfill marca la entrega de un pedido pagado.
func (s *Service) Fulfill(ctx context.Context, sc scope.Scope, id string, in FulfillInput) (Order, error) {
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	o, err := s.repo.getForUpdate(ctx, tx, sc.OrgID, id)
	if err != nil {
		return Order{}, err
	}
	if o.Status != StatusPaid || o.FulfillmentStatus != FulfillmentUnfulfilled {
		return Order{}, ErrNotFulfillable
	}

	tracking := Tracking{}
	notify := false
	if o.ShippingMethod == ShippingDelivery {
		var verr *ValidationError
		tracking, verr = validateTracking(in.Tracking)
		if verr != nil {
			return Order{}, verr
		}
		notify = in.NotifyBuyer
	}

	now := s.now().UTC()
	if err := s.repo.fulfill(ctx, tx, sc.OrgID, o.ID, now, tracking.Carrier, tracking.Number, tracking.URL); err != nil {
		return Order{}, err
	}
	o.FulfillmentStatus = FulfillmentFulfilled
	o.FulfilledAt = &now
	o.TrackingCarrier = tracking.Carrier
	o.TrackingNumber = tracking.Number
	o.TrackingURL = tracking.URL
	o.UpdatedAt = now

	if err := s.audit.RecordTx(ctx, tx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionOrderFulfilled,
		EntityType: audit.EntityOrder,
		EntityID:   o.ID,
		Metadata: map[string]any{
			"number":   o.Number,
			"livemode": o.Livemode,
		},
	}); err != nil {
		return Order{}, err
	}

	items, err := queryItems(ctx, tx, o.OrgID, o.ID)
	if err != nil {
		return Order{}, err
	}
	o.Items = items
	ev := ActionEvent{Order: o, NotifyBuyer: notify}
	for _, h := range s.onFulfilled {
		if err := h(ctx, tx, ev); err != nil {
			return Order{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Order{}, err
	}
	return o, nil
}

// UpdateTracking reemplaza el seguimiento de un pedido ya despachado.
func (s *Service) UpdateTracking(ctx context.Context, sc scope.Scope, id string, t Tracking) (Order, error) {
	tracking, verr := validateTracking(t)
	if verr != nil {
		return Order{}, verr
	}

	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	o, err := s.repo.getForUpdate(ctx, tx, sc.OrgID, id)
	if err != nil {
		return Order{}, err
	}
	if o.Status != StatusPaid || o.FulfillmentStatus != FulfillmentFulfilled || o.ShippingMethod != ShippingDelivery {
		return Order{}, ErrNoTracking
	}

	now := s.now().UTC()
	if err := s.repo.updateTracking(ctx, tx, sc.OrgID, o.ID, tracking.Carrier, tracking.Number, tracking.URL, now); err != nil {
		return Order{}, err
	}
	o.TrackingCarrier = tracking.Carrier
	o.TrackingNumber = tracking.Number
	o.TrackingURL = tracking.URL
	o.UpdatedAt = now

	if err := s.audit.RecordTx(ctx, tx, audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionOrderTrackingUpdated,
		EntityType: audit.EntityOrder,
		EntityID:   o.ID,
		Metadata: map[string]any{
			"number":   o.Number,
			"livemode": o.Livemode,
		},
	}); err != nil {
		return Order{}, err
	}

	items, err := queryItems(ctx, tx, o.OrgID, o.ID)
	if err != nil {
		return Order{}, err
	}
	o.Items = items
	if err := tx.Commit(); err != nil {
		return Order{}, err
	}
	return o, nil
}

func validateTracking(t Tracking) (Tracking, *ValidationError) {
	out := Tracking{
		Carrier: strings.TrimSpace(t.Carrier),
		Number:  strings.TrimSpace(t.Number),
		URL:     strings.TrimSpace(t.URL),
	}
	fields := map[string]string{}
	if utf8.RuneCountInString(out.Carrier) > 80 {
		fields["carrier"] = "El transportista no puede superar los 80 caracteres."
	}
	if utf8.RuneCountInString(out.Number) > 80 {
		fields["tracking_number"] = "El número de seguimiento no puede superar los 80 caracteres."
	}
	if out.URL != "" {
		if utf8.RuneCountInString(out.URL) > 500 {
			fields["tracking_url"] = "El enlace no puede superar los 500 caracteres."
		} else if !validTrackingURL(out.URL) {
			fields["tracking_url"] = "El enlace debe ser una URL http o https absoluta."
		}
	}
	if len(fields) > 0 {
		return Tracking{}, &ValidationError{Fields: fields}
	}
	return out, nil
}

func validTrackingURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return true
	default:
		return false
	}
}
