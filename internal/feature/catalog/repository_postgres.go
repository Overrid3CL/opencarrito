package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/google/uuid"
)

const upsertBatch = 500

type PostgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) begin(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *PostgresRepository) loadAll(ctx context.Context, tx *sql.Tx, orgID string) (map[string]Product, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT product_id, name, price, url, image_url, description, max_quantity, archived_at, updated_at
		FROM catalog_products WHERE org_id = $1`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out[p.ID] = p
	}
	return out, rows.Err()
}

type rowScanner interface{ Scan(dest ...any) error }

func scanProduct(s rowScanner) (Product, error) {
	var (
		p        Product
		price    int64
		maxQ     sql.NullInt64
		archived sql.NullTime
	)
	if err := s.Scan(&p.ID, &p.Name, &price, &p.URL, &p.ImageURL, &p.Description, &maxQ, &archived, &p.UpdatedAt); err != nil {
		return Product{}, err
	}
	p.Price = amount.Minor(price)
	if maxQ.Valid {
		n := int(maxQ.Int64)
		p.MaxQuantity = &n
	}
	if archived.Valid {
		t := archived.Time.UTC()
		p.ArchivedAt = &t
	}
	p.UpdatedAt = p.UpdatedAt.UTC()
	return p, nil
}

func (r *PostgresRepository) upsert(ctx context.Context, tx *sql.Tx, orgID string, now time.Time, products []Product) error {
	for start := 0; start < len(products); start += upsertBatch {
		end := start + upsertBatch
		if end > len(products) {
			end = len(products)
		}
		if err := upsertChunk(ctx, tx, orgID, now, products[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func upsertChunk(ctx context.Context, tx *sql.Tx, orgID string, now time.Time, products []Product) error {
	var b strings.Builder
	args := make([]any, 0, len(products)*10)
	b.WriteString(`INSERT INTO catalog_products
		(org_id, product_id, name, price, currency, url, image_url, description, max_quantity, archived_at, created_at, updated_at)
		VALUES `)
	for i, p := range products {
		if i > 0 {
			b.WriteString(",")
		}
		n := len(args)
		fmt.Fprintf(&b, "($%d,$%d,$%d,$%d,'CLP',$%d,$%d,$%d,$%d,NULL,$%d,$%d)",
			n+1, n+2, n+3, n+4, n+5, n+6, n+7, n+8, n+9, n+10)
		var maxQ any
		if p.MaxQuantity != nil {
			maxQ = *p.MaxQuantity
		}
		args = append(args, orgID, p.ID, p.Name, int64(p.Price), p.URL, p.ImageURL, p.Description, maxQ, now, now)
	}
	b.WriteString(` ON CONFLICT (org_id, product_id) DO UPDATE SET
		name = EXCLUDED.name,
		price = EXCLUDED.price,
		url = EXCLUDED.url,
		image_url = EXCLUDED.image_url,
		description = EXCLUDED.description,
		max_quantity = EXCLUDED.max_quantity,
		archived_at = NULL,
		updated_at = EXCLUDED.updated_at`)
	_, err := tx.ExecContext(ctx, b.String(), args...)
	return err
}

func (r *PostgresRepository) archiveExcept(ctx context.Context, tx *sql.Tx, orgID string, now time.Time, ids []string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE catalog_products
		SET archived_at = $3, updated_at = $3
		WHERE org_id = $1 AND archived_at IS NULL AND product_id <> ALL($2)`,
		orgID, ids, now)
	return err
}

func (r *PostgresRepository) insertSync(ctx context.Context, tx *sql.Tx, orgID, apiKeyID string, now time.Time, result SyncResult) error {
	var key any
	if apiKeyID != "" {
		key = apiKeyID
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO catalog_syncs
			(id, org_id, api_key_id, created_count, updated_count, unchanged_count, archived_count, total_count, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		uuid.NewString(), orgID, key, result.Created, result.Updated, result.Unchanged, result.Archived, result.Total, now)
	return err
}

func (r *PostgresRepository) list(ctx context.Context, orgID string, includeArchived bool) ([]Product, error) {
	q := `SELECT product_id, name, price, url, image_url, description, max_quantity, archived_at, updated_at
		FROM catalog_products WHERE org_id = $1`
	if !includeArchived {
		q += ` AND archived_at IS NULL`
	}
	q += ` ORDER BY product_id`
	rows, err := r.db.QueryContext(ctx, q, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []Product{}
	}
	return out, rows.Err()
}

func (r *PostgresRepository) findActive(ctx context.Context, orgID string, ids []string) (map[string]Product, error) {
	out := map[string]Product{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT product_id, name, price, url, image_url, description, max_quantity, archived_at, updated_at
		FROM catalog_products
		WHERE org_id = $1 AND archived_at IS NULL AND product_id = ANY($2)`, orgID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out[p.ID] = p
	}
	return out, rows.Err()
}

func (r *PostgresRepository) search(ctx context.Context, orgID, q, status string, page, pageSize int) ([]Product, int, error) {
	where := `WHERE org_id = $1`
	args := []any{orgID}
	switch status {
	case "archived":
		where += ` AND archived_at IS NOT NULL`
	case "all":
	default:
		where += ` AND archived_at IS NULL`
	}
	if needle := likePattern(q); needle != "" {
		args = append(args, needle)
		n := len(args)
		where += fmt.Sprintf(` AND (name ILIKE $%d OR product_id ILIKE $%d)`, n, n)
	}
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM catalog_products `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, pageSize, (page-1)*pageSize)
	n := len(args)
	rows, err := r.db.QueryContext(ctx, `
		SELECT product_id, name, price, url, image_url, description, max_quantity, archived_at, updated_at
		FROM catalog_products `+where+fmt.Sprintf(` ORDER BY product_id LIMIT $%d OFFSET $%d`, n-1, n), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	if items == nil {
		items = []Product{}
	}
	return items, total, rows.Err()
}

func likePattern(q string) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return ""
	}
	q = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
	return "%" + q + "%"
}

func (r *PostgresRepository) lastSync(ctx context.Context, orgID string) (*SyncRecord, error) {
	var rec SyncRecord
	err := r.db.QueryRowContext(ctx, `
		SELECT created_count, updated_count, unchanged_count, archived_count, total_count, created_at
		FROM catalog_syncs WHERE org_id = $1 ORDER BY created_at DESC LIMIT 1`, orgID).Scan(
		&rec.Created, &rec.Updated, &rec.Unchanged, &rec.Archived, &rec.Total, &rec.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.CreatedAt = rec.CreatedAt.UTC()
	return &rec, nil
}
