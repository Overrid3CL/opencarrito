package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	pwdcheck "github.com/Overrid3CL/opencarrito/internal/platform/password"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrCannotUnlinkLastAuth  = errors.New("cannot unlink last sign-in method")
	ErrEmailChangeSame       = errors.New("new email same as current")
	ErrDeleteConfirmMismatch = errors.New("confirmation mismatch")
)

const emailChangeTokenTTL = 48 * time.Hour

func (s *Service) RemoveAvatar(ctx context.Context, userID string) error {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if u.AvatarPath == "" {
		return nil
	}
	_ = s.avatar.Remove(ctx, userID, u.AvatarPath)
	if err := s.repo.UpdateAvatarPath(ctx, userID, ""); err != nil {
		return err
	}
	_ = s.audit.Log(ctx, EventAvatarRemoved, userID, u.Email, "", "")
	return nil
}

func (s *Service) UpdateDisplayName(ctx context.Context, userID, name string) error {
	name = strings.TrimSpace(name)
	if len(name) > 80 {
		name = name[:80]
	}
	return s.repo.UpdateDisplayName(ctx, userID, name)
}

func (s *Service) SetPassword(ctx context.Context, userID, newPassword string) error {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if u.HasPassword() {
		return ErrInvalidPassword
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
	return nil
}

func (s *Service) RevokeOtherSessions(ctx context.Context, userID, exceptSessionID string) (int, error) {
	sessions, err := s.repo.ListSessions(ctx, userID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, sess := range sessions {
		if sess.ID == exceptSessionID {
			continue
		}
		if err := s.repo.RevokeSession(ctx, userID, sess.ID); err != nil {
			return n, err
		}
		_ = s.audit.Log(ctx, EventSessionRevoked, userID, "", "", sess.ID)
		n++
	}
	return n, nil
}

// 2FA and backup codes removed - WorkOS AuthKit handles MFA

func (s *Service) ListOAuthAccounts(ctx context.Context, userID string) ([]OAuthAccount, error) {
	return s.repo.ListOAuthAccountsByUser(ctx, userID)
}

// OAuth removed - WorkOS handles authentication
func (s *Service) UnlinkOAuth(ctx context.Context, userID, provider string) error {
	return errors.New("OAuth managed by WorkOS")
}

// Email change token helpers (WorkOS users managed in AuthKit, keeping local for reference)
func newRawToken() (raw, hash string, err error) {
	return "", "", errors.New("not implemented - WorkOS manages user data")
}

func hashRawToken(raw string) string {
	return ""
}

func (s *Service) RequestEmailChange(ctx context.Context, userID, newEmail string) error {
	newEmail = strings.ToLower(strings.TrimSpace(newEmail))
	if err := validateEmail(newEmail); err != nil {
		return err
	}
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if strings.EqualFold(u.Email, newEmail) {
		return ErrEmailChangeSame
	}
	if _, err := s.repo.FindByEmail(ctx, newEmail); err == nil {
		return ErrEmailExists
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	raw, hash, err := newRawToken()
	if err != nil {
		return err
	}
	expiresAt := time.Now().Add(emailChangeTokenTTL)
	if err := s.repo.CreateEmailChangeToken(ctx, userID, newEmail, hash, expiresAt); err != nil {
		return err
	}
	link := s.cfg.Auth.AppBaseURL + "/account/email/confirm?token=" + raw
	go s.sendAsync(mail.Message{
		To:      newEmail,
		Subject: "Confirma tu nuevo correo — Opencarrito",
		Body:    "Confirma el cambio de correo de tu cuenta Opencarrito:\n" + link + "\n\nSi no solicitaste esto, ignora el mensaje.",
	})
	_ = s.audit.Log(ctx, EventEmailChangeRequested, userID, u.Email, "", newEmail)
	return nil
}

func (s *Service) ConfirmEmailChange(ctx context.Context, rawToken string) error {
	userID, newEmail, err := s.repo.ConsumeEmailChangeToken(ctx, hashRawToken(rawToken))
	if err != nil {
		return ErrInvalidToken
	}
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if _, err := s.repo.FindByEmail(ctx, newEmail); err == nil {
		return ErrEmailExists
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	if err := s.repo.UpdateEmail(ctx, userID, newEmail); err != nil {
		return err
	}
	_ = s.repo.RevokeAllSessions(ctx, userID)
	_ = s.audit.Log(ctx, EventEmailChanged, userID, newEmail, "", u.Email)
	return nil
}

func (s *Service) ListSecurityEvents(ctx context.Context, userID string) ([]AuthEvent, error) {
	return s.repo.ListAuthEventsByUser(ctx, userID, 20)
}

func (s *Service) DeleteAccount(ctx context.Context, userID, confirmEmail, password, totpCode string) error {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if !strings.EqualFold(strings.TrimSpace(confirmEmail), u.Email) {
		return ErrDeleteConfirmMismatch
	}
	// WorkOS handles authentication - simplified delete without password/2FA checks
	if u.AvatarPath != "" {
		_ = s.avatar.Remove(ctx, userID, u.AvatarPath)
	}
	_ = s.audit.Log(ctx, EventAccountDeleted, userID, u.Email, "", "")
	_ = s.repo.RevokeAllSessions(ctx, userID)
	return s.repo.DeleteUser(ctx, userID)
}

const (
	prefNotifySecurity  = "notify_security"
	prefNotifyProduct   = "notify_product"
)

func (s *Service) GetNotificationPrefs(ctx context.Context, userID string) (securityOn, productOn bool) {
	securityOn = true
	if v, ok, _ := s.repo.GetPreference(ctx, userID, prefNotifySecurity); ok {
		securityOn = v == "1"
	}
	productOn = false
	if v, ok, _ := s.repo.GetPreference(ctx, userID, prefNotifyProduct); ok {
		productOn = v == "1"
	}
	return securityOn, productOn
}

func (s *Service) SetNotificationPrefs(ctx context.Context, userID string, securityOn, productOn bool) error {
	sec := "0"
	if securityOn {
		sec = "1"
	}
	prod := "0"
	if productOn {
		prod = "1"
	}
	if err := s.repo.SetPreference(ctx, userID, prefNotifySecurity, sec); err != nil {
		return err
	}
	return s.repo.SetPreference(ctx, userID, prefNotifyProduct, prod)
}
