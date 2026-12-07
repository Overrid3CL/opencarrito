package organization

import (
	"context"
	"time"
)

func (r *postgresRepository) UpdateOrgLogoPath(ctx context.Context, orgID, logoPath string) (Organization, error) {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE organizations SET logo_path = $2, updated_at = $3 WHERE id = $1`,
		orgID, logoPath, now)
	if err != nil {
		return Organization{}, err
	}
	return r.GetOrgByID(ctx, orgID)
}

func (r *postgresRepository) GetOrgLogoPath(ctx context.Context, orgID string) (string, error) {
	var path string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(logo_path,'') FROM organizations WHERE id = $1`, orgID).Scan(&path)
	return path, err
}
