package auth

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/workos/workos-go/v10"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

const (
	workosSessionCookie  = "wos_session"
	workosStateCookie    = "wos_state"
	workosVerifierCookie = "wos_verifier"
	workosNextCookie     = "wos_next"

	oauthCookieTTL   = 5 * time.Minute
	sessionCookieTTL = 7 * 24 * time.Hour

	screenSignIn    = "sign-in"
	screenSignUp    = "sign-up"
	providerAuthKit = "authkit"
)

// WorkOSAuthenticator runs the AuthKit PKCE login and keeps a sealed session cookie.
type WorkOSAuthenticator struct {
	cfg           config.WorkOSConfig
	api           *workos.Client
	public        *workos.PublicClient
	repo          Repository
	cookiesSecure bool
	onLogin       func(http.ResponseWriter, *http.Request, string)
	onLogout      func(http.ResponseWriter, *http.Request)
}

// NewWorkOSAuthenticator creates a WorkOS auth handler against the real API.
func NewWorkOSAuthenticator(cfg config.WorkOSConfig, repo Repository, cookiesSecure bool) *WorkOSAuthenticator {
	return newWorkOSAuthenticator(cfg, repo, cookiesSecure, "")
}

func newWorkOSAuthenticator(cfg config.WorkOSConfig, repo Repository, cookiesSecure bool, baseURL string) *WorkOSAuthenticator {
	apiOpts := []workos.ClientOption{workos.WithClientID(cfg.ClientID)}
	var publicOpts []workos.PublicClientOption
	if baseURL != "" {
		apiOpts = append(apiOpts, workos.WithBaseURL(baseURL), workos.WithMaxRetries(0))
		publicOpts = append(publicOpts, workos.WithPublicClientBaseURL(baseURL))
	}
	return &WorkOSAuthenticator{
		cfg:           cfg,
		api:           workos.NewClient(cfg.APIKey, apiOpts...),
		public:        workos.NewPublicClient(cfg.ClientID, publicOpts...),
		repo:          repo,
		cookiesSecure: cookiesSecure,
	}
}

// SetSessionHooks connects the sealed WorkOS cookie to the app's local session.
func (a *WorkOSAuthenticator) SetSessionHooks(onLogin func(http.ResponseWriter, *http.Request, string), onLogout func(http.ResponseWriter, *http.Request)) {
	if a == nil {
		return
	}
	a.onLogin = onLogin
	a.onLogout = onLogout
}

// HandleLogin redirects to the AuthKit sign-in screen.
func (a *WorkOSAuthenticator) HandleLogin(w http.ResponseWriter, r *http.Request) {
	a.redirectToAuthKit(w, r, screenSignIn)
}

// HandleRegister redirects to the AuthKit sign-up screen.
func (a *WorkOSAuthenticator) HandleRegister(w http.ResponseWriter, r *http.Request) {
	a.redirectToAuthKit(w, r, screenSignUp)
}

func (a *WorkOSAuthenticator) redirectToAuthKit(w http.ResponseWriter, r *http.Request, screenHint string) {
	if a == nil || a.public == nil {
		http.Error(w, "Authentication service unavailable", http.StatusServiceUnavailable)
		return
	}
	provider := providerAuthKit
	result, err := a.public.GetAuthorizationURL(workos.AuthKitAuthorizationURLParams{
		RedirectURI: a.cfg.RedirectURI,
		Provider:    &provider,
		ScreenHint:  &screenHint,
	})
	if err != nil {
		slog.Error("workos authorization URL failed", "err", err)
		http.Error(w, "Authentication service unavailable", http.StatusServiceUnavailable)
		return
	}

	a.setOAuthCookie(w, workosStateCookie, result.State)
	a.setOAuthCookie(w, workosVerifierCookie, result.CodeVerifier)
	a.setOAuthCookie(w, workosNextCookie, redirectTarget(r, "/"))

	http.Redirect(w, r, result.URL, http.StatusFound)
}

// HandleCallback exchanges the authorization code and opens a local session.
func (a *WorkOSAuthenticator) HandleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	returnedState := r.URL.Query().Get("state")
	if code == "" {
		http.Error(w, "Missing authorization code", http.StatusBadRequest)
		return
	}
	stateCookie, err := r.Cookie(workosStateCookie)
	if err != nil || subtle.ConstantTimeCompare([]byte(stateCookie.Value), []byte(returnedState)) != 1 {
		slog.Warn("workos callback state mismatch")
		http.Error(w, "Invalid state parameter", http.StatusBadRequest)
		return
	}
	verifierCookie, err := r.Cookie(workosVerifierCookie)
	if err != nil || verifierCookie.Value == "" {
		http.Error(w, "Missing code verifier", http.StatusBadRequest)
		return
	}

	authResp, err := a.api.UserManagement().AuthenticateWithCode(r.Context(), &workos.UserManagementAuthenticateWithCodeParams{
		Code:         code,
		CodeVerifier: &verifierCookie.Value,
	})
	if err != nil {
		writeWorkOSError(w, err)
		return
	}
	if authResp.User == nil || authResp.User.ID == "" || authResp.User.Email == "" {
		http.Error(w, "Authentication failed", http.StatusUnauthorized)
		return
	}

	user, err := a.upsertUser(r.Context(), authResp.User)
	if err != nil {
		slog.Error("workos user upsert failed", "err", err, "workos_user_id", authResp.User.ID)
		http.Error(w, "User synchronization failed", http.StatusInternalServerError)
		return
	}

	if err := a.setSealedSession(w, authResp); err != nil {
		slog.Error("workos session cookie failed", "err", err)
		http.Error(w, "Session creation failed", http.StatusInternalServerError)
		return
	}
	if a.onLogin != nil {
		a.onLogin(w, r, user.ID)
	}
	a.clearOAuthCookies(w)

	next := "/"
	if c, err := r.Cookie(workosNextCookie); err == nil {
		next = safeNext(c.Value)
	}
	http.Redirect(w, r, next, http.StatusFound)
}

// HandleLogout revokes the WorkOS session and sends the browser to the logout URL.
func (a *WorkOSAuthenticator) HandleLogout(w http.ResponseWriter, r *http.Request) {
	sid := ""
	if c, err := r.Cookie(workosSessionCookie); err == nil && c.Value != "" && a != nil {
		if data, err := workos.Unseal[workos.SessionData](c.Value, a.cfg.CookiePassword); err == nil {
			sid = sessionIDFromAccessToken(data.AccessToken)
		}
	}
	a.clearSessionCookie(w)
	a.clearOAuthCookies(w)
	if a != nil && a.onLogout != nil {
		a.onLogout(w, r)
	}
	if sid == "" || a == nil || a.api == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	revokeCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := a.api.UserManagement().RevokeSession(revokeCtx, &workos.UserManagementRevokeSessionParams{SessionID: sid}); err != nil {
		slog.Warn("workos revoke session failed", "err", err)
	}
	returnTo := loginReturnURL(r)
	logoutURL := a.api.UserManagement().GetLogoutURL(&workos.UserManagementGetLogoutURLParams{
		SessionID: sid,
		ReturnTo:  &returnTo,
	})
	http.Redirect(w, r, logoutURL, http.StatusFound)
}

func writeWorkOSError(w http.ResponseWriter, err error) {
	slog.Error("workos code exchange failed", "err", err)
	var serverErr *workos.ServerError
	var rateErr *workos.RateLimitExceededError
	var netErr *workos.NetworkError
	if errors.As(err, &serverErr) || errors.As(err, &rateErr) || errors.As(err, &netErr) {
		http.Error(w, "Authentication service unavailable", http.StatusServiceUnavailable)
		return
	}
	http.Error(w, "Authentication failed", http.StatusUnauthorized)
}

func (a *WorkOSAuthenticator) upsertUser(ctx context.Context, workosUser *workos.User) (User, error) {
	displayName := workosDisplayName(workosUser)
	existing, err := a.repo.FindByWorkOSID(ctx, workosUser.ID)
	if err == nil {
		if err := a.repo.UpdateEmail(ctx, existing.ID, workosUser.Email); err != nil {
			return User{}, err
		}
		if displayName != "" {
			if err := a.repo.UpdateDisplayName(ctx, existing.ID, displayName); err != nil {
				slog.Warn("failed to update display name", "err", err)
			}
		}
		existing.Email = workosUser.Email
		if displayName != "" {
			existing.DisplayName = displayName
		}
		return existing, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return User{}, err
	}

	byEmail, err := a.repo.FindByEmail(ctx, workosUser.Email)
	if err == nil {
		if err := a.repo.SetWorkOSID(ctx, byEmail.ID, workosUser.ID); err != nil {
			return User{}, err
		}
		byEmail.WorkOSUserID = workosUser.ID
		return byEmail, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return User{}, err
	}

	user, err := a.repo.CreateWithWorkOS(ctx, workosUser.Email, workosUser.ID, displayName)
	if err != nil {
		return User{}, err
	}
	slog.Info("created new user from workos", "user_id", user.ID, "email", user.Email, "workos_user_id", workosUser.ID)
	return user, nil
}

func workosDisplayName(u *workos.User) string {
	if u == nil {
		return ""
	}
	first, last := "", ""
	if u.FirstName != nil {
		first = strings.TrimSpace(*u.FirstName)
	}
	if u.LastName != nil {
		last = strings.TrimSpace(*u.LastName)
	}
	return strings.TrimSpace(first + " " + last)
}

func (a *WorkOSAuthenticator) setSealedSession(w http.ResponseWriter, authResp *workos.AuthenticateResponse) error {
	if len(a.cfg.CookiePassword) < 32 {
		return errors.New("WORKOS_COOKIE_PASSWORD must be at least 32 bytes")
	}
	sealed, err := workos.SealSessionFromAuthResponse(authResp.AccessToken, authResp.RefreshToken, authResp.User, authResp.Impersonator, a.cfg.CookiePassword)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     workosSessionCookie,
		Value:    sealed,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cookiesSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionCookieTTL.Seconds()),
	})
	return nil
}

func (a *WorkOSAuthenticator) clearSessionCookie(w http.ResponseWriter) {
	if a == nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     workosSessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cookiesSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (a *WorkOSAuthenticator) setOAuthCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cookiesSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(oauthCookieTTL.Seconds()),
	})
}

func (a *WorkOSAuthenticator) clearOAuthCookies(w http.ResponseWriter) {
	for _, name := range []string{workosStateCookie, workosVerifierCookie, workosNextCookie} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   a.cookiesSecure,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})
	}
}

func safeNext(next string) string {
	if next == "" || next[0] != '/' || strings.HasPrefix(next, "//") || next == "/login" || next == "/register" {
		return "/"
	}
	return next
}

func loginReturnURL(r *http.Request) string {
	if r.Host == "" {
		return "/login"
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host + "/login"
}

func sessionIDFromAccessToken(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		SID string `json:"sid"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil {
		return ""
	}
	return claims.SID
}
