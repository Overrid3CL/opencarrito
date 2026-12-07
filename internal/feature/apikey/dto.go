package apikey

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// KeyDTO is a row of the settings screen. It never carries the secret.
type KeyDTO struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Prefix     string `json:"prefix"`
	Scope      string `json:"scope"`
	Status     string `json:"status"`
	CreatedBy  string `json:"createdBy"`
	CreatedAt  string `json:"createdAt"`
	LastUsedAt string `json:"lastUsedAt"`
	ExpiresAt  string `json:"expiresAt"`
	RevokedAt  string `json:"revokedAt"`
}

// CreatedKeyDTO is the one-time view of a freshly created key.
type CreatedKeyDTO struct {
	KeyDTO
	// Key is the full secret, delivered exactly once in the creation response.
	Key string `json:"key"`
}

func timeStr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func toKeyDTO(k Key, now time.Time) KeyDTO {
	return KeyDTO{
		ID: k.ID, Name: k.Name, Prefix: k.Prefix, Scope: k.Scope, Status: k.StatusAt(now),
		CreatedBy:  k.CreatorName,
		CreatedAt:  k.CreatedAt.UTC().Format(time.RFC3339),
		LastUsedAt: timeStr(k.LastUsedAt), ExpiresAt: timeStr(k.ExpiresAt), RevokedAt: timeStr(k.RevokedAt),
	}
}

func toKeyDTOs(keys []Key, now time.Time) []KeyDTO {
	out := make([]KeyDTO, len(keys))
	for i, k := range keys {
		out[i] = toKeyDTO(k, now)
	}
	return out
}

func toCreatedDTO(c CreatedKey, now time.Time) CreatedKeyDTO {
	return CreatedKeyDTO{KeyDTO: toKeyDTO(c.Key, now), Key: c.Plaintext}
}

func chiParam(r *http.Request, name string) string { return chi.URLParam(r, name) }
