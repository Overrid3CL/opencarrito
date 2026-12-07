package search

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// DefaultTimeout es el tiempo máximo que espera una búsqueda completa: el
// desplegable prefiere mostrar media respuesta a quedarse colgado por una
// fuente lenta.
const DefaultTimeout = 3 * time.Second

// ErrDuplicateSource se devuelve al registrar dos fuentes con la misma clave.
var ErrDuplicateSource = errors.New("search: fuente duplicada")

// Service agrega las fuentes registradas.
type Service struct {
	mu      sync.RWMutex
	sources []Source
	timeout time.Duration
}

// NewService crea el servicio con el timeout por defecto.
func NewService() *Service { return &Service{timeout: DefaultTimeout} }

// SetTimeout cambia el tiempo máximo de una búsqueda (<= 0 deja el valor por
// defecto).
func (s *Service) SetTimeout(d time.Duration) {
	if d <= 0 {
		d = DefaultTimeout
	}
	s.mu.Lock()
	s.timeout = d
	s.mu.Unlock()
}

// Register agrega una fuente. El orden de registro es el orden de los grupos.
func (s *Service) Register(src Source) error {
	if src == nil || strings.TrimSpace(src.Key()) == "" {
		return errors.New("search: fuente sin clave")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.sources {
		if existing.Key() == src.Key() {
			return fmt.Errorf("%w: %q", ErrDuplicateSource, src.Key())
		}
	}
	s.sources = append(s.sources, src)
	return nil
}

// MustRegister es Register para el cableado de arranque: una clave duplicada es
// un error de programación.
func (s *Service) MustRegister(src Source) {
	if err := s.Register(src); err != nil {
		panic(err)
	}
}

type outcome struct {
	hits []Hit
	err  error
}

// Query busca el término en todas las fuentes.
//
// Las fuentes salen en paralelo porque son independientes y pegan a tablas
// distintas: en serie, el desplegable esperaría la suma. Cada una falla por
// separado (error, pánico o timeout) y queda en Results.Failed; media búsqueda
// es más útil que un error. Una consulta más corta que MinQueryLen no llama a
// ninguna fuente.
func (s *Service) Query(ctx context.Context, raw string) Results {
	out := Results{Groups: []Group{}, Failed: []string{}}

	q := normalizeQuery(raw)
	out.Query = q
	if len([]rune(q)) < MinQueryLen {
		return out
	}

	s.mu.RLock()
	sources := append([]Source(nil), s.sources...)
	timeout := s.timeout
	s.mu.RUnlock()
	if len(sources) == 0 {
		return out
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	outcomes := make([]outcome, len(sources))
	var wg sync.WaitGroup
	for i, src := range sources {
		wg.Add(1)
		go func(i int, src Source) {
			defer wg.Done()
			// Cada goroutine escribe en su propia posición: sin carrera.
			outcomes[i] = runSource(ctx, src, q)
		}(i, src)
	}
	wg.Wait()

	for i, src := range sources {
		o := outcomes[i]
		if o.err != nil {
			slog.Warn("search: source failed", "source", src.Key(), "err", o.err)
			out.Failed = append(out.Failed, src.Key())
			continue
		}
		hits := o.hits
		if len(hits) == 0 {
			continue
		}
		if len(hits) > MaxPerSource {
			hits = hits[:MaxPerSource]
		}
		out.Groups = append(out.Groups, Group{Key: src.Key(), Label: src.Label(ctx), Hits: hits})
	}
	return out
}

// runSource ejecuta una fuente aislando su fallo: un pánico se convierte en
// error y una fuente que ignora ctx no retiene la respuesta más allá del
// timeout.
func runSource(ctx context.Context, src Source, q string) outcome {
	done := make(chan outcome, 1)
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				done <- outcome{err: fmt.Errorf("panic: %v", rec)}
			}
		}()
		hits, err := src.Search(ctx, q, MaxPerSource)
		done <- outcome{hits: hits, err: err}
	}()
	select {
	case o := <-done:
		return o
	case <-ctx.Done():
		return outcome{err: ctx.Err()}
	}
}

// normalizeQuery recorta espacios y topa el largo en MaxQueryLen runas.
func normalizeQuery(raw string) string {
	q := strings.TrimSpace(raw)
	if r := []rune(q); len(r) > MaxQueryLen {
		q = strings.TrimSpace(string(r[:MaxQueryLen]))
	}
	return q
}
