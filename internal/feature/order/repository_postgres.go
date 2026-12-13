package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/google/uuid"
)

type PostgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) begin(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *PostgresRepository) nextNumber(ctx context.Context, tx *sql.Tx, orgID string, livemode bool) (int64, error) {
	var n int64
	err := tx.QueryRowContext(ctx, `
		INSERT INTO order_counters (org_id, livemode, last_number) VALUES ($1, $2, 1)
		ON CONFLICT (org_id, livemode) DO UPDATE SET last_number = order_counters.last_number + 1
		RETURNING last_number`, orgID, livemode).Scan(&n)
	return n, err
}

func (r *PostgresRepository) insert(ctx context.Context, tx *sql.Tx, o Order, tokenHash string) error {
	addr, err := marshalAddress(o.Address)
	if err != nil {
		return err
	}
	invoice, err := marshalInvoice(o.Invoice)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO orders (
			id, org_id, livemode, number, token_hash, status, currency,
			subtotal, discount_total, shipping_total, total, tax_included,
			customer_email, customer_name, customer_phone, customer_rut,
			shipping_method, shipping_address, origin_host,
			created_at, updated_at, expires_at, paid_at, needs_review, review_reason,
			coupon_id, coupon_code, shipping_weight_grams, shipping_zone_name, invoice
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,
			$8,$9,$10,$11,$12,
			$13,$14,$15,$16,
			$17,$18,$19,
			$20,$21,$22,$23,$24,$25,
			$26,$27,$28,$29,$30
		)`,
		o.ID, o.OrgID, o.Livemode, o.Number, tokenHash, o.Status, o.Currency,
		int64(o.Totals.Subtotal), int64(o.Totals.DiscountTotal), int64(o.Totals.ShippingTotal), int64(o.Totals.Total), int64(o.Totals.TaxIncluded),
		o.Customer.Email, o.Customer.Name, o.Customer.Phone, o.Customer.RUT,
		o.ShippingMethod, addr, o.OriginHost,
		o.CreatedAt.UTC(), o.UpdatedAt.UTC(), o.ExpiresAt.UTC(), nil, o.NeedsReview, o.ReviewReason,
		nullString(o.CouponID), o.CouponCode, o.ShippingWeightGrams, o.ShippingZoneName, invoice,
	)
	return err
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// usesCondition es la definición de «uso» del diseño: pagado, o pendiente y sin vencer.
func usesCondition(nowParam int) string {
	return fmt.Sprintf(`(status = 'paid' OR (status = 'pending_payment' AND expires_at > $%d))`, nowParam)
}

func (r *PostgresRepository) countCouponUses(ctx context.Context, tx *sql.Tx, orgID, couponID string, livemode bool, now time.Time) (int, error) {
	q := `SELECT count(*) FROM orders
		WHERE org_id = $1 AND coupon_id = $2 AND livemode = $3 AND ` + usesCondition(4)
	var n int
	var row *sql.Row
	if tx != nil {
		row = tx.QueryRowContext(ctx, q, orgID, couponID, livemode, now.UTC())
	} else {
		row = r.db.QueryRowContext(ctx, q, orgID, couponID, livemode, now.UTC())
	}
	err := row.Scan(&n)
	return n, err
}

func (r *PostgresRepository) couponUsage(ctx context.Context, orgID string, ids []string, now time.Time) (map[string]coupon.Usage, error) {
	out := make(map[string]coupon.Usage, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT coupon_id, livemode, count(*) FROM orders
		WHERE org_id = $1 AND coupon_id = ANY($2) AND `+usesCondition(3)+`
		GROUP BY coupon_id, livemode`, orgID, ids, now.UTC())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			id   string
			live bool
			n    int
		)
		if err := rows.Scan(&id, &live, &n); err != nil {
			return nil, err
		}
		u := out[id]
		if live {
			u.Live = n
		} else {
			u.Test = n
		}
		out[id] = u
	}
	return out, rows.Err()
}

func (r *PostgresRepository) insertItems(ctx context.Context, tx *sql.Tx, orgID, orderID string, items []pricing.PricedLine) error {
	for i, ln := range items {
		opts, err := marshalChosen(ln.Options)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO order_items (
				id, org_id, order_id, position, product_id, name, unit_price, quantity, total, url, image_url, options
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12::jsonb)`,
			uuid.NewString(), orgID, orderID, i, ln.ProductID, ln.Name, int64(ln.UnitPrice), ln.Quantity, int64(ln.Total), ln.URL, ln.ImageURL, string(opts),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) getByHash(ctx context.Context, orgID string, livemode bool, hash string) (Order, error) {
	row := r.db.QueryRowContext(ctx, selectOrder+` WHERE token_hash = $1 AND org_id = $2 AND livemode = $3`, hash, orgID, livemode)
	return r.scanOne(ctx, row)
}

// getByHashAny no filtra por org_id: el hash es de un secreto de 256 bits, único en toda la tabla.
func (r *PostgresRepository) getByHashAny(ctx context.Context, hash string) (Order, error) {
	row := r.db.QueryRowContext(ctx, selectOrder+` WHERE token_hash = $1`, hash)
	return r.scanOne(ctx, row)
}

func (r *PostgresRepository) getByID(ctx context.Context, orgID, id string) (Order, error) {
	row := r.db.QueryRowContext(ctx, selectOrder+` WHERE id = $1 AND org_id = $2`, id, orgID)
	return r.scanOne(ctx, row)
}

func (r *PostgresRepository) getForUpdate(ctx context.Context, tx *sql.Tx, orgID, id string) (Order, error) {
	row := tx.QueryRowContext(ctx, selectOrder+` WHERE id = $1 AND org_id = $2 FOR UPDATE`, id, orgID)
	o, err := scanOrder(row)
	if err != nil {
		return Order{}, err
	}
	return o, nil
}

func (r *PostgresRepository) markPaid(ctx context.Context, tx *sql.Tx, orgID, id string, paidAt time.Time) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE orders SET status = 'paid', paid_at = $3, updated_at = $3
		WHERE id = $1 AND org_id = $2 AND status IN ('pending_payment', 'expired')`,
		id, orgID, paidAt.UTC())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotPayable
	}
	return nil
}

func (r *PostgresRepository) flagForReview(ctx context.Context, tx *sql.Tx, orgID, id, reason string, now time.Time) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE orders SET needs_review = TRUE, review_reason = $3, updated_at = $4
		WHERE id = $1 AND org_id = $2`,
		id, orgID, reason, now.UTC())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) cancel(ctx context.Context, tx *sql.Tx, orgID, id, reason string, cancelledAt time.Time) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE orders SET status = 'cancelled', cancelled_at = $3, cancel_reason = $4, updated_at = $3
		WHERE id = $1 AND org_id = $2`,
		id, orgID, cancelledAt.UTC(), reason)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) fulfill(ctx context.Context, tx *sql.Tx, orgID, id string, fulfilledAt time.Time, carrier, number, url string) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE orders SET fulfillment_status = 'fulfilled', fulfilled_at = $3,
			tracking_carrier = $4, tracking_number = $5, tracking_url = $6, updated_at = $3
		WHERE id = $1 AND org_id = $2`,
		id, orgID, fulfilledAt.UTC(), carrier, number, url)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) updateTracking(ctx context.Context, tx *sql.Tx, orgID, id, carrier, number, url string, now time.Time) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE orders SET tracking_carrier = $3, tracking_number = $4, tracking_url = $5, updated_at = $6
		WHERE id = $1 AND org_id = $2`,
		id, orgID, carrier, number, url, now.UTC())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	return nil
}

// expireDue no filtra por org_id: es mantenimiento de todo el sistema y no devuelve datos de ninguna tienda.
func (r *PostgresRepository) expireDue(ctx context.Context, now time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE orders SET status = 'expired', updated_at = $1
		WHERE status = 'pending_payment' AND expires_at <= $1
		  AND NOT EXISTS (
		    SELECT 1 FROM payments p
		    WHERE p.order_id = orders.id AND p.status IN ('created', 'pending')
		  )`, now.UTC())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *PostgresRepository) list(ctx context.Context, orgID string, f ListFilter) ([]ListRow, int, error) {
	where := "org_id = $1 AND livemode = $2"
	args := []any{orgID, f.Livemode}
	if f.Status != "" {
		args = append(args, f.Status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if f.Fulfillment != "" {
		args = append(args, f.Fulfillment)
		where += fmt.Sprintf(" AND status = 'paid' AND fulfillment_status = $%d", len(args))
	}
	if f.NeedsReview {
		where += " AND needs_review"
	}
	if f.Invoice {
		where += " AND invoice IS NOT NULL"
	}
	if f.Query != "" {
		if allDigits(f.Query) {
			n, err := strconv.ParseInt(f.Query, 10, 64)
			if err != nil {
				return []ListRow{}, 0, nil
			}
			args = append(args, n)
			where += fmt.Sprintf(" AND number = $%d", len(args))
		} else {
			args = append(args, "%"+escapeLike(f.Query)+"%")
			n := len(args)
			where += fmt.Sprintf(" AND (customer_email ILIKE $%d ESCAPE '\\' OR customer_name ILIKE $%d ESCAPE '\\')", n, n)
		}
	}

	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM orders WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := len(args) + 1
	offset := len(args) + 2
	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	query := fmt.Sprintf(`
		SELECT id, number, status, total, customer_name, customer_email, needs_review, created_at,
			fulfillment_status, shipping_method, invoice IS NOT NULL
		FROM orders
		WHERE %s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d`, where, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]ListRow, 0)
	for rows.Next() {
		var (
			row   ListRow
			minor int64
		)
		if err := rows.Scan(
			&row.ID, &row.Number, &row.Status, &minor, &row.CustomerName, &row.CustomerEmail, &row.NeedsReview, &row.CreatedAt,
			&row.FulfillmentStatus, &row.ShippingMethod, &row.HasInvoice,
		); err != nil {
			return nil, 0, err
		}
		row.Total = amount.Minor(minor)
		row.CreatedAt = row.CreatedAt.UTC()
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

const selectOrder = `
	SELECT id, org_id, livemode, number, status, currency,
		subtotal, discount_total, shipping_total, total, tax_included,
		customer_email, customer_name, customer_phone, customer_rut,
		shipping_method, shipping_address, origin_host,
		created_at, updated_at, expires_at, paid_at, needs_review, review_reason,
		fulfillment_status, fulfilled_at, tracking_carrier, tracking_number, tracking_url,
		cancelled_at, cancel_reason, coupon_id, coupon_code,
		shipping_weight_grams, shipping_zone_name, invoice
	FROM orders`

type rowScanner interface{ Scan(dest ...any) error }

func (r *PostgresRepository) scanOne(ctx context.Context, row rowScanner) (Order, error) {
	o, err := scanOrder(row)
	if err != nil {
		return Order{}, err
	}
	items, err := r.loadItems(ctx, o.OrgID, o.ID)
	if err != nil {
		return Order{}, err
	}
	o.Items = items
	return o, nil
}

func scanOrder(row rowScanner) (Order, error) {
	var (
		o         Order
		sub       int64
		discount  int64
		ship      int64
		total     int64
		tax       int64
		addr      []byte
		paid      sql.NullTime
		fulfilled sql.NullTime
		cancelled sql.NullTime
		couponID  sql.NullString
		invoice   []byte
	)
	err := row.Scan(
		&o.ID, &o.OrgID, &o.Livemode, &o.Number, &o.Status, &o.Currency,
		&sub, &discount, &ship, &total, &tax,
		&o.Customer.Email, &o.Customer.Name, &o.Customer.Phone, &o.Customer.RUT,
		&o.ShippingMethod, &addr, &o.OriginHost,
		&o.CreatedAt, &o.UpdatedAt, &o.ExpiresAt, &paid, &o.NeedsReview, &o.ReviewReason,
		&o.FulfillmentStatus, &fulfilled, &o.TrackingCarrier, &o.TrackingNumber, &o.TrackingURL,
		&cancelled, &o.CancelReason, &couponID, &o.CouponCode,
		&o.ShippingWeightGrams, &o.ShippingZoneName, &invoice,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, err
	}
	o.CouponID = couponID.String
	o.Totals = pricing.Totals{
		Subtotal: amount.Minor(sub), DiscountTotal: amount.Minor(discount),
		ShippingTotal: amount.Minor(ship), Total: amount.Minor(total), TaxIncluded: amount.Minor(tax),
	}
	o.CreatedAt = o.CreatedAt.UTC()
	o.UpdatedAt = o.UpdatedAt.UTC()
	o.ExpiresAt = o.ExpiresAt.UTC()
	if paid.Valid {
		t := paid.Time.UTC()
		o.PaidAt = &t
	}
	if fulfilled.Valid {
		t := fulfilled.Time.UTC()
		o.FulfilledAt = &t
	}
	if cancelled.Valid {
		t := cancelled.Time.UTC()
		o.CancelledAt = &t
	}
	if len(addr) > 0 {
		var a Address
		if err := json.Unmarshal(addr, &a); err != nil {
			return Order{}, err
		}
		o.Address = &a
	}
	if len(invoice) > 0 {
		var inv Invoice
		if err := json.Unmarshal(invoice, &inv); err != nil {
			return Order{}, err
		}
		o.Invoice = &inv
	}
	return o, nil
}

type itemQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (r *PostgresRepository) loadItems(ctx context.Context, orgID, orderID string) ([]pricing.PricedLine, error) {
	return queryItems(ctx, r.db, orgID, orderID)
}

func queryItems(ctx context.Context, q itemQueryer, orgID, orderID string) ([]pricing.PricedLine, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT product_id, name, unit_price, quantity, total, url, image_url, options
		FROM order_items WHERE org_id = $1 AND order_id = $2 ORDER BY position`, orgID, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []pricing.PricedLine
	for rows.Next() {
		var (
			ln    pricing.PricedLine
			price int64
			total int64
			opts  []byte
		)
		if err := rows.Scan(&ln.ProductID, &ln.Name, &price, &ln.Quantity, &total, &ln.URL, &ln.ImageURL, &opts); err != nil {
			return nil, err
		}
		chosen, err := unmarshalChosen(opts)
		if err != nil {
			return nil, err
		}
		ln.Options = chosen
		ln.UnitPrice = amount.Minor(price)
		ln.Total = amount.Minor(total)
		out = append(out, ln)
	}
	return out, rows.Err()
}

type addressJSON struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	Comuna     string `json:"comuna"`
	ComunaCode string `json:"comuna_code"`
	Region     string `json:"region"`
}

func marshalAddress(a *Address) ([]byte, error) {
	if a == nil {
		return nil, nil
	}
	return json.Marshal(addressJSON{Line1: a.Line1, Line2: a.Line2, Comuna: a.Comuna, ComunaCode: a.ComunaCode, Region: a.Region})
}

// marshalInvoice devuelve nil (NULL en la base) cuando el pedido no pidió factura.
func marshalInvoice(inv *Invoice) ([]byte, error) {
	if inv == nil {
		return nil, nil
	}
	return json.Marshal(inv)
}

// chosenJSON es la forma guardada de una opción elegida en order_items.options.
type chosenJSON struct {
	Name       string `json:"name"`
	Value      string `json:"value"`
	PriceDelta int64  `json:"price_delta"`
}

func marshalChosen(in []pricing.ChosenOption) ([]byte, error) {
	out := make([]chosenJSON, len(in))
	for i, o := range in {
		out[i] = chosenJSON{Name: o.Name, Value: o.Value, PriceDelta: o.PriceDelta}
	}
	return json.Marshal(out)
}

func unmarshalChosen(raw []byte) ([]pricing.ChosenOption, error) {
	var in []chosenJSON
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	out := make([]pricing.ChosenOption, len(in))
	for i, o := range in {
		out[i] = pricing.ChosenOption{Name: o.Name, Value: o.Value, PriceDelta: o.PriceDelta}
	}
	return out, nil
}
