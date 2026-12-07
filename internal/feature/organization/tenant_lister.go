package organization

import "context"

// ListOrgIDsByUser implements middleware.TenantLister.
func (f *Feature) ListOrgIDsByUser(ctx context.Context, userID string) ([]string, error) {
	orgs, err := f.Service.ListOrgsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(orgs))
	for i, o := range orgs {
		ids[i] = o.ID
	}
	return ids, nil
}
