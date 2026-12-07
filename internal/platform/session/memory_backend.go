package session

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

type MemoryBackend struct {
	mu       sync.Mutex
	sessions map[string]memorySession
	byHash   map[string]string
}

type memorySession struct {
	record    Record
	tokenHash string
	revoked   bool
}

func NewMemoryBackend() *MemoryBackend {
	return &MemoryBackend{
		sessions: make(map[string]memorySession),
		byHash:   make(map[string]string),
	}
}

func (m *MemoryBackend) Create(ctx context.Context, userID, tokenHash, ip, ua string, expiresAt time.Time) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := uuid.NewString()
	now := time.Now()
	rec := Record{ID: id, UserID: userID, CreatedAt: now, ExpiresAt: expiresAt}
	m.sessions[id] = memorySession{record: rec, tokenHash: tokenHash}
	m.byHash[tokenHash] = id
	return rec, nil
}

// CreateImpersonation stores a support session started by impersonatorID.
func (m *MemoryBackend) CreateImpersonation(ctx context.Context, userID, impersonatorID, tokenHash, ip, ua string, expiresAt time.Time) (Record, error) {
	rec, err := m.Create(ctx, userID, tokenHash, ip, ua, expiresAt)
	if err != nil {
		return Record{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[rec.ID]
	s.record.ImpersonatorID = impersonatorID
	m.sessions[rec.ID] = s
	rec.ImpersonatorID = impersonatorID
	return rec, nil
}

func (m *MemoryBackend) FindByTokenHash(ctx context.Context, tokenHash string) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id, ok := m.byHash[tokenHash]
	if !ok {
		return Record{}, ErrInvalidSession
	}
	s, ok := m.sessions[id]
	if !ok || s.revoked {
		return Record{}, ErrInvalidSession
	}
	if time.Now().After(s.record.ExpiresAt) {
		return Record{}, ErrInvalidSession
	}
	return s.record, nil
}

func (m *MemoryBackend) Touch(ctx context.Context, id string, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.sessions[id]
	if !ok || s.revoked {
		return ErrInvalidSession
	}
	s.record.ExpiresAt = expiresAt
	m.sessions[id] = s
	return nil
}

func (m *MemoryBackend) Revoke(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.sessions[id]
	if !ok {
		return nil
	}
	s.revoked = true
	m.sessions[id] = s
	delete(m.byHash, s.tokenHash)
	return nil
}

func (m *MemoryBackend) RevokeAllForUser(ctx context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, s := range m.sessions {
		if s.record.UserID == userID {
			s.revoked = true
			m.sessions[id] = s
			delete(m.byHash, s.tokenHash)
		}
	}
	return nil
}

func (m *MemoryBackend) RevokeOthers(ctx context.Context, userID, exceptID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, s := range m.sessions {
		if s.record.UserID == userID && id != exceptID {
			s.revoked = true
			m.sessions[id] = s
			delete(m.byHash, s.tokenHash)
		}
	}
	return nil
}
