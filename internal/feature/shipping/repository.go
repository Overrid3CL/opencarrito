package shipping

import (
	"context"
	"database/sql"
)

// AreaConflict es un área pedida que otra zona de la organización ya tiene.
type AreaConflict struct {
	Area     Area
	ZoneName string
}

// Repository persiste las zonas. Toda consulta filtra por org_id en el SQL.
type Repository interface {
	begin(ctx context.Context) (*sql.Tx, error)
	countZones(ctx context.Context, tx *sql.Tx, orgID string) (int, error)
	// insertZone guarda la zona con sus áreas y tarifas. ErrDuplicateName o
	// ErrAreaTaken si chocan con una restricción única.
	insertZone(ctx context.Context, tx *sql.Tx, z Zone) error
	// replaceZone cambia nombre, áreas y tarifas de la zona. ErrNotFound si no
	// es de la organización.
	replaceZone(ctx context.Context, tx *sql.Tx, z Zone) error
	deleteZone(ctx context.Context, tx *sql.Tx, orgID, id string) error
	// areaConflicts devuelve las áreas de wanted que tiene otra zona (no exceptID).
	areaConflicts(ctx context.Context, tx *sql.Tx, orgID, exceptID string, wanted []Area) ([]AreaConflict, error)
	getZone(ctx context.Context, q querier, orgID, id string) (Zone, error)
	get(ctx context.Context, orgID, id string) (Zone, error)
	listZones(ctx context.Context, orgID string) ([]Zone, error)
	// resolve devuelve la zona del destino: la de su comuna o, si no, la de su
	// región completa. ok es falso si ninguna lo cubre.
	resolve(ctx context.Context, orgID, region, comunaCode string) (Zone, bool, error)
}
