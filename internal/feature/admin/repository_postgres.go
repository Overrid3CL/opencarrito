package admin

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/listsort"
)

// orgSortSpec y userSortSpec son las listas blancas de columnas ordenables de
// los listados de plataforma. Las claves coinciden con las de las cabeceras de
// web/pages/Admin/*; las expresiones nunca llevan datos del usuario.
var orgSortSpec = listsort.Spec{
	Columns: map[string]listsort.Column{
		"name":    {Expr: "LOWER(o.name)"},
		"members": {Expr: "(SELECT COUNT(*) FROM organization_members m WHERE m.organization_id = o.id)"},
		"created": {Expr: "o.created_at"},
	},
	Default:  "o.created_at DESC, o.id",
	Tiebreak: "o.id",
}

var userSortSpec = listsort.Spec{
	Columns: map[string]listsort.Column{
		"email":    {Expr: "LOWER(u.email)"},
		"orgs":     {Expr: "(SELECT COUNT(*) FROM organization_members m WHERE m.user_id = u.id)"},
		"activity": {Expr: "(SELECT MAX(se.last_seen_at) FROM sessions se WHERE se.user_id = u.id)", NullsLast: true},
		"created":  {Expr: "u.created_at"},
	},
	Default:  "u.created_at DESC, u.id",
	Tiebreak: "u.id",
}

// PostgresRepository implements Repository. All queries are cross-tenant by
// design (see Repository). Listings are single queries with scalar subqueries
// evaluated per returned row, so there is no N+1 from the application side.
type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// likePattern builds a case-insensitive "contains" pattern for ILIKE, escaping
// the LIKE metacharacters so user input is matched literally.
func likePattern(q string) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return ""
	}
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(q) + "%"
}

const orgRowSelect = `
	SELECT o.id, o.name, o.slug,
	       (SELECT COUNT(*) FROM organization_members m WHERE m.organization_id = o.id),
	       o.created_at
	FROM organizations o`

func scanOrgRow(sc interface{ Scan(...any) error }) (OrgRow, error) {
	var o OrgRow
	if err := sc.Scan(&o.ID, &o.Name, &o.Slug, &o.MemberCount, &o.CreatedAt); err != nil {
		return OrgRow{}, err
	}
	o.CreatedAt = o.CreatedAt.UTC()
	return o, nil
}

const userRowSelect = `
	SELECT u.id, u.email, COALESCE(u.display_name, ''), COALESCE(u.role, 'user'),
	       u.email_verified_at IS NOT NULL,
	       u.locked_until,
	       (SELECT COUNT(*) FROM organization_members m WHERE m.user_id = u.id),
	       (SELECT MAX(se.last_seen_at) FROM sessions se WHERE se.user_id = u.id),
	       u.created_at
	FROM users u`

func scanUserRow(sc interface{ Scan(...any) error }) (UserRow, error) {
	var u UserRow
	var locked, last sql.NullTime
	if err := sc.Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role, &u.EmailVerified,
		&locked, &u.OrganizationCount, &last, &u.CreatedAt); err != nil {
		return UserRow{}, err
	}
	u.LockedUntil = utcPtr(locked)
	u.LastActivityAt = utcPtr(last)
	u.CreatedAt = u.CreatedAt.UTC()
	return u, nil
}

func utcPtr(nt sql.NullTime) *time.Time {
	t := database.NullTimePtr(nt)
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func (r *PostgresRepository) Overview(ctx context.Context, since time.Time, recent int) (Overview, error) {
	out := Overview{}
	now := time.Now().UTC()
	err := r.db.QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM organizations),
		       (SELECT COUNT(*) FROM users),
		       (SELECT COUNT(*) FROM users WHERE locked_until IS NOT NULL AND locked_until > $2),
		       (SELECT COUNT(*) FROM organizations WHERE created_at >= $1),
		       (SELECT COUNT(*) FROM users WHERE created_at >= $1)`,
		since.UTC(), now,
	).Scan(&out.Organizations, &out.Users, &out.LockedUsers, &out.NewOrganizations, &out.NewUsers)
	if err != nil {
		return Overview{}, fmt.Errorf("admin overview totals: %w", err)
	}

	if out.RecentOrganizations, err = r.queryOrgs(ctx, orgRowSelect+` ORDER BY o.created_at DESC, o.id LIMIT $1`, recent); err != nil {
		return Overview{}, err
	}
	if out.RecentUsers, err = r.queryUsers(ctx, userRowSelect+` ORDER BY u.created_at DESC, u.id LIMIT $1`, recent); err != nil {
		return Overview{}, err
	}
	return out, nil
}

func (r *PostgresRepository) queryOrgs(ctx context.Context, q string, args ...any) ([]OrgRow, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("admin orgs: %w", err)
	}
	defer rows.Close()
	out := []OrgRow{}
	for rows.Next() {
		o, err := scanOrgRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) queryUsers(ctx context.Context, q string, args ...any) ([]UserRow, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("admin users: %w", err)
	}
	defer rows.Close()
	out := []UserRow{}
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) ListOrganizations(ctx context.Context, f ListFilter) ([]OrgRow, int, error) {
	pat := likePattern(f.Query)
	where := ` WHERE ($1 = '' OR o.name ILIKE $1 OR o.slug ILIKE $1)`
	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM organizations o`+where,
		pat,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("admin count orgs: %w", err)
	}
	items, err := r.queryOrgs(ctx,
		orgRowSelect+where+orgSortSpec.Clause(f.Sort, f.SortDir)+` LIMIT $2 OFFSET $3`,
		pat, f.PageSize, f.offset())
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *PostgresRepository) ListUsers(ctx context.Context, f ListFilter) ([]UserRow, int, error) {
	pat := likePattern(f.Query)
	where := ` WHERE ($1 = '' OR u.email ILIKE $1 OR u.display_name ILIKE $1)`
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users u`+where, pat).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("admin count users: %w", err)
	}
	items, err := r.queryUsers(ctx,
		userRowSelect+where+userSortSpec.Clause(f.Sort, f.SortDir)+` LIMIT $2 OFFSET $3`,
		pat, f.PageSize, f.offset())
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *PostgresRepository) GetOrganization(ctx context.Context, id string) (OrgDetail, error) {
	var d OrgDetail
	var modulesJSON string
	row := r.db.QueryRowContext(ctx, `
		SELECT o.id, o.name, o.slug,
		       (SELECT COUNT(*) FROM organization_members m WHERE m.organization_id = o.id),
		       o.created_at,
		       COALESCE(o.legal_name, ''), COALESCE(cb.email, ''), COALESCE(o.enabled_modules::text, '[]')
		FROM organizations o
		LEFT JOIN users cb ON cb.id = o.created_by
		WHERE o.id = $1`, id)
	if err := row.Scan(&d.Org.ID, &d.Org.Name, &d.Org.Slug,
		&d.Org.MemberCount, &d.Org.CreatedAt, &d.LegalName, &d.CreatedByEmail, &modulesJSON); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OrgDetail{}, ErrNotFound
		}
		return OrgDetail{}, fmt.Errorf("admin get org: %w", err)
	}
	d.Org.CreatedAt = d.Org.CreatedAt.UTC()
	_ = json.Unmarshal([]byte(modulesJSON), &d.EnabledModules)
	if d.EnabledModules == nil {
		d.EnabledModules = []string{}
	}

	var err error
	if d.Members, err = r.orgMembers(ctx, id); err != nil {
		return OrgDetail{}, err
	}
	if d.PlatformActions, err = r.platformActions(ctx, id, platformActionsLimit); err != nil {
		return OrgDetail{}, err
	}
	return d, nil
}

// platformActionsLimit es cuántas acciones de operador recientes muestra la ficha.
const platformActionsLimit = 10

// platformActions lee las acciones de operador (audit_log, action 'platform.%')
// de UNA organización, de la más reciente a la más antigua.
func (r *PostgresRepository) platformActions(ctx context.Context, orgID string, limit int) ([]PlatformAction, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT action, actor_label, COALESCE(metadata->>'reason', ''), occurred_at
		FROM audit_log
		WHERE org_id = $1 AND action LIKE 'platform.%'
		ORDER BY occurred_at DESC, id DESC LIMIT $2`, orgID, limit)
	if err != nil {
		return nil, fmt.Errorf("admin platform actions: %w", err)
	}
	defer rows.Close()
	out := []PlatformAction{}
	for rows.Next() {
		var a PlatformAction
		if err := rows.Scan(&a.Action, &a.ActorEmail, &a.Reason, &a.OccurredAt); err != nil {
			return nil, err
		}
		a.OccurredAt = a.OccurredAt.UTC()
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) orgMembers(ctx context.Context, orgID string) ([]OrgMember, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT u.id, u.email, COALESCE(u.display_name, ''), m.role, m.created_at, COALESCE(u.role, 'user')
		FROM organization_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1
		ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, m.created_at, u.id`, orgID)
	if err != nil {
		return nil, fmt.Errorf("admin org members: %w", err)
	}
	defer rows.Close()
	out := []OrgMember{}
	for rows.Next() {
		var m OrgMember
		if err := rows.Scan(&m.UserID, &m.Email, &m.DisplayName, &m.Role, &m.JoinedAt, &m.PlatformRole); err != nil {
			return nil, err
		}
		m.JoinedAt = m.JoinedAt.UTC()
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) GetUser(ctx context.Context, id string) (UserBrief, error) {
	var u UserBrief
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, COALESCE(display_name, ''), COALESCE(role, 'user') FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return UserBrief{}, ErrNotFound
	}
	if err != nil {
		return UserBrief{}, fmt.Errorf("admin get user: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) IsPlatformAdmin(ctx context.Context, userID string) (bool, error) {
	var role string
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE(role, 'user') FROM users WHERE id = $1`, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return role == authctx.RoleAdmin, nil
}

func (r *PostgresRepository) UnlockUser(ctx context.Context, userID string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE users SET locked_until = NULL WHERE id = $1`, userID)
	if err != nil {
		return fmt.Errorf("admin unlock user: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
