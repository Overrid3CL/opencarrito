package order

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/google/uuid"
)

type storeReader interface {
	Get(ctx context.Context, orgID string) (store.Store, error)
}

type catalogReader interface {
	FindActive(ctx context.Context, orgID string, ids []string) (map[string]catalog.Product, error)
}

// Service crea y consulta pedidos.
type Service struct {
	repo        Repository
	stores      storeReader
	catalog     catalogReader
	audit       *audit.Recorder
	onCancelled []ActionHook
	onFulfilled []ActionHook
	now         func() time.Time
}

func NewService(repo Repository, stores storeReader, products catalogReader) *Service {
	return &Service{repo: repo, stores: stores, catalog: products, now: time.Now}
}

// SetClock reemplaza el reloj (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Quote calcula líneas y totales sin escribir. Usa el mismo camino que Create.
func (s *Service) Quote(ctx context.Context, p publicapi.Principal, in QuoteInput) (pricing.Result, error) {
	st, err := s.stores.Get(ctx, p.OrgID)
	if err != nil {
		return pricing.Result{}, err
	}
	switch in.ShippingMethod {
	case "delivery":
		if !st.DeliveryEnabled {
			return pricing.Result{}, ErrShippingUnavailable
		}
	case "pickup":
		if !st.PickupEnabled {
			return pricing.Result{}, ErrShippingUnavailable
		}
	default:
		return pricing.Result{}, &ValidationError{Fields: map[string]string{
			"shipping.method": "El método de entrega debe ser delivery o pickup.",
		}}
	}

	ids := make([]string, len(in.Items))
	lines := make([]pricing.Line, len(in.Items))
	for i, it := range in.Items {
		ids[i] = it.ProductID
		lines[i] = it
	}
	found, err := s.catalog.FindActive(ctx, p.OrgID, ids)
	if err != nil {
		return pricing.Result{}, err
	}
	result, problems, err := pricing.Compute(pricing.Input{
		Lines:    lines,
		Products: found,
		Shipping: pricing.Shipping{Method: in.ShippingMethod, FlatCost: st.ShippingFlatCost},
	})
	if len(problems) > 0 {
		return pricing.Result{}, &CartError{Items: problems}
	}
	if errors.Is(err, amount.ErrOutOfRange) {
		return pricing.Result{}, &ValidationError{Fields: map[string]string{
			"items": "El total supera el máximo permitido.",
		}}
	}
	if err != nil {
		return pricing.Result{}, err
	}
	return result, nil
}

// Create valida el carrito, calcula totales y crea el pedido.
// Los pasos previos a la transacción no escriben: un total distinto no consume número.
func (s *Service) Create(ctx context.Context, p publicapi.Principal, in CreateInput) (Order, string, error) {
	result, err := s.Quote(ctx, p, QuoteInput{
		Items:          in.Items,
		ShippingMethod: in.ShippingMethod,
	})
	if err != nil {
		return Order{}, "", err
	}
	priced := result.Lines
	totals := result.Totals
	if totals.Total != in.ExpectedTotal {
		return Order{}, "", &TotalChangedError{Lines: priced, Totals: totals}
	}

	now := s.now().UTC()
	token, hash, err := NewToken()
	if err != nil {
		return Order{}, "", err
	}
	o := Order{
		ID: uuid.NewString(), OrgID: p.OrgID, Livemode: p.Livemode,
		Status: StatusPendingPayment, Currency: "CLP", Totals: totals,
		Customer: in.Customer, ShippingMethod: in.ShippingMethod,
		OriginHost: p.OriginHost, Items: priced,
		CreatedAt: now, UpdatedAt: now, ExpiresAt: now.Add(TTL),
		FulfillmentStatus: FulfillmentUnfulfilled,
	}
	if in.ShippingMethod == "delivery" {
		o.Address = in.Address
	}

	tx, err := s.repo.begin(ctx)
	if err != nil {
		return Order{}, "", err
	}
	defer func() { _ = tx.Rollback() }()

	number, err := s.repo.nextNumber(ctx, tx, p.OrgID, p.Livemode)
	if err != nil {
		return Order{}, "", err
	}
	o.Number = number
	if err := s.repo.insert(ctx, tx, o, hash); err != nil {
		return Order{}, "", err
	}
	if err := s.repo.insertItems(ctx, tx, o.OrgID, o.ID, priced); err != nil {
		return Order{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return Order{}, "", err
	}
	return o, token, nil
}

// GetByToken busca un pedido por su token público, dentro de una tienda y un modo.
func (s *Service) GetByToken(ctx context.Context, orgID string, livemode bool, token string) (Order, error) {
	hash, ok := HashToken(token)
	if !ok {
		return Order{}, ErrNotFound
	}
	return s.repo.getByHash(ctx, orgID, livemode, hash)
}

// GetByTokenAnyStore busca un pedido solo por su token. Únicamente para la vuelta
// de la pasarela, donde el navegador llega sin clave publicable y el token es la credencial.
func (s *Service) GetByTokenAnyStore(ctx context.Context, token string) (Order, error) {
	hash, ok := HashToken(token)
	if !ok {
		return Order{}, ErrNotFound
	}
	return s.repo.getByHashAny(ctx, hash)
}

// GetByID es para el panel y para pagos. Siempre filtra por organización.
func (s *Service) GetByID(ctx context.Context, orgID, id string) (Order, error) {
	return s.repo.getByID(ctx, orgID, id)
}

// GetForUpdate lee el pedido dentro de tx con SELECT … FOR UPDATE, sin líneas.
func (s *Service) GetForUpdate(ctx context.Context, tx *sql.Tx, orgID, id string) (Order, error) {
	return s.repo.getForUpdate(ctx, tx, orgID, id)
}

// ItemsTx lee las líneas del pedido dentro de tx. GetForUpdate no las trae.
func (s *Service) ItemsTx(ctx context.Context, tx *sql.Tx, orgID, orderID string) ([]pricing.PricedLine, error) {
	return queryItems(ctx, tx, orgID, orderID)
}

// MarkPaid pasa el pedido a pagado dentro de la transacción del llamador.
// Es el único código que hace ese cambio. Acepta pending_payment y expired.
func (s *Service) MarkPaid(ctx context.Context, tx *sql.Tx, orgID, id string, paidAt time.Time) error {
	return s.repo.markPaid(ctx, tx, orgID, id, paidAt)
}

// FlagForReview marca el pedido para una persona, dentro de la transacción del llamador.
// No cambia el estado. reason es un código corto.
func (s *Service) FlagForReview(ctx context.Context, tx *sql.Tx, orgID, id, reason string) error {
	return s.repo.flagForReview(ctx, tx, orgID, id, reason, s.now())
}

// ExpireDue vence los pedidos sin pagar cuyo expires_at ya pasó. Devuelve cuántos.
func (s *Service) ExpireDue(ctx context.Context, now time.Time) (int64, error) {
	return s.repo.expireDue(ctx, now)
}
