package assistant

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// memRepo es un repositorio en memoria que respeta el aislamiento por
// organización igual que el de Postgres (la org sale del contexto).
type memRepo struct {
	mu   sync.Mutex
	rows []UsageRecord
	// failInsert simula un fallo de escritura del registro de uso.
	failInsert bool
}

func (m *memRepo) InsertUsage(ctx context.Context, rec UsageRecord) error {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return err
	}
	if m.failInsert {
		return errors.New("db down")
	}
	rec.OrgID, rec.UserID = sc.OrgID, sc.UserID
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows = append(m.rows, rec)
	return nil
}

func (m *memRepo) CountUsage(ctx context.Context, from, to time.Time) (int, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, r := range m.rows {
		if r.OrgID == sc.OrgID && !r.CreatedAt.Before(from) && r.CreatedAt.Before(to) {
			n++
		}
	}
	return n, nil
}

type stubSource struct {
	uc    UseCase
	c     Context
	err   error
	calls int
}

func (s *stubSource) UseCase() UseCase { return s.uc }
func (s *stubSource) Context(context.Context, string) (Context, error) {
	s.calls++
	return s.c, s.err
}

type stubLLM struct {
	resp  Response
	err   error
	calls int
	last  Request
}

func (l *stubLLM) Complete(_ context.Context, req Request) (Response, error) {
	l.calls++
	l.last = req
	return l.resp, l.err
}

type errCap struct{}

func (errCap) MonthlyCap(context.Context, string) (int, error) {
	return 0, errors.New("plan lookup failed")
}

func ctxFor(orgID, userID string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleAdmin})
}

var fixedNow = time.Date(2026, time.March, 15, 12, 0, 0, 0, time.UTC)

type fixture struct {
	svc  *Service
	repo *memRepo
	llm  *stubLLM
	src  *stubSource
}

func newFixture(t *testing.T, cap CapProvider) fixture {
	t.Helper()
	repo := &memRepo{}
	llm := &stubLLM{resp: Response{Text: "  borrador  ", InputTokens: 10, OutputTokens: 5}}
	src := &stubSource{uc: UseCaseClientSummary, c: Context{Sections: []Section{{Heading: "Cliente", Lines: []string{"Nombre: Ana"}}}}}
	svc := NewService(repo, ServiceOptions{LLM: llm, Caps: cap, Clock: func() time.Time { return fixedNow }})
	svc.RegisterSource(src)
	return fixture{svc: svc, repo: repo, llm: llm, src: src}
}

func TestService_GenerateRecordsUsageAndReturnsDraft(t *testing.T) {
	f := newFixture(t, FixedCap(0))
	d, err := f.svc.Generate(ctxFor("o1", "u1"), UseCaseClientSummary, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if d.Text != "borrador" || d.Disclaimer == "" {
		t.Fatalf("draft: %+v", d)
	}
	if len(f.repo.rows) != 1 {
		t.Fatalf("usage rows = %d", len(f.repo.rows))
	}
	r := f.repo.rows[0]
	if r.OrgID != "o1" || r.UserID != "u1" || r.UseCase != "client_summary" || r.InputTokens != 10 || r.OutputTokens != 5 {
		t.Fatalf("usage: %+v", r)
	}
	if f.llm.last.UseCase != UseCaseClientSummary || f.llm.last.System == "" || !strings.Contains(f.llm.last.Prompt, "Nombre: Ana") || f.llm.last.MaxTokens != defaultServiceMaxTokens {
		t.Fatalf("request: %+v", f.llm.last)
	}
}

func TestService_Disabled(t *testing.T) {
	repo := &memRepo{}
	svc := NewService(repo, ServiceOptions{})
	svc.RegisterSource(&stubSource{uc: UseCaseClientSummary})
	if svc.Enabled() {
		t.Fatal("no LLM must mean disabled")
	}
	if _, err := svc.Generate(ctxFor("o1", "u1"), UseCaseClientSummary, "c1"); !errors.Is(err, ErrDisabled) {
		t.Fatalf("err=%v", err)
	}
	if st, err := svc.Status(ctxFor("o1", "u1")); err != nil || st.Enabled {
		t.Fatalf("status=%+v err=%v", st, err)
	}
	var nilSvc *Service
	if nilSvc.Enabled() {
		t.Fatal("nil service must be disabled")
	}
}

func TestService_MonthlyCap(t *testing.T) {
	f := newFixture(t, FixedCap(2))
	ctx := ctxFor("o1", "u1")
	for i := 0; i < 2; i++ {
		if _, err := f.svc.Generate(ctx, UseCaseClientSummary, "c1"); err != nil {
			t.Fatalf("use %d: %v", i, err)
		}
	}
	callsBefore := f.llm.calls
	if _, err := f.svc.Generate(ctx, UseCaseClientSummary, "c1"); !errors.Is(err, ErrCapReached) {
		t.Fatalf("third use: err=%v", err)
	}
	if f.llm.calls != callsBefore || f.src.calls != 2 {
		t.Error("a capped request must not build context nor call the provider")
	}
	// El tope es por organización: otra organización conserva su cupo.
	if _, err := f.svc.Generate(ctxFor("o2", "u2"), UseCaseClientSummary, "c9"); err != nil {
		t.Fatalf("other org must not be capped: %v", err)
	}
	st, err := f.svc.Status(ctx)
	if err != nil || st != (Status{Enabled: true, Limit: 2, Used: 2}) {
		t.Fatalf("status=%+v err=%v", st, err)
	}
}

func TestService_CapResetsNextMonth(t *testing.T) {
	f := newFixture(t, FixedCap(1))
	ctx := ctxFor("o1", "u1")
	if _, err := f.svc.Generate(ctx, UseCaseClientSummary, "c1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Generate(ctx, UseCaseClientSummary, "c1"); !errors.Is(err, ErrCapReached) {
		t.Fatalf("err=%v", err)
	}
	f.svc.clock = func() time.Time { return fixedNow.AddDate(0, 1, 0) }
	if _, err := f.svc.Generate(ctx, UseCaseClientSummary, "c1"); err != nil {
		t.Fatalf("new month must reset the cap: %v", err)
	}
}

func TestService_CapProviderErrorFailsClosed(t *testing.T) {
	f := newFixture(t, errCap{})
	if _, err := f.svc.Generate(ctxFor("o1", "u1"), UseCaseClientSummary, "c1"); err == nil {
		t.Fatal("a failing cap lookup must block the call")
	}
	if f.llm.calls != 0 {
		t.Error("provider must not be called")
	}
}

func TestService_Validation(t *testing.T) {
	f := newFixture(t, nil)
	ctx := ctxFor("o1", "u1")
	if _, err := f.svc.Generate(ctx, "inexistente", "c1"); !errors.Is(err, ErrInvalidUseCase) {
		t.Errorf("unknown use case: %v", err)
	}
	empty := NewService(&memRepo{}, ServiceOptions{LLM: &stubLLM{}})
	if _, err := empty.Generate(ctx, UseCaseClientSummary, "c1"); !errors.Is(err, ErrInvalidUseCase) {
		t.Errorf("use case without source: %v", err)
	}
	if _, err := f.svc.Generate(ctx, UseCaseClientSummary, "  "); !errors.Is(err, ErrReferenceRequired) {
		t.Errorf("blank reference: %v", err)
	}
	if _, err := f.svc.Generate(context.Background(), UseCaseClientSummary, "c1"); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("no user: %v", err)
	}
	noOrg := authctx.WithUser(context.Background(), authctx.User{ID: "u1"})
	if _, err := f.svc.Generate(noOrg, UseCaseClientSummary, "c1"); !errors.Is(err, ErrOrgRequired) {
		t.Errorf("no org: %v", err)
	}
	if f.llm.calls != 0 || len(f.repo.rows) != 0 {
		t.Error("invalid requests must not reach the provider nor record usage")
	}
}

func TestService_SourceErrorIsPropagatedWithoutUsage(t *testing.T) {
	f := newFixture(t, nil)
	f.src.err = ErrNotFound
	if _, err := f.svc.Generate(ctxFor("o1", "u1"), UseCaseClientSummary, "c1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err=%v", err)
	}
	if f.llm.calls != 0 || len(f.repo.rows) != 0 {
		t.Error("no provider call nor usage on a missing resource")
	}
}

func TestService_ProviderFailureMapsAndDoesNotCountUsage(t *testing.T) {
	f := newFixture(t, FixedCap(1))
	f.llm.err = NewRetryableError(errors.New("429"))
	ctx := ctxFor("o1", "u1")
	_, err := f.svc.Generate(ctx, UseCaseClientSummary, "c1")
	var up *UpstreamError
	if !errors.As(err, &up) || !up.Retryable {
		t.Fatalf("err=%v", err)
	}
	f.llm.err = NewPermanentError(errors.New("400"))
	if _, err = f.svc.Generate(ctx, UseCaseClientSummary, "c1"); !errors.As(err, &up) || up.Retryable {
		t.Fatalf("err=%v", err)
	}
	if len(f.repo.rows) != 0 {
		t.Fatal("failed calls must not consume the monthly cap")
	}
}

func TestService_UsageWriteFailureStillReturnsDraft(t *testing.T) {
	f := newFixture(t, nil)
	f.repo.failInsert = true
	d, err := f.svc.Generate(ctxFor("o1", "u1"), UseCaseClientSummary, "c1")
	if err != nil || d.Text == "" {
		t.Fatalf("draft=%+v err=%v", d, err)
	}
}

func TestPeriodBounds(t *testing.T) {
	s, e := periodBounds(time.Date(2026, time.December, 31, 23, 59, 0, 0, time.FixedZone("x", -3*3600)))
	if !s.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) || !e.Equal(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("bounds %v %v", s, e)
	}
}

func TestFixedCap(t *testing.T) {
	if n, _ := FixedCap(7).MonthlyCap(context.Background(), "o"); n != 7 {
		t.Errorf("cap = %d", n)
	}
	if n, _ := FixedCap(-3).MonthlyCap(context.Background(), "o"); n != 0 {
		t.Errorf("negative cap must mean no cap, got %d", n)
	}
}
