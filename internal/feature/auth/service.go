package auth

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/storage"
	pwdcheck "github.com/Overrid3CL/opencarrito/internal/platform/password"
	"golang.org/x/crypto/bcrypt"
)

const (
	resetTokenTTL  = 24 * time.Hour
	verifyTokenTTL = 72 * time.Hour
)

var (
	ErrNotFound              = errors.New("user not found")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrEmailExists           = errors.New("email already registered")
	ErrInvalidEmail          = errors.New("invalid email")
	ErrInvalidPassword       = errors.New("invalid password")
	ErrEmailNotVerified      = errors.New("email not verified")
	ErrAccountLocked         = errors.New("account locked")
	ErrInvalidToken          = errors.New("invalid token")
	ErrRegistrationDisabled  = errors.New("registration disabled")
	ErrPasswordTooWeak       = errors.New("password too weak")
	ErrCurrentPasswordWrong  = errors.New("current password wrong")
	ErrPasswordPwned         = errors.New("password pwned")
)

var emailRx = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

const (
	minPasswordLen = 8
	maxPasswordLen = 128
)

type Service struct {
	repo   Repository
	tokens TokenStore
	audit  AuditLogger
	mailer mail.Mailer
	cfg    config.Config
	avatar *AvatarStore
}

func NewService(repo Repository, tokens TokenStore, audit AuditLogger, mailer mail.Mailer, cfg config.Config) *Service {
	return NewServiceWithAvatar(repo, tokens, audit, mailer, cfg, nil)
}

func NewServiceWithAvatar(repo Repository, tokens TokenStore, audit AuditLogger, mailer mail.Mailer, cfg config.Config, avatar *AvatarStore) *Service {
	if audit == nil {
		audit = noopAuditLogger{}
	}
	if tokens == nil {
		tokens = noopTokenStore{}
	}
	return &Service{repo: repo, tokens: tokens, audit: audit, mailer: mailer, cfg: cfg, avatar: avatar}
}

func (s *Service) SaveAvatar(ctx context.Context, userID string, content io.Reader, size int64) error {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	rel, err := s.avatar.Save(ctx, userID, content, size)
	if err != nil {
		return err
	}
	if err := s.repo.UpdateAvatarPath(ctx, userID, rel); err != nil {
		_ = s.avatar.Remove(ctx, userID, rel)
		return err
	}
	if u.AvatarPath != "" {
		_ = s.avatar.Remove(ctx, userID, u.AvatarPath)
	}
	return nil
}

func (s *Service) OpenAvatar(ctx context.Context, userID string) (*storage.StoredObject, error) {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.avatar.Open(ctx, userID, u.AvatarPath)
}

func (s *Service) HasAvatar(ctx context.Context, userID string) bool {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return false
	}
	return u.AvatarPath != ""
}

func (s *Service) Login(ctx context.Context, email, password, ip string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if err := s.checkLockout(ctx, email); err != nil {
		_ = s.audit.Log(ctx, EventAccountLocked, "", email, ip, "")
		return User{}, err
	}

	u, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			_ = s.repo.RecordLoginAttempt(ctx, email, ip, false)
			_ = s.audit.Log(ctx, EventLoginFailure, "", email, ip, "unknown_user")
			return User{}, ErrInvalidCredentials
		}
		return User{}, err
	}

	if u.LockedUntil != nil && time.Now().Before(*u.LockedUntil) {
		_ = s.audit.Log(ctx, EventAccountLocked, u.ID, email, ip, "")
		return User{}, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		_ = s.repo.RecordLoginAttempt(ctx, email, ip, false)
		if lockErr := s.maybeLockAccount(ctx, email, u.ID, ip); lockErr != nil {
			return User{}, lockErr
		}
		_ = s.audit.Log(ctx, EventLoginFailure, u.ID, email, ip, "bad_password")
		return User{}, ErrInvalidCredentials
	}

	// WorkOS handles email verification - skip check

	_ = s.repo.RecordLoginAttempt(ctx, email, ip, true)
	_ = s.repo.SetLockedUntil(ctx, u.ID, nil)
	_ = s.audit.Log(ctx, EventLoginSuccess, u.ID, email, ip, "")
	return u, nil
}

func (s *Service) Register(ctx context.Context, email, password string) (User, error) {
	// WorkOS handles registration
	if false {
		return User{}, ErrRegistrationDisabled
	}
	if err := validateEmail(email); err != nil {
		return User{}, err
	}
	if err := validatePasswordWithConfig(password, s.cfg); err != nil {
		return User{}, err
	}
	if _, err := s.repo.FindByEmail(ctx, email); err == nil {
		return User{}, ErrEmailExists
	} else if !errors.Is(err, ErrNotFound) {
		return User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), pwdcheck.Cost)
	if err != nil {
		return User{}, err
	}
	// WorkOS handles verification
	verified := true
	u, err := s.repo.Create(ctx, email, string(hash), verified)
	if err != nil {
		return User{}, err
	}
	// WorkOS handles email verification
	if false {
		s.sendVerificationEmail(ctx, u)
	}
	_ = s.audit.Log(ctx, EventRegister, u.ID, u.Email, "", "")
	return u, nil
}

func (s *Service) VerifyEmail(ctx context.Context, rawToken string) error {
	userID, err := s.tokens.Consume(ctx, TokenVerify, hashRawToken(rawToken))
	if err != nil {
		return ErrInvalidToken
	}
	if err := s.repo.MarkEmailVerified(ctx, userID); err != nil {
		return err
	}
	_ = s.audit.Log(ctx, EventEmailVerified, userID, "", "", "")
	return nil
}

func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	u, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	raw, hash, err := newRawToken()
	if err != nil {
		return err
	}
	expiresAt := time.Now().Add(resetTokenTTL)
	if err := s.tokens.Create(ctx, TokenReset, u.ID, hash, expiresAt); err != nil {
		return err
	}
	link := s.cfg.Auth.AppBaseURL + "/reset-password?token=" + raw
	go s.sendAsync(mail.Message{
		To:      u.Email,
		Subject: "Restablecer contraseña — Opencarrito",
		Body:    "Usa este enlace para restablecer tu contraseña (válido 1 hora):\n" + link,
	})
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	if err := validatePasswordWithConfig(newPassword, s.cfg); err != nil {
		return err
	}
	userID, err := s.tokens.Consume(ctx, TokenReset, hashRawToken(rawToken))
	if err != nil {
		return ErrInvalidToken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), pwdcheck.Cost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return err
	}
	_ = s.audit.Log(ctx, EventPasswordReset, userID, "", "", "")
	// Account recovery also drops trusted 2FA devices (AUTH-07).
	_ = s.repo.RevokeTrustedDevices(ctx, userID)
	return s.repo.RevokeAllSessions(ctx, userID)
}

func (s *Service) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrCurrentPasswordWrong
	}
	if err := validatePasswordWithConfig(newPassword, s.cfg); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), pwdcheck.Cost)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return err
	}
	_ = s.audit.Log(ctx, EventPasswordChanged, userID, u.Email, "", "")
	// Changing the password drops trusted 2FA devices (AUTH-07).
	_ = s.repo.RevokeTrustedDevices(ctx, userID)
	return nil
}

func (s *Service) ListSessions(ctx context.Context, userID string) ([]Session, error) {
	return s.repo.ListSessions(ctx, userID)
}

func (s *Service) RevokeSession(ctx context.Context, userID, sessionID string) error {
	if err := s.repo.RevokeSession(ctx, userID, sessionID); err != nil {
		return err
	}
	_ = s.audit.Log(ctx, EventSessionRevoked, userID, "", "", sessionID)
	return nil
}

func (s *Service) FindByID(ctx context.Context, id string) (User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) ResendVerification(ctx context.Context, userID string) error {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if u.EmailVerifiedAt != nil {
		return nil
	}
	s.sendVerificationEmail(ctx, u)
	return nil
}

func (s *Service) sendVerificationEmail(ctx context.Context, u User) {
	raw, hash, err := newRawToken()
	if err != nil {
		return
	}
	expiresAt := time.Now().Add(verifyTokenTTL)
	if err := s.tokens.Create(ctx, TokenVerify, u.ID, hash, expiresAt); err != nil {
		return
	}
	link := s.cfg.Auth.AppBaseURL + "/verify-email?token=" + raw
	go s.sendAsync(mail.Message{
		To:      u.Email,
		Subject: "Verifica tu correo — Opencarrito",
		Body:    "Confirma tu cuenta con este enlace (válido 48 horas):\n" + link,
	})
}

func (s *Service) sendAsync(msg mail.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.mailer.Send(ctx, msg); err != nil {
		// Transactional mail (reset/verify/magic): log failures instead of
		// silently dropping them so delivery problems are observable (AUTH-10).
		slog.ErrorContext(ctx, "auth: async mail send failed", "to", msg.To, "subject", msg.Subject, "err", err)
	}
}

// Lockout removed - WorkOS handles rate limiting
func (s *Service) checkLockout(ctx context.Context, email string) error {
	return nil
}

func (s *Service) maybeLockAccount(ctx context.Context, email, userID, ip string) error {
	return nil
}

func validateEmail(email string) error {
	e := strings.TrimSpace(email)
	if e == "" || !emailRx.MatchString(e) {
		return ErrInvalidEmail
	}
	return nil
}

func validatePasswordWithConfig(password string, cfg config.Config) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	// WorkOS handles password validation
	if false {
		pwned, err := pwdcheck.IsPwned(password)
		if err != nil {
			return err
		}
		if pwned {
			return ErrPasswordPwned
		}
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < minPasswordLen {
		return ErrInvalidPassword
	}
	if len(password) > maxPasswordLen {
		return ErrInvalidPassword
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrPasswordTooWeak
	}
	return nil
}

// noopTokenStore is used when tests omit a token backend.
type noopTokenStore struct{}

func (noopTokenStore) Create(context.Context, TokenKind, string, string, time.Time) error { return nil }
func (noopTokenStore) Consume(context.Context, TokenKind, string) (string, error) {
	return "", ErrInvalidToken
}
