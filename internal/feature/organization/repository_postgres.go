package organization

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

// ── Organizations ─────────────────────────────────────────────────────────────

func (r *postgresRepository) CreateOrg(ctx context.Context, id, name, slug, industryCode, createdBy string) (Organization, error) {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO organizations (id, name, slug, industry_code, created_by, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $6)`,
		id, name, slug, industryCode, createdBy, now,
	)
	if err != nil {
		return Organization{}, err
	}
	return r.GetOrgByID(ctx, id)
}

func (r *postgresRepository) GetOrgByID(ctx context.Context, id string) (Organization, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, name, COALESCE(legal_name,''), slug, COALESCE(logo_path,''), COALESCE(industry_code,'default'),
		        COALESCE(enabled_modules::text,'[]'), COALESCE(module_settings::text,'{}'), COALESCE(currency,'USD'),
		        created_by, created_at, updated_at,
		        COALESCE(trade_name,''), COALESCE(address_line1,''),
		        COALESCE(city,''), COALESCE(province,''), COALESCE(email,''), COALESCE(phone,'')
		 FROM organizations WHERE id = $1`, id)
	return scanOrg(row)
}

func (r *postgresRepository) GetOrgBySlug(ctx context.Context, slug string) (Organization, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, name, COALESCE(legal_name,''), slug, COALESCE(logo_path,''), COALESCE(industry_code,'default'),
		        COALESCE(enabled_modules::text,'[]'), COALESCE(module_settings::text,'{}'), COALESCE(currency,'USD'),
		        created_by, created_at, updated_at,
		        COALESCE(trade_name,''), COALESCE(address_line1,''),
		        COALESCE(city,''), COALESCE(province,''), COALESCE(email,''), COALESCE(phone,'')
		 FROM organizations WHERE slug = $1`, slug)
	return scanOrg(row)
}

func (r *postgresRepository) ListOrgsByUser(ctx context.Context, userID string) ([]Organization, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT o.id, o.name, COALESCE(o.legal_name,''), o.slug, COALESCE(o.logo_path,''), COALESCE(o.industry_code,'default'),
		        COALESCE(o.enabled_modules::text,'[]'), COALESCE(o.module_settings::text,'{}'), COALESCE(o.currency,'USD'),
		        o.created_by, o.created_at, o.updated_at,
		        COALESCE(o.trade_name,''), COALESCE(o.address_line1,''),
		        COALESCE(o.city,''), COALESCE(o.province,''), COALESCE(o.email,''), COALESCE(o.phone,'')
		 FROM organizations o
		 JOIN organization_members om ON om.organization_id = o.id
		 WHERE om.user_id = $1
		 ORDER BY o.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var orgs []Organization
	for rows.Next() {
		o, err := scanOrgRow(rows)
		if err != nil {
			return nil, err
		}
		orgs = append(orgs, o)
	}
	return orgs, rows.Err()
}

func (r *postgresRepository) UpdateOrg(ctx context.Context, id string, upd OrgUpdate, slug string) (Organization, error) {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE organizations
		 SET name=$2, legal_name=$3, slug=$4, trade_name=$5,
		     address_line1=$6, city=$7, province=$8, email=$9, phone=$10, updated_at=$11,
		     industry_code=COALESCE(NULLIF($12, ''), industry_code)
		 WHERE id=$1`,
		id, upd.Name, upd.LegalName, slug, upd.TradeName,
		upd.AddressLine1, upd.City, upd.Province, upd.Email, upd.Phone, now, upd.IndustryCode)
	if err != nil {
		return Organization{}, err
	}
	return r.GetOrgByID(ctx, id)
}

func (r *postgresRepository) UpdateEnabledModules(ctx context.Context, id string, modules []string) (Organization, error) {
	if modules == nil {
		modules = []string{}
	}
	raw, err := json.Marshal(modules)
	if err != nil {
		return Organization{}, err
	}
	now := time.Now().UTC()
	_, err = r.db.ExecContext(ctx,
		`UPDATE organizations SET enabled_modules = $2::jsonb, updated_at = $3 WHERE id = $1`,
		id, string(raw), now)
	if err != nil {
		return Organization{}, err
	}
	return r.GetOrgByID(ctx, id)
}

func (r *postgresRepository) UpdateModuleSettings(ctx context.Context, id string, settings modules.ModuleSettings) (Organization, error) {
	if settings == nil {
		settings = modules.ModuleSettings{}
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return Organization{}, err
	}
	now := time.Now().UTC()
	_, err = r.db.ExecContext(ctx,
		`UPDATE organizations SET module_settings = $2::jsonb, updated_at = $3 WHERE id = $1`,
		id, string(raw), now)
	if err != nil {
		return Organization{}, err
	}
	return r.GetOrgByID(ctx, id)
}

func (r *postgresRepository) DeleteOrg(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM organizations WHERE id = $1`, id)
	return err
}

// ── Members ───────────────────────────────────────────────────────────────────

func (r *postgresRepository) AddMember(ctx context.Context, id, orgID, userID, role string) (Member, error) {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO organization_members (id, organization_id, user_id, role, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (organization_id, user_id) DO NOTHING`,
		id, orgID, userID, role, now)
	if err != nil {
		return Member{}, err
	}
	return r.GetMember(ctx, orgID, userID)
}

func (r *postgresRepository) GetMember(ctx context.Context, orgID, userID string) (Member, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT om.id, om.organization_id, om.user_id,
		        COALESCE(u.email,''), COALESCE(u.display_name,''), om.role, COALESCE(om.role_id,''), om.created_at
		 FROM organization_members om
		 JOIN users u ON u.id = om.user_id
		 WHERE om.organization_id = $1 AND om.user_id = $2`,
		orgID, userID)
	return scanMember(row)
}

func (r *postgresRepository) ListMembers(ctx context.Context, orgID string) ([]Member, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT om.id, om.organization_id, om.user_id,
		        COALESCE(u.email,''), COALESCE(u.display_name,''), om.role, COALESCE(om.role_id,''), om.created_at
		 FROM organization_members om
		 JOIN users u ON u.id = om.user_id
		 WHERE om.organization_id = $1
		 ORDER BY om.created_at`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var members []Member
	for rows.Next() {
		m, err := scanMemberRow(rows)
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *postgresRepository) UpdateMemberRole(ctx context.Context, orgID, userID, role string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE organization_members SET role = $3 WHERE organization_id = $1 AND user_id = $2`,
		orgID, userID, role)
	return requireAffected(res, err)
}

func (r *postgresRepository) RemoveMember(ctx context.Context, orgID, userID string) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`,
		orgID, userID)
	return requireAffected(res, err)
}

// requireAffected traduce "0 filas afectadas" a ErrNotFound. Las mutaciones por id
// filtran por organización en el SQL; si el id pertenece a otro tenant la fila no
// coincide y se responde exactamente igual que si no existiera.
func requireAffected(res sql.Result, err error) error {
	if err != nil {
		return err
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

func (r *postgresRepository) CountOwners(ctx context.Context, orgID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM organization_members WHERE organization_id = $1 AND role = 'owner'`,
		orgID).Scan(&n)
	return n, err
}

// ── Invitations ───────────────────────────────────────────────────────────────

func (r *postgresRepository) CreateInvitation(ctx context.Context, id, orgID, email, role, invitedBy, tokenHash string, expiresAt time.Time) (Invitation, error) {
	now := time.Now().UTC()
	exp := expiresAt.UTC()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO organization_invitations
		 (id, organization_id, email, role, invited_by, token_hash, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, orgID, email, role, invitedBy, tokenHash, exp, now)
	if err != nil {
		return Invitation{}, err
	}
	return r.findInvitationByID(ctx, id)
}

func (r *postgresRepository) FindInvitationByToken(ctx context.Context, tokenHash string) (Invitation, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT i.id, i.organization_id, COALESCE(o.name,''), i.email, i.role, COALESCE(i.role_id,''),
		        i.invited_by, i.token_hash, i.expires_at, i.accepted_at, i.created_at
		 FROM organization_invitations i
		 JOIN organizations o ON o.id = i.organization_id
		 WHERE i.token_hash = $1`, tokenHash)
	return scanInvitation(row)
}

func (r *postgresRepository) ListPendingInvitations(ctx context.Context, orgID string) ([]Invitation, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT i.id, i.organization_id, COALESCE(o.name,''), i.email, i.role, COALESCE(i.role_id,''),
		        i.invited_by, i.token_hash, i.expires_at, i.accepted_at, i.created_at
		 FROM organization_invitations i
		 JOIN organizations o ON o.id = i.organization_id
		 WHERE i.organization_id = $1 AND i.accepted_at IS NULL AND i.expires_at > $2
		 ORDER BY i.created_at DESC`,
		orgID, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var invitations []Invitation
	for rows.Next() {
		inv, err := scanInvitationRow(rows)
		if err != nil {
			return nil, err
		}
		invitations = append(invitations, inv)
	}
	return invitations, rows.Err()
}

func (r *postgresRepository) AcceptInvitation(ctx context.Context, tokenHash string) (Invitation, error) {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE organization_invitations SET accepted_at = $2 WHERE token_hash = $1`,
		tokenHash, now)
	if err != nil {
		return Invitation{}, err
	}
	return r.FindInvitationByToken(ctx, tokenHash)
}

func (r *postgresRepository) RevokeInvitation(ctx context.Context, id, orgID string) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM organization_invitations WHERE id = $1 AND organization_id = $2`, id, orgID)
	return requireAffected(res, err)
}

func (r *postgresRepository) findInvitationByID(ctx context.Context, id string) (Invitation, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT i.id, i.organization_id, COALESCE(o.name,''), i.email, i.role, COALESCE(i.role_id,''),
		        i.invited_by, i.token_hash, i.expires_at, i.accepted_at, i.created_at
		 FROM organization_invitations i
		 JOIN organizations o ON o.id = i.organization_id
		 WHERE i.id = $1`, id)
	return scanInvitation(row)
}

// ── OrgResolver ───────────────────────────────────────────────────────────────

func (r *postgresRepository) ResolveMember(ctx context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	var m orgctx.OrgMember
	err := r.db.QueryRowContext(ctx,
		// role_id solo viaja para roles PERSONALIZADOS: los de sistema se resuelven
		// por su string base (permission.LegacySetForRole) sin consultar grants.
		`SELECT om.role, o.name, o.slug, COALESCE(o.industry_code, ''), COALESCE(r.id, '')
		 FROM organization_members om
		 JOIN organizations o ON o.id = om.organization_id
		 LEFT JOIN org_roles r ON r.id = om.role_id AND r.organization_id = om.organization_id AND NOT r.is_system
		 WHERE om.user_id = $1 AND om.organization_id = $2`,
		userID, orgID,
	).Scan(&m.Role, &m.OrgName, &m.OrgSlug, &m.IndustryCode, &m.RoleID)
	if err != nil {
		return orgctx.OrgMember{}, err
	}
	m.UserID = userID
	m.OrgID = orgID
	return m, nil
}

// ── Scan helpers ──────────────────────────────────────────────────────────────

type orgScanner interface {
	Scan(dest ...any) error
}

func scanOrg(s orgScanner) (Organization, error) {
	var o Organization
	var modulesJSON, settingsJSON string
	err := s.Scan(
		&o.ID, &o.Name, &o.LegalName, &o.Slug, &o.LogoPath, &o.IndustryCode,
		&modulesJSON, &settingsJSON, &o.Currency, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt,
		&o.TradeName, &o.AddressLine1, &o.City, &o.Province, &o.Email, &o.Phone,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Organization{}, ErrNotFound
		}
		return Organization{}, err
	}
	o.EnabledModules = parseEnabledModules(modulesJSON)
	o.ModuleSettings = parseModuleSettings(settingsJSON)
	o.CreatedAt, o.UpdatedAt = o.CreatedAt.UTC(), o.UpdatedAt.UTC()
	return o, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanOrgRow(r rowScanner) (Organization, error) {
	var o Organization
	var modulesJSON, settingsJSON string
	err := r.Scan(
		&o.ID, &o.Name, &o.LegalName, &o.Slug, &o.LogoPath, &o.IndustryCode,
		&modulesJSON, &settingsJSON, &o.Currency, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt,
		&o.TradeName, &o.AddressLine1, &o.City, &o.Province, &o.Email, &o.Phone,
	)
	if err != nil {
		return Organization{}, err
	}
	o.EnabledModules = parseEnabledModules(modulesJSON)
	o.ModuleSettings = parseModuleSettings(settingsJSON)
	o.CreatedAt, o.UpdatedAt = o.CreatedAt.UTC(), o.UpdatedAt.UTC()
	return o, nil
}

func parseEnabledModules(raw string) []string {
	if raw == "" || raw == "null" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func parseModuleSettings(raw string) modules.ModuleSettings {
	if raw == "" || raw == "null" {
		return modules.ModuleSettings{}
	}
	var out modules.ModuleSettings
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return modules.ModuleSettings{}
	}
	return out
}

func scanMember(s orgScanner) (Member, error) {
	var m Member
	if err := s.Scan(&m.ID, &m.OrganizationID, &m.UserID, &m.Email, &m.DisplayName, &m.Role, &m.RoleID, &m.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Member{}, ErrNotFound
		}
		return Member{}, err
	}
	m.CreatedAt = m.CreatedAt.UTC()
	return m, nil
}

func scanMemberRow(r rowScanner) (Member, error) {
	var m Member
	if err := r.Scan(&m.ID, &m.OrganizationID, &m.UserID, &m.Email, &m.DisplayName, &m.Role, &m.RoleID, &m.CreatedAt); err != nil {
		return Member{}, err
	}
	m.CreatedAt = m.CreatedAt.UTC()
	return m, nil
}

func scanInvitation(s orgScanner) (Invitation, error) {
	var inv Invitation
	var acceptedAt sql.NullTime
	if err := s.Scan(&inv.ID, &inv.OrganizationID, &inv.OrgName, &inv.Email, &inv.Role, &inv.RoleID,
		&inv.InvitedBy, &inv.TokenHash, &inv.ExpiresAt, &acceptedAt, &inv.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Invitation{}, ErrNotFound
		}
		return Invitation{}, err
	}
	inv.ExpiresAt, inv.CreatedAt = inv.ExpiresAt.UTC(), inv.CreatedAt.UTC()
	inv.AcceptedAt = database.NullTimePtr(acceptedAt)
	return inv, nil
}

func scanInvitationRow(r rowScanner) (Invitation, error) {
	return scanInvitation(r)
}
