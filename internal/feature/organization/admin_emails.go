package organization

import (
	"context"
	"strings"
)

// AdminEmails returns the distinct, non-empty emails of the organization's
// owners and admins. Used by other features (e.g. subscription reminders) as a
// fallback recipient list; it implements subscription.OrgAdminEmailLister.
func (s *Service) AdminEmails(ctx context.Context, orgID string) ([]string, error) {
	members, err := s.repo.ListMembers(ctx, orgID)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	var emails []string
	for _, m := range members {
		if m.Role != "owner" && m.Role != "admin" {
			continue
		}
		email := strings.TrimSpace(m.Email)
		key := strings.ToLower(email)
		if email == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		emails = append(emails, email)
	}
	return emails, nil
}
