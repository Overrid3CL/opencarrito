package auth

import (
	"context"
	"encoding/json"
	"time"
)

// UserDataExport supplies feature data for GDPR-style account export without auth importing other features.
type UserDataExport struct{}

type exportPayload struct {
	ExportedAt time.Time      `json:"exported_at"`
	User       exportUser     `json:"user"`
	Sessions   []exportSession `json:"sessions"`
	OAuth      []OAuthAccount `json:"oauth_accounts"`
}

type exportUser struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	DisplayName     string     `json:"display_name,omitempty"`
	Role            string     `json:"role"`
	EmailVerified   bool       `json:"email_verified"`
	CreatedAt       time.Time  `json:"created_at"`
}

type exportSession struct {
	ID         string    `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	IPAddress  string    `json:"ip_address,omitempty"`
	UserAgent  string    `json:"user_agent,omitempty"`
}

func (s *Service) ExportUserData(ctx context.Context, userID string, ext UserDataExport) ([]byte, error) {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	sessions, _ := s.repo.ListSessions(ctx, userID)
	oauth, _ := s.repo.ListOAuthAccountsByUser(ctx, userID)

	payload := exportPayload{
		ExportedAt: time.Now().UTC(),
		User: exportUser{
			ID:            u.ID,
			Email:         u.Email,
			DisplayName:   u.DisplayName,
			Role:          u.Role,
			EmailVerified: u.EmailVerifiedAt != nil,
			CreatedAt:     u.CreatedAt,
		},
		OAuth: oauth,
	}
	for _, sess := range sessions {
		payload.Sessions = append(payload.Sessions, exportSession{
			ID:         sess.ID,
			CreatedAt:  sess.CreatedAt,
			LastSeenAt: sess.LastSeenAt,
			IPAddress:  sess.IPAddress,
			UserAgent:  sess.UserAgent,
		})
	}
	_ = s.audit.Log(ctx, EventDataExported, userID, u.Email, "", "")
	return json.MarshalIndent(payload, "", "  ")
}
