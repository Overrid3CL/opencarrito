package webhook_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestSender_Resultados(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		wantRetry  bool
		wantSubstr string
		wantOK     bool
	}{
		{"2xx", http.StatusOK, false, "", true},
		{"HTTP 500", http.StatusInternalServerError, true, "HTTP 500", false},
		{"HTTP 302", http.StatusFound, true, "HTTP 302", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
			}))
			t.Cleanup(srv.Close)
			_, orgID, sender := newStoreSender(t, srv.URL, true)
			res, err := sender.Send(context.Background(), outbox.SendMessage{
				OrgID: orgID, Channel: "webhook", Body: `{"a":1}`,
				Data: map[string]any{"event_id": "evt_1", "livemode": false},
			})
			if tc.wantOK {
				if err != nil {
					t.Fatal(err)
				}
				if res.ProviderMessageID != "evt_1" {
					t.Fatalf("provider id = %q", res.ProviderMessageID)
				}
				return
			}
			if err == nil {
				t.Fatal("esperaba error")
			}
			if outbox.IsRetryable(err) != tc.wantRetry {
				t.Fatalf("retryable=%v err=%v", outbox.IsRetryable(err), err)
			}
			if tc.wantSubstr != "" && !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}

func TestSender_DireccionCorregidaEntreIntentos(t *testing.T) {
	var hits1, hits2 atomic.Int32
	s1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits1.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(s1.Close)
	s2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits2.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(s2.Close)

	store, orgID, sender := newStoreSender(t, s1.URL, true)
	msg := outbox.SendMessage{
		OrgID: orgID, Channel: "webhook", Body: `{}`,
		Data: map[string]any{"event_id": "evt_fix", "livemode": false},
	}
	if _, err := sender.Send(context.Background(), msg); err == nil || !outbox.IsRetryable(err) {
		t.Fatalf("primer intento: %v", err)
	}
	if _, _, err := store.Save(context.Background(), orgID, false, s2.URL, true); err != nil {
		t.Fatal(err)
	}
	if _, err := sender.Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if hits1.Load() != 1 || hits2.Load() != 1 {
		t.Fatalf("hits1=%d hits2=%d", hits1.Load(), hits2.Load())
	}
}

func TestSender_DeshabilitadoConEntregasPendientes(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	store, orgID, sender := newStoreSender(t, srv.URL, true)
	if err := store.SetEnabled(context.Background(), orgID, false, false); err != nil {
		t.Fatal(err)
	}
	_, err := sender.Send(context.Background(), outbox.SendMessage{
		OrgID: orgID, Body: `{}`,
		Data: map[string]any{"event_id": "evt_x", "livemode": false},
	})
	if err == nil || outbox.IsRetryable(err) {
		t.Fatalf("esperaba PermanentError, got %v", err)
	}
	if hits.Load() != 0 {
		t.Fatal("no debió hacerse petición")
	}
}

func TestSender_Registros(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	store, orgID, sender := newStoreSender(t, srv.URL+"/hooks/secret-path?token=abc", true)
	ep, ok, err := store.Get(context.Background(), orgID, false)
	if err != nil || !ok {
		t.Fatal(err)
	}
	plain := webhook.FormatSecret(ep.Secret)
	_, _ = sender.Send(context.Background(), outbox.SendMessage{
		OrgID: orgID, Body: `{}`,
		Data: map[string]any{"event_id": "evt_log", "livemode": false},
	})
	logs := buf.String()
	if strings.Contains(logs, plain) || strings.Contains(logs, "v1,") {
		t.Fatalf("logs contienen secreto o firma: %s", logs)
	}
	if strings.Contains(logs, "/hooks/secret-path") || strings.Contains(logs, "token=abc") {
		t.Fatalf("logs contienen ruta o consulta: %s", logs)
	}
}

func newStoreSender(t *testing.T, rawURL string, enabled bool) (*webhook.Store, string, *webhook.Sender) {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	store := webhook.NewStore(db, box)
	orgID, _ := testdb.SeedOrg(t, db)
	if _, _, err := store.Save(context.Background(), orgID, false, rawURL, enabled); err != nil {
		t.Fatal(err)
	}
	deliver := webhook.NewDeliverer(webhook.DelivererOptions{AllowPrivate: true})
	return store, orgID, webhook.NewSender(store, deliver)
}
