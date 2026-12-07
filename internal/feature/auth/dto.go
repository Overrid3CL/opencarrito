package auth

import (
	"net/http"
)

type SessionItemDTO struct {
	ID          string `json:"id"`
	CreatedAt   string `json:"createdAt"`
	LastSeenAt  string `json:"lastSeenAt"`
	DeviceLabel string `json:"deviceLabel"`
	IPAddress   string `json:"ipAddress"`
	Current     bool   `json:"current"`
	CanRevoke   bool   `json:"canRevoke"`
}

type OAuthLinkItemDTO struct {
	Provider    string `json:"provider"`
	Label       string `json:"label"`
	ConnectedAt string `json:"connectedAt"`
}

type ActivityItemDTO struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Label     string `json:"label"`
	IPAddress string `json:"ipAddress"`
	When      string `json:"when"`
	// BySupport marca acciones de un administrador de soporte sobre la cuenta.
	BySupport bool `json:"bySupport"`
	// Failed marca intentos fallidos y bloqueos.
	Failed bool `json:"failed"`
}

type AccountDTO struct {
	Tab                 string             `json:"tab"`
	ErrCode             string             `json:"errCode,omitempty"`
	Email               string             `json:"email"`
	DisplayName         string             `json:"displayName"`
	Role                string             `json:"role"`
	MemberSince         string             `json:"memberSince"`
	EmailVerified       bool               `json:"emailVerified"`
	RequireVerification bool               `json:"requireVerification"`
	HasPassword         bool               `json:"hasPassword"`
	HasAvatar           bool               `json:"hasAvatar"`
	TwoFAEnabled        bool               `json:"twoFaEnabled"`
	BackupCodesLeft     int                `json:"backupCodesLeft"`
	MagicLinkEnabled    bool               `json:"magicLinkEnabled"`
	OAuthEnabled        bool               `json:"oauthEnabled"`
	OAuthProviders      []string           `json:"oauthProviders"`
	CurrentSessionID    string             `json:"currentSessionId"`
	Sessions            []SessionItemDTO   `json:"sessions"`
	NotifySecurity      bool               `json:"notifySecurity"`
	NotifyProduct       bool               `json:"notifyProduct"`
	LinkedOAuth         []OAuthLinkItemDTO `json:"linkedOAuth"`
	Activity            []ActivityItemDTO  `json:"activity"`
}

func (h *Handler) buildAccountDTO(r *http.Request, userID, errCode string) (AccountDTO, error) {
	u, err := h.svc.FindByID(r.Context(), userID)
	if err != nil {
		return AccountDTO{}, err
	}
	sessions, err := h.svc.ListSessions(r.Context(), userID)
	if err != nil {
		return AccountDTO{}, err
	}
	currentID := ""
	if rec, ok := h.sess.Get(r); ok {
		currentID = rec.ID
	}
	// 2FA and OAuth removed - WorkOS handles these
	_ = userID // suppress unused warning
	events, _ := h.svc.ListSecurityEvents(r.Context(), userID)
	secOn, prodOn := h.svc.GetNotificationPrefs(r.Context(), userID)

	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = "summary"
	}

	data := AccountDTO{
		Tab: tab, ErrCode: errCode, Email: u.Email, DisplayName: u.DisplayName, Role: u.Role,
		MemberSince: u.CreatedAt.Local().Format("02/01/2006"), EmailVerified: u.EmailVerifiedAt != nil,
		RequireVerification: false, HasPassword: false, // WorkOS handles auth
		HasAvatar: h.svc.HasAvatar(r.Context(), userID), TwoFAEnabled: false, BackupCodesLeft: 0,
		MagicLinkEnabled: false, OAuthEnabled: false,
		OAuthProviders: []string{}, CurrentSessionID: currentID,
		Sessions: toSessionDTOs(sessions, currentID), NotifySecurity: secOn, NotifyProduct: prodOn,
		LinkedOAuth: []OAuthLinkItemDTO{}, // WorkOS handles OAuth
	}
	for _, e := range events {
		data.Activity = append(data.Activity, ActivityItemDTO{
			ID: e.ID, Type: string(e.EventType), Label: eventTypeLabel(string(e.EventType)), IPAddress: e.IPAddress,
			When: e.CreatedAt.Local().Format("02/01/2006 15:04"), BySupport: isSupportEvent(e.EventType),
			Failed: e.EventType == EventLoginFailure || e.EventType == EventAccountLocked,
		})
	}
	return data, nil
}

func toSessionDTOs(sessions []Session, currentID string) []SessionItemDTO {
	items := make([]SessionItemDTO, len(sessions))
	for i, s := range sessions {
		items[i] = SessionItemDTO{
			ID: s.ID, CreatedAt: s.CreatedAt.Local().Format("02/01/2006 15:04"),
			LastSeenAt:  s.LastSeenAt.Local().Format("02/01/2006 15:04"),
			DeviceLabel: SummarizeUserAgent(s.UserAgent), IPAddress: s.IPAddress,
			Current: s.ID == currentID, CanRevoke: s.ID != currentID,
		}
	}
	return items
}

var eventTypeLabels = map[EventType]string{
	"login":                     "Inicio de sesión",
	"logout":                    "Cierre de sesión",
	"password_change":           "Cambio de contraseña",
	EventLoginSuccess:           "Inicio de sesión",
	EventLoginFailure:           "Intento de inicio de sesión fallido",
	EventAccountLocked:          "Cuenta bloqueada por intentos fallidos",
	EventPasswordReset:          "Contraseña restablecida con un enlace de recuperación",
	EventPasswordChanged:        "Cambio de contraseña",
	EventEmailVerified:          "Correo verificado",
	Event2FAEnabled:             "Verificación en dos pasos activada",
	Event2FADisabled:            "Verificación en dos pasos desactivada",
	EventSessionRevoked:         "Sesión cerrada",
	EventOAuthLogin:             "Inicio de sesión con proveedor externo",
	EventMagicLinkLogin:         "Inicio de sesión con enlace por correo",
	EventRegister:               "Cuenta creada",
	EventEmailChangeRequested:   "Cambio de correo solicitado",
	EventEmailChanged:           "Correo cambiado",
	EventAvatarRemoved:          "Foto de perfil eliminada",
	EventOAuthUnlinked:          "Cuenta externa desvinculada",
	EventDataExported:           "Exportación de tus datos",
	EventBackupCodesRegenerated: "Códigos de respaldo regenerados",
	EventImpersonationStarted:   "Un administrador de soporte accedió a tu cuenta",
	EventImpersonationEnded:     "Terminó el acceso de soporte a tu cuenta",
	EventAdminAccountUnlocked:   "Un administrador de soporte desbloqueó tu cuenta",
	EventAdminSessionsRevoked:   "Un administrador de soporte cerró tus sesiones",
}

func eventTypeLabel(t string) string {
	if l, ok := eventTypeLabels[EventType(t)]; ok {
		return l
	}
	return t
}

// isSupportEvent indica que el evento lo originó un administrador de la
// plataforma (soporte) y no el propio usuario.
func isSupportEvent(t EventType) bool {
	switch t {
	case EventImpersonationStarted, EventImpersonationEnded, EventAdminAccountUnlocked, EventAdminSessionsRevoked:
		return true
	}
	return false
}
