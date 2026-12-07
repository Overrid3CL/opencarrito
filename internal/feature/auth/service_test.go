package auth

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

type mockRepo struct {
	users   map[string]User
	totp    map[string]TOTPSecret
	codes   map[string][]string
	devices map[string]map[string]bool
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		users:   make(map[string]User),
		totp:    make(map[string]TOTPSecret),
		codes:   make(map[string][]string),
		devices: make(map[string]map[string]bool),
	}
}

func (m *mockRepo) AddTrustedDevice(ctx context.Context, userID, deviceHash string, expiresAt time.Time) error {
	if m.devices[userID] == nil {
		m.devices[userID] = map[string]bool{}
	}
	m.devices[userID][deviceHash] = true
	return nil
}
func (m *mockRepo) IsTrustedDevice(ctx context.Context, userID, deviceHash string) (bool, error) {
	return m.devices[userID][deviceHash], nil
}
func (m *mockRepo) RevokeTrustedDevices(ctx context.Context, userID string) error {
	delete(m.devices, userID)
	return nil
}

func (m *mockRepo) Count(ctx context.Context) (int, error) {
	return len(m.users), nil
}

func (m *mockRepo) Create(ctx context.Context, email, passwordHash string, verified bool) (User, error) {
	if _, ok := m.users[email]; ok {
		return User{}, ErrEmailExists
	}
	u := User{ID: "id-" + email, Email: email, PasswordHash: passwordHash}
	if verified {
		now := time.Now()
		u.EmailVerifiedAt = &now
	}
	m.users[email] = u
	return u, nil
}

func (m *mockRepo) CreateWithWorkOS(ctx context.Context, email, workosUserID, displayName string) (User, error) {
	if _, ok := m.users[email]; ok {
		return User{}, ErrEmailExists
	}
	now := time.Now()
	u := User{ID: "id-" + email, Email: email, WorkOSUserID: workosUserID, DisplayName: displayName, EmailVerifiedAt: &now}
	m.users[email] = u
	return u, nil
}

func (m *mockRepo) FindOrCreateDevUser(ctx context.Context, email string, now time.Time) (User, error) {
	if u, ok := m.users[email]; ok {
		return u, nil
	}
	u := User{ID: "id-" + email, Email: email, EmailVerifiedAt: &now, Role: RoleUser}
	m.users[email] = u
	return u, nil
}

func (m *mockRepo) FindByWorkOSID(ctx context.Context, workosUserID string) (User, error) {
	for _, u := range m.users {
		if u.WorkOSUserID == workosUserID {
			return u, nil
		}
	}
	return User{}, ErrNotFound
}

func (m *mockRepo) SetWorkOSID(ctx context.Context, userID, workosUserID string) error {
	for k, u := range m.users {
		if u.ID == userID {
			u.WorkOSUserID = workosUserID
			m.users[k] = u
			return nil
		}
	}
	return ErrNotFound
}

func (m *mockRepo) FindByEmail(ctx context.Context, email string) (User, error) {
	u, ok := m.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (m *mockRepo) FindByID(ctx context.Context, id string) (User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return User{}, ErrNotFound
}

func (m *mockRepo) MarkEmailVerified(ctx context.Context, userID string) error { return nil }
func (m *mockRepo) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	for email, u := range m.users {
		if u.ID == userID {
			u.PasswordHash = passwordHash
			m.users[email] = u
			return nil
		}
	}
	return ErrNotFound
}
func (m *mockRepo) SetLockedUntil(ctx context.Context, userID string, until *time.Time) error {
	return nil
}
func (m *mockRepo) SetRole(ctx context.Context, userID, role string) error { return nil }
func (m *mockRepo) UpdateAvatarPath(ctx context.Context, userID, path string) error {
	for email, u := range m.users {
		if u.ID == userID {
			u.AvatarPath = path
			m.users[email] = u
			return nil
		}
	}
	return ErrNotFound
}
func (m *mockRepo) RecordLoginAttempt(ctx context.Context, email, ip string, success bool) error {
	return nil
}
func (m *mockRepo) CountFailedLoginAttempts(ctx context.Context, email string, since time.Time) (int, error) {
	return 0, nil
}
func (m *mockRepo) ListSessions(ctx context.Context, userID string) ([]Session, error) {
	return nil, nil
}
func (m *mockRepo) RevokeSession(ctx context.Context, userID, sessionID string) error { return nil }
func (m *mockRepo) RevokeAllSessions(ctx context.Context, userID string) error        { return nil }

func (m *mockRepo) GetTOTP(ctx context.Context, userID string) (TOTPSecret, error) {
	t, ok := m.totp[userID]
	if !ok {
		return TOTPSecret{}, ErrNotFound
	}
	return t, nil
}
func (m *mockRepo) UpsertTOTP(ctx context.Context, userID, secret string, enabled bool) error {
	t := TOTPSecret{UserID: userID, Secret: secret}
	if enabled {
		now := time.Now()
		t.EnabledAt = &now
	}
	m.totp[userID] = t
	return nil
}
func (m *mockRepo) UpdateTOTPLastStep(ctx context.Context, userID string, step int64) error {
	if t, ok := m.totp[userID]; ok {
		t.LastUsedStep = step
		m.totp[userID] = t
	}
	return nil
}
func (m *mockRepo) DeleteTOTP(ctx context.Context, userID string) error {
	delete(m.totp, userID)
	delete(m.codes, userID)
	return nil
}
func (m *mockRepo) ListUnusedBackupCodes(ctx context.Context, userID string) (int, error) {
	return len(m.codes[userID]), nil
}
func (m *mockRepo) ReplaceBackupCodes(ctx context.Context, userID string, codeHashes []string) error {
	m.codes[userID] = append([]string(nil), codeHashes...)
	return nil
}
func (m *mockRepo) UseBackupCode(ctx context.Context, userID, codeHash string) error {
	for i, h := range m.codes[userID] {
		if h == codeHash {
			m.codes[userID] = append(m.codes[userID][:i], m.codes[userID][i+1:]...)
			return nil
		}
	}
	return ErrInvalidToken
}
func (m *mockRepo) FindOAuthAccount(ctx context.Context, provider, providerAccountID string) (OAuthAccount, error) {
	return OAuthAccount{}, ErrNotFound
}
func (m *mockRepo) LinkOAuthAccount(ctx context.Context, userID, provider, providerAccountID string) error {
	return nil
}
func (m *mockRepo) CreateOAuthUser(ctx context.Context, email, provider, providerAccountID string) (User, error) {
	return User{}, nil
}
func (m *mockRepo) UpdateDisplayName(ctx context.Context, userID, displayName string) error {
	for email, u := range m.users {
		if u.ID == userID {
			u.DisplayName = displayName
			m.users[email] = u
			return nil
		}
	}
	return ErrNotFound
}
func (m *mockRepo) UpdateEmail(ctx context.Context, userID, email string) error { return nil }
func (m *mockRepo) DeleteUser(ctx context.Context, userID string) error         { return nil }
func (m *mockRepo) ListOAuthAccountsByUser(ctx context.Context, userID string) ([]OAuthAccount, error) {
	return nil, nil
}
func (m *mockRepo) UnlinkOAuthAccount(ctx context.Context, userID, provider string) error { return nil }
func (m *mockRepo) CreateEmailChangeToken(ctx context.Context, userID, newEmail, tokenHash string, expiresAt time.Time) error {
	return nil
}
func (m *mockRepo) ConsumeEmailChangeToken(ctx context.Context, tokenHash string) (string, string, error) {
	return "", "", ErrInvalidToken
}
func (m *mockRepo) ListAuthEventsByUser(ctx context.Context, userID string, limit int) ([]AuthEvent, error) {
	return nil, nil
}
func (m *mockRepo) GetPreference(ctx context.Context, userID, key string) (string, bool, error) {
	return "", false, nil
}
func (m *mockRepo) SetPreference(ctx context.Context, userID, key, value string) error { return nil }
func testConfig() config.Config {
	return config.Config{
		Session: config.SessionConfig{Secret: "test-secret"},
	}
}
