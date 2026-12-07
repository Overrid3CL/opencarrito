package session

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/clientip"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

const cookieName = "opencarrito_session"

// returnCookieName holds the platform admin's ORIGINAL session cookie value
// while a support (impersonation) session is active, so that stopping the
// impersonation can restore it. It is HttpOnly and only honoured together with
// a live impersonation session of that same admin.
const returnCookieName = "opencarrito_admin_return"

var (
	ErrInvalidSession           = errors.New("invalid session")
	ErrImpersonationUnsupported = errors.New("session backend does not support impersonation")
)

type Store struct {
	secret    []byte
	ttl       time.Duration
	updateAge float64
	secure    bool
	backend   Backend
}

func NewStore(cfg config.Config, backend Backend) *Store {
	updateAge := cfg.Session.UpdateAge
	if updateAge <= 0 || updateAge >= 1 {
		updateAge = 0.5
	}
	return &Store{
		secret:    []byte(cfg.Session.Secret),
		ttl:       cfg.Session.TTL,
		updateAge: updateAge,
		secure:    cfg.CookiesSecure(),
		backend:   backend,
	}
}

func (s *Store) Set(w http.ResponseWriter, r *http.Request, userID string) {
	if s.backend == nil {
		return
	}
	raw, hash, err := newToken()
	if err != nil {
		return
	}
	expiresAt := time.Now().Add(s.ttl)
	rec, err := s.backend.Create(r.Context(), userID, hash, clientip.From(r), r.UserAgent(), expiresAt)
	if err != nil {
		return
	}
	s.setCookie(w, raw, rec.ID, expiresAt)
}

// Login issues a new session and revokes the current one (anti session-fixation).
func (s *Store) Login(w http.ResponseWriter, r *http.Request, userID string) {
	if rec, ok := s.Get(r); ok {
		_ = s.backend.Revoke(r.Context(), rec.ID)
	}
	s.Set(w, r, userID)
}

func (s *Store) Get(r *http.Request) (Record, bool) {
	if s.backend == nil {
		return Record{}, false
	}
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return Record{}, false
	}
	raw, ok := s.verifyCookie(c.Value)
	if !ok {
		return Record{}, false
	}
	hash := hashToken(raw)
	rec, err := s.backend.FindByTokenHash(r.Context(), hash)
	if err != nil {
		return Record{}, false
	}
	if time.Now().After(rec.ExpiresAt) {
		return Record{}, false
	}
	return rec, true
}

func (s *Store) Touch(w http.ResponseWriter, r *http.Request, rec Record) {
	if s.backend == nil {
		return
	}
	// Support sessions have a hard expiry: never renewed.
	if rec.ImpersonatorID != "" {
		return
	}
	created := rec.ExpiresAt.Add(-s.ttl)
	elapsed := time.Since(created)
	if elapsed < time.Duration(float64(s.ttl)*s.updateAge) {
		return
	}
	expiresAt := time.Now().Add(s.ttl)
	if err := s.backend.Touch(r.Context(), rec.ID, expiresAt); err != nil {
		return
	}
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return
	}
	raw, ok := s.verifyCookie(c.Value)
	if !ok {
		return
	}
	s.setCookie(w, raw, rec.ID, expiresAt)
}

func (s *Store) Clear(w http.ResponseWriter, r *http.Request) {
	if rec, ok := s.Get(r); ok {
		_ = s.backend.Revoke(r.Context(), rec.ID)
	}
	s.expireCookie(w, cookieName)
	s.expireCookie(w, returnCookieName)
}

func (s *Store) expireCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.secure,
		MaxAge:   -1,
	})
}

// RevokeSession revokes a session by its record ID.
func (s *Store) RevokeSession(ctx context.Context, sessionID string) {
	if s.backend == nil {
		return
	}
	_ = s.backend.Revoke(ctx, sessionID)
}

func (s *Store) RevokeAllForUser(ctx context.Context, userID string) error {
	if s.backend == nil {
		return nil
	}
	return s.backend.RevokeAllForUser(ctx, userID)
}

func (s *Store) RevokeOthers(ctx context.Context, userID, exceptID string) error {
	if s.backend == nil {
		return nil
	}
	return s.backend.RevokeOthers(ctx, userID, exceptID)
}

func (s *Store) setCookie(w http.ResponseWriter, raw, sessionID string, expiresAt time.Time) {
	s.writeCookie(w, cookieName, signToken(raw, sessionID, s.secret), expiresAt)
}

func (s *Store) writeCookie(w http.ResponseWriter, name, value string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.secure,
		MaxAge:   maxAge,
	})
}

// StartImpersonation opens a short, non-renewable support session for
// targetUserID on behalf of the platform admin whose (real) session is admin.
// The admin's own session is left untouched and its cookie value is stashed in a
// separate HttpOnly cookie so StopImpersonation can restore it. Callers must have
// authorised the operation (role, freshness, target checks) beforehand.
func (s *Store) StartImpersonation(w http.ResponseWriter, r *http.Request, admin Record, targetUserID string, ttl time.Duration) (Record, error) {
	ib, ok := s.backend.(ImpersonationBackend)
	if s.backend == nil || !ok {
		return Record{}, ErrImpersonationUnsupported
	}
	if admin.ImpersonatorID != "" {
		return Record{}, errors.New("cannot impersonate from a support session")
	}
	orig, err := r.Cookie(cookieName)
	if err != nil || orig.Value == "" {
		return Record{}, ErrInvalidSession
	}
	raw, hash, err := newToken()
	if err != nil {
		return Record{}, err
	}
	expiresAt := time.Now().Add(ttl)
	rec, err := ib.CreateImpersonation(r.Context(), targetUserID, admin.UserID, hash, clientip.From(r), r.UserAgent(), expiresAt)
	if err != nil {
		return Record{}, err
	}
	s.setCookie(w, raw, rec.ID, expiresAt)
	s.writeCookie(w, returnCookieName, orig.Value, expiresAt)
	return rec, nil
}

// StopImpersonation ends the support session of the request: it is revoked and
// the admin's original session cookie is restored. restored is false when the
// original session is no longer valid (expired or revoked); the caller should then
// send the admin to /login. The returned Record is the support session that ended.
func (s *Store) StopImpersonation(w http.ResponseWriter, r *http.Request) (ended Record, restored bool, err error) {
	cur, ok := s.Get(r)
	if !ok || cur.ImpersonatorID == "" {
		return Record{}, false, ErrInvalidSession
	}
	_ = s.backend.Revoke(r.Context(), cur.ID)
	s.expireCookie(w, returnCookieName)

	if origValue, origRec, ok := s.returnSession(r, cur); ok {
		s.writeCookie(w, cookieName, origValue, origRec.ExpiresAt)
		return cur, true, nil
	}
	s.expireCookie(w, cookieName)
	return cur, false, nil
}

// returnSession validates the stashed admin cookie against the support session.
func (s *Store) returnSession(r *http.Request, support Record) (string, Record, bool) {
	c, err := r.Cookie(returnCookieName)
	if err != nil || c.Value == "" {
		return "", Record{}, false
	}
	raw, ok := s.verifyCookie(c.Value)
	if !ok {
		return "", Record{}, false
	}
	orig, err := s.backend.FindByTokenHash(r.Context(), hashToken(raw))
	if err != nil || time.Now().After(orig.ExpiresAt) || orig.UserID != support.ImpersonatorID || orig.ImpersonatorID != "" {
		return "", Record{}, false
	}
	return c.Value, orig, true
}

func (s *Store) verifyCookie(value string) (string, bool) {
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return "", false
	}
	payload := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(sign(payload, s.secret)), []byte(parts[2])) {
		return "", false
	}
	return parts[0], true
}

func signToken(raw, sessionID string, secret []byte) string {
	payload := raw + "." + sessionID
	return payload + "." + sign(payload, secret)
}

func sign(payload string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func newToken() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	hash = hashToken(raw)
	return raw, hash, nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func CookieName() string { return cookieName }
