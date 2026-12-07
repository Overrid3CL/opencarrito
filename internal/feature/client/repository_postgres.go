package client

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/listsort"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

// listSortSpec es la lista blanca de columnas ordenables del listado de
// clientes. Las claves son las que acepta `?sort=` y coinciden con las de las
// cabeceras de web/pages/Clients/Index.tsx; las expresiones nunca llevan datos
// del usuario. El WHERE por organización es independiente del orden.
var listSortSpec = listsort.Spec{
	Columns: map[string]listsort.Column{
		"name":     {Expr: "LOWER(c.name)"},
		"type":     {Expr: "c.client_type"},
		"contact":  {Expr: "LOWER(COALESCE(NULLIF(c.primary_contact_email, ''), c.primary_contact_phone, ''))"},
		"activity": {Expr: "c.updated_at"},
	},
	Default:  "c.updated_at DESC, c.id",
	Tiebreak: "c.id",
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func orgWhere(sc scope.Scope) (string, []any) {
	return ` WHERE org_id = $1`, []any{sc.OrgID}
}

func (r *PostgresRepository) List(ctx context.Context, sc scope.Scope, f Filter) ([]ListItem, int, error) {
	pageSize := f.PageSize
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	page := f.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * pageSize

	where, args := buildListWhere(sc, f)
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM clients c`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	li := len(args) + 1
	oi := len(args) + 2
	listSQL := `SELECT c.id, c.org_id, c.client_type, c.name, c.legal_name, c.tax_id,
		c.primary_address, c.internal_notes, COALESCE(c.source_id,''), c.status,
		c.primary_contact_name, c.primary_contact_phone, c.primary_contact_email, c.primary_contact_role,
		c.custom_data, c.created_by, c.created_at, c.updated_at,
		(SELECT COUNT(1) FROM client_locations cl WHERE cl.client_id = c.id) AS location_count,
		0 AS open_work_count,
		0::bigint AS pending_balance,
		c.updated_at AS last_activity_at
		FROM clients c` + where + listSortSpec.Clause(f.Sort, f.SortDir) + ` LIMIT $` + strconv.Itoa(li) +
		` OFFSET $` + strconv.Itoa(oi)
	listArgs := append(append([]any{}, args...), pageSize, offset)

	rows, err := r.db.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []ListItem
	for rows.Next() {
		item, err := scanListItem(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if items == nil {
		items = []ListItem{}
	}
	return items, total, rows.Err()
}

func buildListWhere(sc scope.Scope, f Filter) (string, []any) {
	where, args := orgWhere(sc)
	n := len(args)
	if f.Type != "" {
		n++
		where += ` AND c.client_type = $` + strconv.Itoa(n)
		args = append(args, f.Type)
	}
	where += ` AND c.status = 'active'`
	q := strings.TrimSpace(f.Query)
	if q != "" {
		pattern := "%" + escapeLike(q) + "%"
		n++
		args = append(args, pattern)
		p := `$` + strconv.Itoa(n)
		// ILIKE instead of lower(col) LIKE lower(): wrapping the column in
		// lower() prevents the planner from using the trigram indexes on the raw
		// columns (PERS-07). ILIKE matches the same rows and is index-usable.
		where += ` AND (
			c.name ILIKE ` + p + ` ESCAPE '\'
			OR c.tax_id ILIKE ` + p + ` ESCAPE '\'
			OR c.primary_contact_name ILIKE ` + p + ` ESCAPE '\'
			OR c.primary_contact_email ILIKE ` + p + ` ESCAPE '\'
			OR c.primary_contact_phone ILIKE ` + p + ` ESCAPE '\'
			OR EXISTS (
				SELECT 1 FROM client_contacts cc
				WHERE cc.client_id = c.id AND (
					cc.name ILIKE ` + p + ` ESCAPE '\'
					OR cc.email ILIKE ` + p + ` ESCAPE '\'
					OR cc.phone ILIKE ` + p + ` ESCAPE '\'
				)
			)
		)`
	}
	return where, args
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func (r *PostgresRepository) GetDetail(ctx context.Context, sc scope.Scope, id string) (ClientDetail, error) {
	where, args := orgWhere(sc)
	args = append(args, id)
	row := r.db.QueryRowContext(ctx,
		`SELECT id, org_id, client_type, name, legal_name, tax_id, primary_address, internal_notes,
		 COALESCE(source_id,''), status, primary_contact_name, primary_contact_phone, primary_contact_email,
		 primary_contact_role, primary_contact_is_billing, custom_data, created_by, created_at, updated_at
		 FROM clients`+where+` AND id = $2`, args...)
	c, err := scanClient(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ClientDetail{}, ErrNotFound
	}
	if err != nil {
		return ClientDetail{}, err
	}
	locs, err := r.listLocations(ctx, sc, id)
	if err != nil {
		return ClientDetail{}, err
	}
	contacts, err := r.listContacts(ctx, sc, id)
	if err != nil {
		return ClientDetail{}, err
	}
	return ClientDetail{Client: c, Locations: locs, Contacts: contacts}, nil
}

func (r *PostgresRepository) listLocations(ctx context.Context, sc scope.Scope, clientID string) ([]Location, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, client_id, org_id, name, service_address, COALESCE(tax_rate_id,''),
		 billing_same_as_service, billing_address, access_notes, internal_notes, custom_data, created_at, updated_at
		 FROM client_locations WHERE org_id = $1 AND client_id = $2 ORDER BY name`,
		sc.OrgID, clientID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Location
	for rows.Next() {
		loc, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, loc)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) listContacts(ctx context.Context, sc scope.Scope, clientID string) ([]Contact, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, client_id, org_id, COALESCE(client_location_id,''), name, role, email, phone,
		 is_billing_contact, custom_data, created_at, updated_at
		 FROM client_contacts WHERE org_id = $1 AND client_id = $2 ORDER BY name`,
		sc.OrgID, clientID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Contact
	for rows.Next() {
		ct, err := scanContact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ct)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) ListLeadSources(ctx context.Context, sc scope.Scope) ([]LeadSource, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, org_id, label, sort_order, active FROM client_lead_sources
		 WHERE org_id = $1 AND active = 1 ORDER BY sort_order, label`,
		sc.OrgID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LeadSource
	for rows.Next() {
		var ls LeadSource
		var active int
		if err := rows.Scan(&ls.ID, &ls.OrgID, &ls.Label, &ls.SortOrder, &active); err != nil {
			return nil, err
		}
		ls.Active = active == 1
		out = append(out, ls)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) CreateBundle(ctx context.Context, sc scope.Scope, c Client, locations []Location, contacts []Contact) (ClientDetail, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientDetail{}, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	var src any
	if c.SourceID != "" {
		src = c.SourceID
	}
	if err := requireRefInOrg(ctx, tx, `client_lead_sources`, c.SourceID, sc.OrgID, ""); err != nil {
		return ClientDetail{}, err
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO clients (id, org_id, client_type, name, legal_name, tax_id, primary_address, internal_notes,
		 source_id, status, primary_contact_name, primary_contact_phone, primary_contact_email, primary_contact_role,
		 primary_contact_is_billing, custom_data, created_by, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$18)`,
		c.ID, sc.OrgID, c.ClientType, c.Name, c.LegalName, c.TaxID, c.PrimaryAddress, c.InternalNotes,
		src, c.Status, c.PrimaryContactName, c.PrimaryContactPhone, c.PrimaryContactEmail, c.PrimaryContactRole,
		boolToInt(c.PrimaryContactIsBilling), c.CustomData, sc.UserID, now,
	)
	if err != nil {
		return ClientDetail{}, fmt.Errorf("insert client: %w", err)
	}
	if err := insertLocationsTx(ctx, tx, sc, c.ID, locations, now); err != nil {
		return ClientDetail{}, err
	}
	if err := insertContactsTx(ctx, tx, sc, c.ID, contacts, now); err != nil {
		return ClientDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return ClientDetail{}, err
	}
	return r.GetDetail(ctx, sc, c.ID)
}

func (r *PostgresRepository) UpdateBundle(ctx context.Context, sc scope.Scope, c Client, locations []Location, contacts []Contact) (ClientDetail, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ClientDetail{}, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	var src any
	if c.SourceID != "" {
		src = c.SourceID
	}
	if err := requireRefInOrg(ctx, tx, `client_lead_sources`, c.SourceID, sc.OrgID, ""); err != nil {
		return ClientDetail{}, err
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE clients SET client_type=$3, name=$4, legal_name=$5, tax_id=$6, primary_address=$7, internal_notes=$8,
		 source_id=$9, primary_contact_name=$10, primary_contact_phone=$11, primary_contact_email=$12,
		 primary_contact_role=$13, primary_contact_is_billing=$14, custom_data=$15, updated_at=$16
		 WHERE org_id=$1 AND id=$2`,
		sc.OrgID, c.ID, c.ClientType, c.Name, c.LegalName, c.TaxID, c.PrimaryAddress, c.InternalNotes,
		src, c.PrimaryContactName, c.PrimaryContactPhone, c.PrimaryContactEmail, c.PrimaryContactRole,
		boolToInt(c.PrimaryContactIsBilling), c.CustomData, now,
	)
	if err != nil {
		return ClientDetail{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ClientDetail{}, ErrNotFound
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM client_locations WHERE org_id=$1 AND client_id=$2`, sc.OrgID, c.ID); err != nil {
		return ClientDetail{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM client_contacts WHERE org_id=$1 AND client_id=$2`, sc.OrgID, c.ID); err != nil {
		return ClientDetail{}, err
	}
	if err := insertLocationsTx(ctx, tx, sc, c.ID, locations, now); err != nil {
		return ClientDetail{}, err
	}
	if err := insertContactsTx(ctx, tx, sc, c.ID, contacts, now); err != nil {
		return ClientDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return ClientDetail{}, err
	}
	return r.GetDetail(ctx, sc, c.ID)
}

func insertLocationsTx(ctx context.Context, tx *sql.Tx, sc scope.Scope, clientID string, locations []Location, now time.Time) error {
	for _, loc := range locations {
		billing := 0
		if loc.BillingSameAsService {
			billing = 1
		}
		var tax any
		if loc.TaxRateID != "" {
			tax = loc.TaxRateID
		}
		if err := requireRefInOrg(ctx, tx, `tax_rates`, loc.TaxRateID, sc.OrgID, ""); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO client_locations (id, client_id, org_id, name, service_address, tax_rate_id,
			 billing_same_as_service, billing_address, access_notes, internal_notes, custom_data, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$12)`,
			loc.ID, clientID, sc.OrgID, loc.Name, loc.ServiceAddress, tax, billing,
			loc.BillingAddress, loc.AccessNotes, loc.InternalNotes, loc.CustomData, now,
		)
		if err != nil {
			return fmt.Errorf("insert location: %w", err)
		}
	}
	return nil
}

func insertContactsTx(ctx context.Context, tx *sql.Tx, sc scope.Scope, clientID string, contacts []Contact, now time.Time) error {
	for _, ct := range contacts {
		billing := 0
		if ct.IsBillingContact {
			billing = 1
		}
		var locID any
		if ct.ClientLocationID != "" {
			locID = ct.ClientLocationID
		}
		if err := requireRefInOrg(ctx, tx, `client_locations`, ct.ClientLocationID, sc.OrgID, clientID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO client_contacts (id, client_id, org_id, client_location_id, name, role, email, phone,
			 is_billing_contact, custom_data, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11)`,
			ct.ID, clientID, sc.OrgID, locID, ct.Name, ct.Role, ct.Email, ct.Phone, billing, ct.CustomData, now,
		)
		if err != nil {
			return fmt.Errorf("insert contact: %w", err)
		}
	}
	return nil
}

// requireRefInOrg verifica que una referencia enviada por el cliente (tax_rate_id,
// source_id, client_location_id) apunte a una fila de la organización activa. Las FK
// de la BD solo comprueban existencia global, no pertenencia al tenant, así que sin
// esta verificación un payload manipulado podría enlazar datos de otra organización.
// table es una constante interna (nunca input del usuario). Si clientID != "" la fila
// debe además pertenecer a ese cliente. Una referencia vacía es válida (columna NULL).
func requireRefInOrg(ctx context.Context, tx *sql.Tx, table, id, orgID, clientID string) error {
	if id == "" {
		return nil
	}
	q := `SELECT EXISTS (SELECT 1 FROM ` + table + ` WHERE id = $1 AND org_id = $2`
	args := []any{id, orgID}
	if clientID != "" {
		q += ` AND client_id = $3`
		args = append(args, clientID)
	}
	q += `)`
	var ok bool
	if err := tx.QueryRowContext(ctx, q, args...).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrInvalidReference
	}
	return nil
}

func (r *PostgresRepository) Archive(ctx context.Context, sc scope.Scope, id string) error {
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`UPDATE clients SET status=$3, updated_at=$4 WHERE org_id=$1 AND id=$2`,
		sc.OrgID, id, StatusArchived, now,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ExistsPrimaryEmail(ctx context.Context, sc scope.Scope, email, excludeClientID string) (bool, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return false, nil
	}
	var n int
	q := `SELECT COUNT(1) FROM clients WHERE org_id=$1 AND lower(primary_contact_email)=$2 AND status='active'`
	args := []any{sc.OrgID, email}
	if excludeClientID != "" {
		q += ` AND id <> $3`
		args = append(args, excludeClientID)
	}
	if err := r.db.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

type scannable interface {
	Scan(dest ...any) error
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func scanClient(row scannable) (Client, error) {
	var c Client
	var billing int
	if err := row.Scan(
		&c.ID, &c.OrgID, &c.ClientType, &c.Name, &c.LegalName, &c.TaxID, &c.PrimaryAddress, &c.InternalNotes,
		&c.SourceID, &c.Status, &c.PrimaryContactName, &c.PrimaryContactPhone, &c.PrimaryContactEmail,
		&c.PrimaryContactRole, &billing, &c.CustomData, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return Client{}, err
	}
	c.PrimaryContactIsBilling = billing == 1
	c.CreatedAt, c.UpdatedAt = c.CreatedAt.UTC(), c.UpdatedAt.UTC()
	return c, nil
}

func scanListItem(row scannable) (ListItem, error) {
	var item ListItem
	if err := row.Scan(
		&item.ID, &item.OrgID, &item.ClientType, &item.Name, &item.LegalName, &item.TaxID, &item.PrimaryAddress, &item.InternalNotes,
		&item.SourceID, &item.Status, &item.PrimaryContactName, &item.PrimaryContactPhone, &item.PrimaryContactEmail,
		&item.PrimaryContactRole, &item.CustomData, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt, &item.LocationCount,
		&item.OpenWorkCount, &item.PendingBalance, &item.LastActivityAt,
	); err != nil {
		return ListItem{}, err
	}
	item.CreatedAt, item.UpdatedAt, item.LastActivityAt = item.CreatedAt.UTC(), item.UpdatedAt.UTC(), item.LastActivityAt.UTC()
	return item, nil
}

func scanLocation(row scannable) (Location, error) {
	var loc Location
	var billing int
	if err := row.Scan(
		&loc.ID, &loc.ClientID, &loc.OrgID, &loc.Name, &loc.ServiceAddress, &loc.TaxRateID,
		&billing, &loc.BillingAddress, &loc.AccessNotes, &loc.InternalNotes, &loc.CustomData, &loc.CreatedAt, &loc.UpdatedAt,
	); err != nil {
		return Location{}, err
	}
	loc.BillingSameAsService = billing == 1
	loc.CreatedAt, loc.UpdatedAt = loc.CreatedAt.UTC(), loc.UpdatedAt.UTC()
	return loc, nil
}

func scanContact(row scannable) (Contact, error) {
	var ct Contact
	var billing int
	if err := row.Scan(
		&ct.ID, &ct.ClientID, &ct.OrgID, &ct.ClientLocationID, &ct.Name, &ct.Role, &ct.Email, &ct.Phone,
		&billing, &ct.CustomData, &ct.CreatedAt, &ct.UpdatedAt,
	); err != nil {
		return Contact{}, err
	}
	ct.IsBillingContact = billing == 1
	ct.CreatedAt, ct.UpdatedAt = ct.CreatedAt.UTC(), ct.UpdatedAt.UTC()
	return ct, nil
}

// EnsureLeadSources seeds default lead sources for an org if none exist.
func (r *PostgresRepository) EnsureLeadSources(ctx context.Context, orgID string) error {
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM client_lead_sources WHERE org_id=$1`, orgID).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	now := time.Now().UTC()
	labels := []string{"Referido", "Web", "WhatsApp"}
	for i, label := range labels {
		_, err := r.db.ExecContext(ctx,
			`INSERT INTO client_lead_sources (id, org_id, label, sort_order, active, created_at) VALUES ($1,$2,$3,$4,1,$5)`,
			uuid.NewString(), orgID, label, i, now,
		)
		if err != nil {
			return err
		}
	}
	return nil
}
