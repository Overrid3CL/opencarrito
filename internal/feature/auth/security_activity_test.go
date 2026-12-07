package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

// eventsRepo devuelve eventos fijos en ListAuthEventsByUser.
type eventsRepo struct {
	*mockRepo
	events []AuthEvent
}

func (r eventsRepo) ListAuthEventsByUser(context.Context, string, int) ([]AuthEvent, error) {
	return r.events, nil
}

func TestAccountDTO_SecurityActivity(t *testing.T) {
	base := newMockRepo()
	u, _ := base.Create(context.Background(), "ana@test.com", "hash", true)
	at := time.Date(2026, 3, 5, 15, 4, 0, 0, time.UTC)
	repo := eventsRepo{mockRepo: base, events: []AuthEvent{
		{ID: "e1", EventType: EventImpersonationStarted, IPAddress: "198.51.100.4", CreatedAt: at},
		{ID: "e2", EventType: EventLoginFailure, IPAddress: "203.0.113.8", CreatedAt: at},
		{ID: "e3", EventType: EventPasswordChanged, IPAddress: "203.0.113.9", CreatedAt: at},
		{ID: "e4", EventType: EventType("login"), CreatedAt: at}, // tipo histórico
		{ID: "e5", EventType: EventType("evento_nuevo_sin_etiqueta"), CreatedAt: at},
	}}
	svc := NewService(repo, nil, noopAuditLogger{}, nil, testConfig())
	cfg := testConfig()
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, &WorkOSAuthenticator{})

	dto, err := h.buildAccountDTO(httptest.NewRequest(http.MethodGet, "/account?tab=security", nil), u.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(dto.Activity) != 5 {
		t.Fatalf("activity = %+v", dto.Activity)
	}
	support := dto.Activity[0]
	if !support.BySupport || support.Label != "Un administrador de soporte accedió a tu cuenta" || support.IPAddress != "198.51.100.4" || support.When == "" {
		t.Fatalf("support access must be flagged with a clear label: %+v", support)
	}
	if f := dto.Activity[1]; !f.Failed || f.Label != "Intento de inicio de sesión fallido" || f.BySupport {
		t.Fatalf("failed login: %+v", f)
	}
	if p := dto.Activity[2]; p.Label != "Cambio de contraseña" || p.Failed || p.ID != "e3" {
		t.Fatalf("password change: %+v", p)
	}
	if dto.Activity[3].Label != "Inicio de sesión" || dto.Activity[4].Label != "evento_nuevo_sin_etiqueta" {
		t.Fatalf("labels: %+v", dto.Activity[3:])
	}
}

func TestEveryAuthEventHasSpanishLabel(t *testing.T) {
	for _, e := range []EventType{
		EventLoginSuccess, EventLoginFailure, EventAccountLocked, EventPasswordReset, EventPasswordChanged,
		EventEmailVerified, Event2FAEnabled, Event2FADisabled, EventSessionRevoked, EventOAuthLogin,
		EventMagicLinkLogin, EventRegister, EventEmailChangeRequested, EventEmailChanged, EventAvatarRemoved,
		EventOAuthUnlinked, EventAccountDeleted, EventDataExported, EventBackupCodesRegenerated,
		EventImpersonationStarted, EventImpersonationEnded, EventAdminAccountUnlocked, EventAdminSessionsRevoked,
	} {
		if e == EventAccountDeleted {
			continue // la cuenta ya no existe: nunca se muestra
		}
		if eventTypeLabel(string(e)) == string(e) {
			t.Errorf("event %q has no Spanish label", e)
		}
	}
}

func TestPostgresAuditLoggerFallsBackToRequestIP(t *testing.T) {
	r, ctx := setupAuthRepo(t)
	u := makeUser(t, r, ctx)
	logger := NewPostgresAuditLogger(r.db)

	ctxIP := audit.WithIP(ctx, "198.51.100.77")
	if err := logger.Log(ctxIP, EventPasswordChanged, u.ID, u.Email, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := logger.Log(ctxIP, EventLoginSuccess, u.ID, u.Email, "203.0.113.1", ""); err != nil {
		t.Fatal(err)
	}
	events, err := r.ListAuthEventsByUser(ctx, u.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	ips := map[EventType]string{}
	for _, e := range events {
		ips[e.EventType] = e.IPAddress
	}
	if ips[EventPasswordChanged] != "198.51.100.77" || ips[EventLoginSuccess] != "203.0.113.1" {
		t.Fatalf("ip fallback / explicit ip wrong: %v", ips)
	}
}
