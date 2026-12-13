package shipping

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type PostgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) *PostgresRepository { return &PostgresRepository{db: db} }

// querier lo cumplen *sql.DB y *sql.Tx.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (r *PostgresRepository) begin(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *PostgresRepository) countZones(ctx context.Context, tx *sql.Tx, orgID string) (int, error) {
	var n int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM shipping_zones WHERE org_id = $1`, orgID).Scan(&n)
	return n, err
}

func (r *PostgresRepository) insertZone(ctx context.Context, tx *sql.Tx, z Zone) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO shipping_zones (id, org_id, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)`, z.ID, z.OrgID, z.Name, z.CreatedAt.UTC(), z.UpdatedAt.UTC())
	if err != nil {
		return mapUnique(err)
	}
	return insertChildren(ctx, tx, z)
}

func (r *PostgresRepository) replaceZone(ctx context.Context, tx *sql.Tx, z Zone) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE shipping_zones SET name = $3, updated_at = $4
		WHERE id = $1 AND org_id = $2`, z.ID, z.OrgID, z.Name, z.UpdatedAt.UTC())
	if err != nil {
		return mapUnique(err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM shipping_zone_areas WHERE org_id = $1 AND zone_id = $2`, z.OrgID, z.ID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM shipping_zone_rates WHERE org_id = $1 AND zone_id = $2`, z.OrgID, z.ID); err != nil {
		return err
	}
	return insertChildren(ctx, tx, z)
}

func insertChildren(ctx context.Context, tx *sql.Tx, z Zone) error {
	for _, a := range z.Areas {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO shipping_zone_areas (org_id, zone_id, region, comuna_code)
			VALUES ($1, $2, $3, $4)`, z.OrgID, z.ID, a.Region, a.ComunaCode); err != nil {
			return mapUnique(err)
		}
	}
	for _, rt := range z.Rates {
		var max any
		if rt.MaxWeightGrams != nil {
			max = *rt.MaxWeightGrams
		}
		id := rt.ID
		if id == "" {
			id = uuid.NewString()
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO shipping_zone_rates (id, org_id, zone_id, max_weight_grams, price)
			VALUES ($1, $2, $3, $4, $5)`, id, z.OrgID, z.ID, max, rt.Price); err != nil {
			return err
		}
	}
	return nil
}

// mapUnique traduce una violación de unicidad: el nombre de la zona o el área.
func mapUnique(err error) error {
	if err == nil || !strings.Contains(err.Error(), "23505") {
		return err
	}
	if strings.Contains(err.Error(), "shipping_zone_areas") {
		return ErrAreaTaken
	}
	return ErrDuplicateName
}

func (r *PostgresRepository) deleteZone(ctx context.Context, tx *sql.Tx, orgID, id string) error {
	res, err := tx.ExecContext(ctx, `DELETE FROM shipping_zones WHERE id = $1 AND org_id = $2`, id, orgID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) areaConflicts(ctx context.Context, tx *sql.Tx, orgID, exceptID string, wanted []Area) ([]AreaConflict, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT a.region, a.comuna_code, z.name
		FROM shipping_zone_areas a
		JOIN shipping_zones z ON z.id = a.zone_id AND z.org_id = a.org_id
		WHERE a.org_id = $1 AND a.zone_id <> $2
		ORDER BY a.region, a.comuna_code`, orgID, exceptID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	want := make(map[Area]bool, len(wanted))
	for _, a := range wanted {
		want[a] = true
	}
	var out []AreaConflict
	for rows.Next() {
		var c AreaConflict
		if err := rows.Scan(&c.Area.Region, &c.Area.ComunaCode, &c.ZoneName); err != nil {
			return nil, err
		}
		if want[c.Area] {
			out = append(out, c)
		}
	}
	return out, rows.Err()
}

func (r *PostgresRepository) getZone(ctx context.Context, q querier, orgID, id string) (Zone, error) {
	var z Zone
	err := q.QueryRowContext(ctx, `
		SELECT id, org_id, name, created_at, updated_at FROM shipping_zones
		WHERE id = $1 AND org_id = $2`, id, orgID).Scan(&z.ID, &z.OrgID, &z.Name, &z.CreatedAt, &z.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Zone{}, ErrNotFound
	}
	if err != nil {
		return Zone{}, err
	}
	z.CreatedAt, z.UpdatedAt = z.CreatedAt.UTC(), z.UpdatedAt.UTC()
	if z.Areas, err = loadAreas(ctx, q, orgID, id); err != nil {
		return Zone{}, err
	}
	if z.Rates, err = loadRates(ctx, q, orgID, id); err != nil {
		return Zone{}, err
	}
	return z, nil
}

func (r *PostgresRepository) get(ctx context.Context, orgID, id string) (Zone, error) {
	return r.getZone(ctx, r.db, orgID, id)
}

func loadAreas(ctx context.Context, q querier, orgID, zoneID string) ([]Area, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT region, comuna_code FROM shipping_zone_areas
		WHERE org_id = $1 AND zone_id = $2 ORDER BY region, comuna_code`, orgID, zoneID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Area{}
	for rows.Next() {
		var a Area
		if err := rows.Scan(&a.Region, &a.ComunaCode); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// loadRates devuelve las tarifas por límite ascendente y la sin límite al final.
func loadRates(ctx context.Context, q querier, orgID, zoneID string) ([]Rate, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT id, max_weight_grams, price FROM shipping_zone_rates
		WHERE org_id = $1 AND zone_id = $2
		ORDER BY max_weight_grams ASC NULLS LAST`, orgID, zoneID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Rate{}
	for rows.Next() {
		var (
			rt  Rate
			max sql.NullInt64
		)
		if err := rows.Scan(&rt.ID, &max, &rt.Price); err != nil {
			return nil, err
		}
		if max.Valid {
			v := max.Int64
			rt.MaxWeightGrams = &v
		}
		out = append(out, rt)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) listZones(ctx context.Context, orgID string) ([]Zone, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id FROM shipping_zones WHERE org_id = $1 ORDER BY lower(name), id LIMIT $2`, orgID, MaxZones)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()
	out := make([]Zone, 0, len(ids))
	for _, id := range ids {
		z, err := r.getZone(ctx, r.db, orgID, id)
		if err != nil {
			return nil, err
		}
		out = append(out, z)
	}
	return out, nil
}

func (r *PostgresRepository) resolve(ctx context.Context, orgID, region, comunaCode string) (Zone, bool, error) {
	var zoneID string
	err := r.db.QueryRowContext(ctx, `
		SELECT zone_id FROM shipping_zone_areas
		WHERE org_id = $1 AND region = $2 AND (comuna_code = $3 OR comuna_code = '')
		ORDER BY (comuna_code = '') ASC
		LIMIT 1`, orgID, region, comunaCode).Scan(&zoneID)
	if errors.Is(err, sql.ErrNoRows) {
		return Zone{}, false, nil
	}
	if err != nil {
		return Zone{}, false, err
	}
	z, err := r.getZone(ctx, r.db, orgID, zoneID)
	if err != nil {
		return Zone{}, false, err
	}
	return z, true, nil
}
