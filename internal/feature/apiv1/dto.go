package apiv1

import (
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
)

type dataResponse[T any] struct {
	Data T `json:"data"`
}

type meResource struct {
	Organization struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"organization"`
	APIKey struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		Prefix    string  `json:"prefix"`
		Scope     string  `json:"scope"`
		ExpiresAt *string `json:"expires_at"`
	} `json:"api_key"`
}

func toMe(p apikey.Principal) meResource {
	var m meResource
	m.Organization.ID, m.Organization.Name, m.Organization.Slug = p.OrgID, p.OrgName, p.OrgSlug
	m.APIKey.ID, m.APIKey.Name, m.APIKey.Prefix, m.APIKey.Scope = p.KeyID, p.Name, p.Prefix, p.Scope
	if p.ExpiresAt != nil {
		s := ts(*p.ExpiresAt)
		m.APIKey.ExpiresAt = &s
	}
	return m
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }
