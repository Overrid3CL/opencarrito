package organization

import (
	"context"
	"errors"
	"io"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
)

func (s *Service) SaveOrgLogo(ctx context.Context, orgID string, content io.Reader, size int64) error {
	if s.logos == nil {
		return errors.New("logo store not configured")
	}
	rel, err := s.logos.Save(ctx, orgID, content, size)
	if err != nil {
		return err
	}
	oldPath, _ := s.repo.GetOrgLogoPath(ctx, orgID)
	if _, err := s.repo.UpdateOrgLogoPath(ctx, orgID, rel); err != nil {
		_ = s.logos.Remove(ctx, orgID, rel)
		return err
	}
	if oldPath != "" && oldPath != rel {
		_ = s.logos.Remove(ctx, orgID, oldPath)
	}
	s.audit.Record(ctx, audit.Entry{OrgID: orgID, Action: audit.ActionOrganizationLogoUpdated,
		EntityType: audit.EntityOrganization, EntityID: orgID})
	return nil
}

func (s *Service) DeleteOrgLogo(ctx context.Context, orgID string) error {
	path, err := s.repo.GetOrgLogoPath(ctx, orgID)
	if err != nil {
		return err
	}
	if _, err := s.repo.UpdateOrgLogoPath(ctx, orgID, ""); err != nil {
		return err
	}
	if s.logos != nil && path != "" {
		_ = s.logos.Remove(ctx, orgID, path)
	}
	s.audit.Record(ctx, audit.Entry{OrgID: orgID, Action: audit.ActionOrganizationLogoRemoved,
		EntityType: audit.EntityOrganization, EntityID: orgID})
	return nil
}

func (s *Service) OpenOrgLogo(ctx context.Context, orgID string) (*storage.StoredObject, error) {
	if s.logos == nil {
		return nil, ErrNoOrgLogo
	}
	path, err := s.repo.GetOrgLogoPath(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return s.logos.Open(ctx, orgID, path)
}

func (s *Service) HasOrgLogo(ctx context.Context, orgID string) (bool, error) {
	path, err := s.repo.GetOrgLogoPath(ctx, orgID)
	if err != nil {
		return false, err
	}
	return path != "", nil
}
