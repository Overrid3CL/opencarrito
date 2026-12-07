package search

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeSource struct {
	key, label string
	hits       []Hit
	err        error
	block      bool // ignora ctx y no vuelve (simula una fuente colgada)
	boom       bool
	calls      atomic.Int32
	gotLimit   atomic.Int64
	gotQuery   atomic.Value
}

func (f *fakeSource) Key() string   { return f.key }
func (f *fakeSource) Label(context.Context) string { return f.label }
func (f *fakeSource) Search(_ context.Context, q string, limit int) ([]Hit, error) {
	f.calls.Add(1)
	f.gotLimit.Store(int64(limit))
	f.gotQuery.Store(q)
	if f.boom {
		panic("fuente rota")
	}
	if f.block {
		select {}
	}
	return f.hits, f.err
}

func hits(prefix string, n int) []Hit {
	out := make([]Hit, n)
	for i := range out {
		out[i] = Hit{ID: strconv.Itoa(i), Title: prefix + strconv.Itoa(i), Href: "/x/" + strconv.Itoa(i)}
	}
	return out
}

func newSvc(t *testing.T, srcs ...Source) *Service {
	t.Helper()
	s := NewService()
	for _, src := range srcs {
		if err := s.Register(src); err != nil {
			t.Fatalf("register: %v", err)
		}
	}
	return s
}

func TestQuery_AgregaGruposEnOrdenDeRegistro(t *testing.T) {
	a := &fakeSource{key: "a", label: "A", hits: hits("a", 2)}
	b := &fakeSource{key: "b", label: "B", hits: hits("b", 1)}
	got := newSvc(t, a, b).Query(context.Background(), "  hola ")

	if got.Query != "hola" {
		t.Errorf("query normalizada: %q", got.Query)
	}
	if len(got.Groups) != 2 || got.Groups[0].Key != "a" || got.Groups[1].Key != "b" {
		t.Fatalf("grupos: %+v", got.Groups)
	}
	if got.Groups[0].Label != "A" || len(got.Groups[0].Hits) != 2 {
		t.Errorf("grupo a: %+v", got.Groups[0])
	}
	if got.Empty() || len(got.Failed) != 0 {
		t.Errorf("empty=%v failed=%v", got.Empty(), got.Failed)
	}
	if a.gotQuery.Load() != "hola" {
		t.Errorf("la fuente debe recibir la query recortada: %v", a.gotQuery.Load())
	}
}

func TestQuery_PropagaYAplicaElLimitePorFuente(t *testing.T) {
	// La fuente se pasa de largo: el servicio igual recorta.
	a := &fakeSource{key: "a", label: "A", hits: hits("a", 12)}
	got := newSvc(t, a).Query(context.Background(), "hola")

	if a.gotLimit.Load() != MaxPerSource {
		t.Errorf("limite propagado: %d", a.gotLimit.Load())
	}
	if len(got.Groups[0].Hits) != MaxPerSource {
		t.Errorf("recorte: %d", len(got.Groups[0].Hits))
	}
}

func TestQuery_UnaFuenteQueFallaNoTumbaElResto(t *testing.T) {
	ok := &fakeSource{key: "ok", label: "OK", hits: hits("ok", 1)}
	bad := &fakeSource{key: "bad", label: "Bad", err: errors.New("db caída")}
	got := newSvc(t, bad, ok).Query(context.Background(), "hola")

	if len(got.Groups) != 1 || got.Groups[0].Key != "ok" {
		t.Fatalf("grupos: %+v", got.Groups)
	}
	if len(got.Failed) != 1 || got.Failed[0] != "bad" {
		t.Fatalf("failed: %v", got.Failed)
	}
}

func TestQuery_UnPanicoEnUnaFuenteSeAisla(t *testing.T) {
	ok := &fakeSource{key: "ok", label: "OK", hits: hits("ok", 1)}
	boom := &fakeSource{key: "boom", label: "Boom", boom: true}
	got := newSvc(t, boom, ok).Query(context.Background(), "hola")

	if len(got.Groups) != 1 || len(got.Failed) != 1 || got.Failed[0] != "boom" {
		t.Fatalf("groups=%+v failed=%v", got.Groups, got.Failed)
	}
}

func TestQuery_TimeoutNoRetieneLaRespuesta(t *testing.T) {
	ok := &fakeSource{key: "ok", label: "OK", hits: hits("ok", 1)}
	slow := &fakeSource{key: "slow", label: "Slow", block: true}
	s := newSvc(t, slow, ok)
	s.SetTimeout(50 * time.Millisecond)

	start := time.Now()
	got := s.Query(context.Background(), "hola")
	if time.Since(start) > 2*time.Second {
		t.Fatalf("la búsqueda debía cortar por timeout, tardó %s", time.Since(start))
	}
	if len(got.Failed) != 1 || got.Failed[0] != "slow" {
		t.Fatalf("failed: %v", got.Failed)
	}
	// La fuente rápida igual responde: el timeout vence sobre el contexto
	// compartido, así que puede quedar fuera si tardó; solo exigimos coherencia.
	for _, g := range got.Groups {
		if g.Key == "slow" {
			t.Fatal("la fuente colgada no puede aportar grupo")
		}
	}
}

func TestQuery_ConsultaCortaNoLlamaAFuentes(t *testing.T) {
	a := &fakeSource{key: "a", label: "A", hits: hits("a", 1)}
	s := newSvc(t, a)
	for _, q := range []string{"", " ", "a", "  a  "} {
		got := s.Query(context.Background(), q)
		if !got.Empty() || got.Groups == nil || got.Failed == nil {
			t.Errorf("%q: %+v (los slices nunca deben ser nil)", q, got)
		}
	}
	if a.calls.Load() != 0 {
		t.Errorf("fuentes llamadas: %d", a.calls.Load())
	}
}

func TestQuery_TopaElLargoDeLaConsulta(t *testing.T) {
	a := &fakeSource{key: "a", label: "A", hits: hits("a", 1)}
	newSvc(t, a).Query(context.Background(), strings.Repeat("ñ", MaxQueryLen*3))
	if got := len([]rune(a.gotQuery.Load().(string))); got != MaxQueryLen {
		t.Fatalf("largo recibido: %d runas", got)
	}
}

func TestQuery_SinFuentesDevuelveVacio(t *testing.T) {
	got := NewService().Query(context.Background(), "hola")
	if !got.Empty() || got.Groups == nil {
		t.Fatalf("%+v", got)
	}
}

func TestRegister_RechazaDuplicadosYFuentesSinClave(t *testing.T) {
	s := NewService()
	if err := s.Register(&fakeSource{key: "a"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Register(&fakeSource{key: "a"}); !errors.Is(err, ErrDuplicateSource) {
		t.Errorf("duplicada: %v", err)
	}
	if err := s.Register(&fakeSource{key: " "}); err == nil {
		t.Error("clave vacía debe fallar")
	}
	if err := s.Register(nil); err == nil {
		t.Error("nil debe fallar")
	}
	defer func() {
		if recover() == nil {
			t.Error("MustRegister con duplicada debe entrar en pánico")
		}
	}()
	s.MustRegister(&fakeSource{key: "a"})
}

func TestSetTimeout_ValorInvalidoVuelveAlDefecto(t *testing.T) {
	s := NewService()
	s.SetTimeout(-1)
	if s.timeout != DefaultTimeout {
		t.Fatalf("timeout: %s", s.timeout)
	}
}

func TestNew_CableaServicioYHandler(t *testing.T) {
	f := New()
	if f.Service == nil || f.Handler == nil || f.Handler.svc != f.Service {
		t.Fatalf("%+v", f)
	}
}
