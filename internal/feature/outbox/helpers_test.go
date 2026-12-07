package outbox_test

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

// env abre la BD de tests con el catálogo completo y siembra una organización
// (se borra al terminar y arrastra sus mensajes por ON DELETE CASCADE).
type env struct {
	db    *sql.DB
	repo  *outbox.Repository
	orgID string
	user  string
}

var migrateOnce sync.Once

func setup(t *testing.T) env {
	t.Helper()
	db := testdb.OpenTest(t)
	var merr error
	migrateOnce.Do(func() { merr = database.RunMigrations(db, migrateall.Catalog(db)) })
	if merr != nil {
		t.Fatalf("migrations: %v", merr)
	}
	org, user := testdb.SeedOrg(t, db)
	return env{db: db, repo: outbox.NewRepository(db), orgID: org, user: user}
}

// enqueue encola un mensaje de log con clave única y devuelve su id.
func (e env) enqueue(t *testing.T, channel string) string {
	t.Helper()
	id, created, err := outbox.Enqueue(context.Background(), e.db, outbox.Message{
		OrgID: e.orgID, Channel: channel, Recipient: "ana@example.cl", Subject: "Hola", Body: "cuerpo secreto",
		IdempotencyKey: "k-" + uuid.NewString(),
	})
	if err != nil || !created {
		t.Fatalf("enqueue: created=%v err=%v", created, err)
	}
	return id
}

func (e env) get(t *testing.T, id string) outbox.Record {
	t.Helper()
	rec, err := e.repo.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get %s: %v", id, err)
	}
	return rec
}

// recSender cuenta los envíos por id de mensaje y delega en fn (opcional).
type recSender struct {
	mu    sync.Mutex
	calls map[string]int
	fn    func(msg outbox.SendMessage) error
}

func newRecSender(fn func(msg outbox.SendMessage) error) *recSender {
	return &recSender{calls: map[string]int{}, fn: fn}
}

func (s *recSender) Send(_ context.Context, msg outbox.SendMessage) (outbox.SendResult, error) {
	s.mu.Lock()
	s.calls[msg.ID]++
	s.mu.Unlock()
	if s.fn != nil {
		if err := s.fn(msg); err != nil {
			return outbox.SendResult{}, err
		}
	}
	return outbox.SendResult{ProviderMessageID: "prov-" + msg.ID}, nil
}

func (s *recSender) count(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls[id]
}

// registry arma un Registry con un Sender para el canal dado.
func registry(t *testing.T, channel string, s outbox.Sender) *outbox.Registry {
	t.Helper()
	reg := outbox.NewRegistry()
	if err := reg.Register(channel, s); err != nil {
		t.Fatal(err)
	}
	return reg
}

// fakeClock es un reloj manual y seguro para concurrencia.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *fakeClock { return &fakeClock{t: time.Now().UTC().Truncate(time.Microsecond)} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}
