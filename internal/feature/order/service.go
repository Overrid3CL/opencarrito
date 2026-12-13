package order

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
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

// couponReader lee cupones: una lectura simple (cotización) y una con bloqueo
// dentro de la transacción del pedido. Lo implementa coupon.Service.
type couponReader interface {
	FindByCode(ctx context.Context, orgID, code string) (coupon.Coupon, error)
	FindByCodeForUpdate(ctx context.Context, tx *sql.Tx, orgID, code string) (coupon.Coupon, error)
}

// zoneReader resuelve la zona de despacho de un destino. Lo implementa
// shipping.Service. Devuelve nil si ninguna zona cubre el destino.
type zoneReader interface {
	ResolveZone(ctx context.Context, orgID, region, comunaCode string) (*pricing.Zone, error)
}

type catalogReader interface {
	FindActive(ctx context.Context, orgID string, ids []string) (map[string]catalog.Product, error)
}

// Service crea y consulta pedidos.
type Service struct {
	repo        Repository
	stores      storeReader
	catalog     catalogReader
	coupons     couponReader
	zones       zoneReader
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

// SetCoupons conecta la lectura de cupones. Sin ella ningún cupón está disponible.
func (s *Service) SetCoupons(c couponReader) { s.coupons = c }

// SetZones conecta la lectura de zonas. Sin ella, una tienda en modo por zonas
// no tiene despacho a ningún destino.
func (s *Service) SetZones(z zoneReader) { s.zones = z }

// quoteSetup es lo leído para calcular: el método de entrega ya validado contra
// la tienda y los productos del catálogo.
type quoteSetup struct {
	lines    []pricing.Line
	found    map[string]catalog.Product
	shipping pricing.Shipping
}

// setup valida el método de entrega y lee el catálogo. Es el principio común de
// la cotización y de la creación del pedido.
func (s *Service) setup(ctx context.Context, orgID string, items []pricing.Line, method string, dest Destination) (quoteSetup, error) {
	st, err := s.stores.Get(ctx, orgID)
	if err != nil {
		return quoteSetup{}, err
	}
	switch method {
	case "delivery":
		if !st.DeliveryEnabled {
			return quoteSetup{}, ErrShippingUnavailable
		}
	case "pickup":
		if !st.PickupEnabled {
			return quoteSetup{}, ErrShippingUnavailable
		}
	default:
		return quoteSetup{}, &ValidationError{Fields: map[string]string{
			"shipping.method": "El método de entrega debe ser delivery o pickup.",
		}}
	}

	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ProductID
	}
	found, err := s.catalog.FindActive(ctx, orgID, ids)
	if err != nil {
		return quoteSetup{}, err
	}
	shipping := pricing.Shipping{Method: method, Mode: st.ShippingMode, FlatCost: st.ShippingFlatCost}
	if method == "delivery" && st.ShippingMode == store.ShippingModeZones && s.zones != nil {
		if shipping.Zone, err = s.zones.ResolveZone(ctx, orgID, dest.Region, dest.ComunaCode); err != nil {
			return quoteSetup{}, err
		}
	}
	return quoteSetup{lines: items, found: found, shipping: shipping}, nil
}

// compute llama a la calculadora con el cupón disponible (o nil) y traduce sus
// problemas a errores del servicio. Pedir un cupón que no está disponible lo
// informa como no aplicado, sin distinguir la causa.
func (q quoteSetup) compute(cp *pricing.Coupon) (pricing.Result, error) {
	result, problems, err := pricing.Compute(pricing.Input{
		Lines: q.lines, Products: q.found, Shipping: q.shipping, Coupon: cp,
	})
	if len(problems) > 0 {
		return pricing.Result{}, &CartError{Items: problems}
	}
	var noShipping *pricing.ShippingError
	if errors.As(err, &noShipping) {
		return pricing.Result{}, &ShippingDestinationError{Reason: noShipping.Reason}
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

// notAvailable es el resultado de un código que no está disponible.
func notAvailable(code string) *pricing.CouponResult {
	return &pricing.CouponResult{Code: code, Reason: pricing.ReasonInvalid}
}

// availableCoupon busca el cupón y evalúa si está disponible ahora y en este
// modo. Con tx lo lee con bloqueo (FOR UPDATE) y cuenta dentro de ella; sin tx
// no bloquea (cotización). Devuelve nil si el cupón no existe o no está disponible.
func (s *Service) availableCoupon(ctx context.Context, tx *sql.Tx, p publicapi.Principal, code string) (*coupon.Coupon, error) {
	if s.coupons == nil {
		return nil, nil
	}
	if _, ok := coupon.NormalizeCode(code); !ok {
		return nil, nil
	}
	var (
		c   coupon.Coupon
		err error
	)
	if tx != nil {
		c, err = s.coupons.FindByCodeForUpdate(ctx, tx, p.OrgID, code)
	} else {
		c, err = s.coupons.FindByCode(ctx, p.OrgID, code)
	}
	if errors.Is(err, coupon.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	uses := 0
	if c.MaxUses != nil {
		if uses, err = s.repo.countCouponUses(ctx, tx, p.OrgID, c.ID, p.Livemode, now); err != nil {
			return nil, err
		}
	}
	if !c.Available(now, uses) {
		return nil, nil
	}
	return &c, nil
}

func toPricingCoupon(c *coupon.Coupon) *pricing.Coupon {
	if c == nil {
		return nil
	}
	return &pricing.Coupon{Code: c.Code, Kind: c.Kind, Value: c.Value, MinSubtotal: amount.Minor(c.MinSubtotal)}
}

// Quote calcula líneas y totales sin escribir. Usa el mismo camino que Create.
func (s *Service) Quote(ctx context.Context, p publicapi.Principal, in QuoteInput) (pricing.Result, error) {
	q, err := s.setup(ctx, p.OrgID, in.Items, in.ShippingMethod, in.Destination)
	if err != nil {
		return pricing.Result{}, err
	}
	var cp *coupon.Coupon
	if in.Coupon != nil {
		if cp, err = s.availableCoupon(ctx, nil, p, *in.Coupon); err != nil {
			return pricing.Result{}, err
		}
	}
	result, err := q.compute(toPricingCoupon(cp))
	if err != nil {
		return pricing.Result{}, err
	}
	if in.Coupon != nil && result.Coupon == nil {
		result.Coupon = notAvailable(*in.Coupon)
	}
	return result, nil
}

// Create valida el carrito, calcula totales y crea el pedido.
// Los pasos previos a la transacción no escriben: un total distinto no consume número.
// Con cupón todo ocurre dentro de la transacción: el cupón se lee con bloqueo, se
// cuentan sus usos y recién entonces se calcula, se compara el total y se inserta.
// Así dos pedidos del último uso se atienden uno tras otro.
func (s *Service) Create(ctx context.Context, p publicapi.Principal, in CreateInput) (Order, string, error) {
	var dest Destination
	if in.ShippingMethod == "delivery" && in.Address != nil {
		dest = Destination{Region: in.Address.Region, ComunaCode: in.Address.ComunaCode}
	}
	q, err := s.setup(ctx, p.OrgID, in.Items, in.ShippingMethod, dest)
	if err != nil {
		return Order{}, "", err
	}
	if err := s.checkInvoice(ctx, p.OrgID, in.Invoice); err != nil {
		return Order{}, "", err
	}
	// Sin cupón se valida el carrito primero: un carrito inválido gana sobre el cupón.
	result, err := q.compute(nil)
	if err != nil {
		return Order{}, "", err
	}

	var (
		tx *sql.Tx
		cp *coupon.Coupon
	)
	if in.Coupon != nil {
		if tx, err = s.repo.begin(ctx); err != nil {
			return Order{}, "", err
		}
		defer func() { _ = tx.Rollback() }()
		if cp, err = s.availableCoupon(ctx, tx, p, *in.Coupon); err != nil {
			return Order{}, "", err
		}
		if result, err = q.compute(toPricingCoupon(cp)); err != nil {
			return Order{}, "", err
		}
		if result.Coupon == nil || !result.Coupon.Applied {
			bad := &CouponError{Reason: pricing.ReasonInvalid}
			if result.Coupon != nil && result.Coupon.Reason == pricing.ReasonMinSubtotal {
				bad = &CouponError{Reason: pricing.ReasonMinSubtotal, MinSubtotal: result.Coupon.MinSubtotal}
			}
			return Order{}, "", bad
		}
	}

	priced := result.Lines
	totals := result.Totals
	if totals.Total != in.ExpectedTotal {
		return Order{}, "", &TotalChangedError{Lines: priced, Totals: totals, Coupon: result.Coupon}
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
	if cp != nil {
		o.CouponID, o.CouponCode = cp.ID, cp.Code
	}
	if in.ShippingMethod == "delivery" {
		o.Address = in.Address
		o.ShippingWeightGrams = result.WeightGrams
		o.ShippingZoneName = result.ZoneName
	}
	o.Invoice = in.Invoice

	if tx == nil {
		if tx, err = s.repo.begin(ctx); err != nil {
			return Order{}, "", err
		}
		defer func() { _ = tx.Rollback() }()
	}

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

// checkInvoice rechaza los datos de factura si la tienda no la ofrece. Lee la
// tienda solo cuando el pedido trae `invoice`; los totales no dependen de él.
func (s *Service) checkInvoice(ctx context.Context, orgID string, inv *Invoice) error {
	if inv == nil {
		return nil
	}
	st, err := s.stores.Get(ctx, orgID)
	if err != nil {
		return err
	}
	if !st.InvoiceEnabled {
		return &ValidationError{Fields: map[string]string{"invoice": invoiceNotOffered}}
	}
	return nil
}

// CouponUsage cuenta, por cupón y por modo, los pedidos pagados o pendientes y
// sin vencer. Lo usa la lista de cupones del panel.
func (s *Service) CouponUsage(ctx context.Context, orgID string, ids []string, now time.Time) (map[string]coupon.Usage, error) {
	return s.repo.couponUsage(ctx, orgID, ids, now)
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
