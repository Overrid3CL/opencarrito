package catalog

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// Service implementa la sincronización y la lectura del catálogo.
type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// SetClock reemplaza el reloj (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Sync reemplaza el catálogo activo de sc.OrgID. products ya viene validado.
func (s *Service) Sync(ctx context.Context, sc scope.Scope, products []Product) (SyncResult, error) {
	now := s.now().UTC()
	tx, err := s.repo.begin(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('catalog:' || $1))`, sc.OrgID); err != nil {
		return SyncResult{}, err
	}
	existing, err := s.repo.loadAll(ctx, tx, sc.OrgID)
	if err != nil {
		return SyncResult{}, err
	}
	plan := classify(existing, products)
	if err := s.repo.upsert(ctx, tx, sc.OrgID, now, plan.write); err != nil {
		return SyncResult{}, err
	}
	ids := make([]string, len(products))
	for i, p := range products {
		ids[i] = p.ID
	}
	if err := s.repo.archiveExcept(ctx, tx, sc.OrgID, now, ids); err != nil {
		return SyncResult{}, err
	}
	if err := s.repo.insertSync(ctx, tx, sc.OrgID, sc.APIKeyID, now, plan.result); err != nil {
		return SyncResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SyncResult{}, err
	}
	return plan.result, nil
}

type syncPlan struct {
	write  []Product
	result SyncResult
}

func classify(existing map[string]Product, incoming []Product) syncPlan {
	seen := map[string]bool{}
	var plan syncPlan
	for _, p := range incoming {
		seen[p.ID] = true
		prev, ok := existing[p.ID]
		switch {
		case !ok:
			plan.result.Created++
			plan.write = append(plan.write, p)
		case prev.ArchivedAt != nil || !sameProduct(prev, p):
			plan.result.Updated++
			plan.write = append(plan.write, p)
		default:
			plan.result.Unchanged++
		}
	}
	for id, prev := range existing {
		if prev.ArchivedAt == nil && !seen[id] {
			plan.result.Archived++
		}
	}
	plan.result.Total = len(incoming)
	return plan
}

func sameProduct(a, b Product) bool {
	if a.Name != b.Name || a.Price != b.Price || a.URL != b.URL || a.ImageURL != b.ImageURL || a.Description != b.Description || a.WeightGrams != b.WeightGrams {
		return false
	}
	if !sameOptions(a.Options, b.Options) {
		return false
	}
	switch {
	case a.MaxQuantity == nil && b.MaxQuantity == nil:
		return true
	case a.MaxQuantity == nil || b.MaxQuantity == nil:
		return false
	default:
		return *a.MaxQuantity == *b.MaxQuantity
	}
}

// sameOptions compara opciones y valores con su orden: reordenar es un cambio.
func sameOptions(a, b []Option) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name || !slices.Equal(a[i].Values, b[i].Values) {
			return false
		}
	}
	return true
}

// List devuelve el catálogo ordenado por identificador.
func (s *Service) List(ctx context.Context, orgID string, includeArchived bool) ([]Product, error) {
	return s.repo.list(ctx, orgID, includeArchived)
}

// FindActive devuelve los productos activos entre ids, indexados por id.
// Los desconocidos o archivados no están en el mapa.
func (s *Service) FindActive(ctx context.Context, orgID string, ids []string) (map[string]Product, error) {
	return s.repo.findActive(ctx, orgID, ids)
}

// Search es el listado paginado del panel. status es active, archived o all.
func (s *Service) Search(ctx context.Context, orgID, q, status string, page int) (Page, error) {
	if page < 1 {
		page = 1
	}
	if status != "archived" && status != "all" {
		status = "active"
	}
	items, total, err := s.repo.search(ctx, orgID, q, status, page, pageSize)
	if err != nil {
		return Page{}, err
	}
	last, err := s.repo.lastSync(ctx, orgID)
	if err != nil {
		return Page{}, err
	}
	return Page{
		Items: items, Total: total, Page: page, PageSize: pageSize,
		Query: strings.TrimSpace(q), Status: status, LastSync: last,
	}, nil
}
