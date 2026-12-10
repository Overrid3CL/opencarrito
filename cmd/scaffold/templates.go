package main

// Plantillas del feature que genera `make feature NAME=foo`. El feature nace seguro
// para multitenancy: modelo con OrgID, repositorio que recibe scope.Scope y filtra por
// org_id en el SQL, servicio que usa scope.RequireOrg, tabla con FK a organizations y
// un test de aislamiento cruzado entre dos organizaciones.

const modelTmpl = `package {{.Name}}

import "time"

// {{.Title}} es un recurso de tenant: pertenece a una organización (OrgID) y nunca
// debe leerse ni escribirse sin filtrar por ella.
type {{.Title}} struct {
	ID        string
	OrgID     string
	CreatedAt time.Time
}
`

const repoTmpl = `package {{.Name}}

import (
	"context"
	"errors"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// ErrNotFound se devuelve tanto si el registro no existe como si pertenece a otra
// organización: nunca se distinguen ambos casos (no se filtra existencia entre tenants).
var ErrNotFound = errors.New("{{.Name}} not found")

// Repository: TODA operación recibe el scope.Scope de la organización activa y el SQL
// filtra por org_id. Las operaciones por id (Get/Update/Delete) también filtran por
// org_id en el WHERE: nunca solo por id.
type Repository interface {
	List(ctx context.Context, sc scope.Scope) ([]{{.Title}}, error)
	Get(ctx context.Context, sc scope.Scope, id string) ({{.Title}}, error)
	Create(ctx context.Context, sc scope.Scope) ({{.Title}}, error)
}
`

const repoPostgresTmpl = `package {{.Name}}

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) List(ctx context.Context, sc scope.Scope) ([]{{.Title}}, error) {
	// Fechas: parámetros time.Time (UTC) y Scan a time.Time / sql.NullTime; nunca strings.
	rows, err := r.db.QueryContext(ctx,
		` + "`SELECT id, org_id, created_at FROM {{.Plural}} WHERE org_id = $1 ORDER BY created_at DESC`" + `,
		sc.OrgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []{{.Title}}{}
	for rows.Next() {
		var it {{.Title}}
		if err := rows.Scan(&it.ID, &it.OrgID, &it.CreatedAt); err != nil {
			return nil, err
		}
		it.CreatedAt = it.CreatedAt.UTC()
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *postgresRepository) Get(ctx context.Context, sc scope.Scope, id string) ({{.Title}}, error) {
	var it {{.Title}}
	// El filtro por org_id va en el SQL, no en el handler: un id de otra organización
	// no coincide y se responde igual que un id inexistente.
	err := r.db.QueryRowContext(ctx,
		` + "`SELECT id, org_id, created_at FROM {{.Plural}} WHERE org_id = $1 AND id = $2`" + `,
		sc.OrgID, id).Scan(&it.ID, &it.OrgID, &it.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return {{.Title}}{}, ErrNotFound
	}
	if err != nil {
		return {{.Title}}{}, err
	}
	it.CreatedAt = it.CreatedAt.UTC()
	return it, nil
}

func (r *postgresRepository) Create(ctx context.Context, sc scope.Scope) ({{.Title}}, error) {
	// org_id sale SIEMPRE del scope (organización activa), nunca del payload del request.
	it := {{.Title}}{ID: uuid.NewString(), OrgID: sc.OrgID, CreatedAt: time.Now().UTC()}
	_, err := r.db.ExecContext(ctx,
		` + "`INSERT INTO {{.Plural}} (id, org_id, created_at) VALUES ($1, $2, $3)`" + `,
		it.ID, it.OrgID, it.CreatedAt)
	if err != nil {
		return {{.Title}}{}, err
	}
	return it, nil
}
`

const serviceTmpl = `package {{.Name}}

import (
	"context"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Cada método resuelve el scope con scope.RequireOrg: falla (scope.ErrUnauthorized /
// scope.ErrNoActiveOrg) si no hay usuario u organización activa, en vez de consultar
// sin filtro de tenant.

func (s *Service) List(ctx context.Context) ([]{{.Title}}, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, sc)
}

func (s *Service) Get(ctx context.Context, id string) ({{.Title}}, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return {{.Title}}{}, err
	}
	return s.repo.Get(ctx, sc, id)
}

// Auditoría (opcional): para que una acción aparezca en Configuración -> Auditoría,
// agrega al Service el campo audit *audit.Recorder (internal/platform/audit), pásalo
// desde la función New del feature (audit.NewRecorder(db)) y registra el evento tras el
// cambio con una sola línea; organización, actor, impersonación e IP salen del contexto:
//
//	s.audit.Record(ctx, audit.Entry{Action: audit.Action{{.Title}}Created, EntityType: "{{.Name}}", EntityID: it.ID})
//
// Declara la constante en internal/platform/audit/actions.go (y en AllActions) y su
// etiqueta en español en web/lib/audit.ts. Ver docs/auditoria.md.
func (s *Service) Create(ctx context.Context) ({{.Title}}, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return {{.Title}}{}, err
	}
	return s.repo.Create(ctx, sc)
}
`

const handlerTmpl = `package {{.Name}}

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	gonertia "github.com/romsar/gonertia/v2"
)

type Handler struct {
	svc *Service
	cfg config.Config
}

func NewHandler(svc *Service, cfg config.Config) *Handler {
	return &Handler{svc: svc, cfg: cfg}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.List(r.Context())
	if err != nil {
		inertia.RenderServerError(w, r)
		return
	}
	_ = inertia.Render(w, r, "{{.Title}}s/Index", gonertia.Props{"items": toDTOList(items)})
}
`

const routesTmpl = `package {{.Name}}

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes monta las rutas del feature. Regístralo en router.go DENTRO del grupo
// protegido por appmw.RequireActiveOrg (junto a home, catalog y order): así ningún handler se
// ejecuta sin organización activa validada.
//
// Cada ruta se protege con appmw.RequirePermission(<clave>), no comparando roles. Las
// claves están en permissions.go y hay que repartirlas entre los roles de sistema en
// internal/platform/permission/legacy.go (sin eso solo el owner las tiene).
func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/{{.Plural}}", func(r chi.Router) {
		r.With(appmw.RequirePermission(PermView)).Get("/", h.List)
		// Mutaciones: r.With(appmw.RequirePermission(PermManage)).Post("/", h.Create)
	})
}
`

const permissionsTmpl = `package {{.Name}}

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// Claves de permiso del feature. El formato es <feature>.<acción>.
const (
	PermView   = "{{.Name}}.view"
	PermManage = "{{.Name}}.manage"
)

// init publica las claves en el registro central. Las etiquetas son para personas
// (español). Después, decide qué roles de sistema las tienen en
// internal/platform/permission/legacy.go: legacyAdminKeys para admin (el owner tiene
// todas las registradas) y legacyMemberKeys para member. Si se te olvida, el test
// TestSystemRoleKeysMatchRegistry (internal/platform/server) falla.
func init() {
	permission.Register(
		permission.Definition{Key: PermView, Label: "Ver {{.Plural}}", Group: "{{.Name}}", GroupLabel: "{{.Title}}"},
		permission.Definition{Key: PermManage, Label: "Administrar {{.Plural}}", Group: "{{.Name}}", GroupLabel: "{{.Title}}"},
	)
}
`

const factoryTmpl = `package {{.Name}}

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/001_init.sql
var migration001 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "{{.Name}}-001", Name: "{{.Name}}_init", SQL: migration001},
	}
}

func New(db *sql.DB, cfg config.Config) (*Handler, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	repo := NewPostgresRepository(db)
	return NewHandler(NewService(repo), cfg), nil
}
`

const migrationTmpl = `-- TODO: schema for {{.Name}}
-- Convención: toda fecha/hora es TIMESTAMPTZ (DATE solo para días calendario).
-- Desde Go pasa time.Time en UTC como parámetro y escanea a time.Time / sql.NullTime.
CREATE TABLE IF NOT EXISTS {{.Plural}} (
    id         TEXT PRIMARY KEY,
    -- Aislamiento de tenant: toda tabla con datos de una organización lleva org_id
    -- (TestSchemaTenantGuard falla si falta) y cada consulta filtra por él.
    org_id     TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_{{.Plural}}_org ON {{.Plural}}(org_id);
`

const dtoTmpl = `package {{.Name}}

type ItemDTO struct {
	ID string ` + "`json:\"id\"`" + `
}

func toDTO(t {{.Title}}) ItemDTO {
	return ItemDTO{ID: t.ID}
}

func toDTOList(items []{{.Title}}) []ItemDTO {
	out := make([]ItemDTO, len(items))
	for i, t := range items {
		out[i] = toDTO(t)
	}
	return out
}
`

// isolationTestTmpl: test de aislamiento cruzado del feature. Con dos organizaciones A
// y B, un usuario de A no puede leer ni listar lo de B. Amplíalo con cada operación
// nueva por id (editar, borrar, archivar...).
const isolationTestTmpl = `package {{.Name}}_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"

	"github.com/Overrid3CL/opencarrito/internal/feature/{{.Name}}"
)

// Requiere la BD de tests (se salta si no está disponible).
func TestRepository_IsolatesTenants(t *testing.T) {
	db := testdb.OpenTest(t)
	migrations := append(auth.Migrations(), organization.Migrations(db)...)
	migrations = append(migrations, {{.Name}}.Migrations()...)
	testdb.Migrate(t, db, migrations)

	orgA, userA := testdb.SeedOrg(t, db)
	orgB, userB := testdb.SeedOrg(t, db)
	scA := scope.Scope{UserID: userA, OrgID: orgA}
	scB := scope.Scope{UserID: userB, OrgID: orgB}
	repo := {{.Name}}.NewPostgresRepository(db)
	ctx := context.Background()

	itemB, err := repo.Create(ctx, scB)
	if err != nil {
		t.Fatalf("create in B: %v", err)
	}

	// Un usuario de A no puede leer por id un registro de B (responde "no encontrado").
	if _, err := repo.Get(ctx, scA, itemB.ID); !errors.Is(err, {{.Name}}.ErrNotFound) {
		t.Fatalf("A Get(B item): want ErrNotFound, got %v", err)
	}
	// ...ni verlo en su listado.
	listA, err := repo.List(ctx, scA)
	if err != nil {
		t.Fatalf("A List: %v", err)
	}
	if len(listA) != 0 {
		t.Fatalf("A must not list B's items, got %d", len(listA))
	}
	// B sí ve el suyo.
	if got, err := repo.Get(ctx, scB, itemB.ID); err != nil || got.OrgID != orgB {
		t.Fatalf("B Get(own item): %+v err=%v", got, err)
	}
}
`

const pageTmpl = `import { Head } from '@inertiajs/react'
import AppLayout from '@/layouts/AppLayout'

type Item = { id: string }

export default function Index({ items }: { items: Item[] }) {
  return (
    <>
      <Head title="{{.Title}}s" />
      <AppLayout>
        <div className="space-y-4">
          <h1 className="text-2xl font-semibold tracking-tight">{{.Title}}s</h1>
          <ul className="text-sm text-muted-foreground">
            {items.map((item) => (
              <li key={item.id}>{item.id}</li>
            ))}
          </ul>
        </div>
      </AppLayout>
    </>
  )
}
`
