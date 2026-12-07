package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// migrationLockKey is a fixed advisory-lock key so that concurrent replicas
// serialize migration runs instead of racing to INSERT into schema_migrations.
const migrationLockKey int64 = 4915071107

type Migration struct {
	Version string
	Name    string
	SQL     string
	// Apply, if set, runs instead of SQL (e.g. idempotent ADD COLUMN). Runs inside the migration transaction.
	Apply func(ExecQuerier) error
	// NonTransactional runs SQL directly, outside any transaction. Required for
	// statements that cannot run in a transaction (e.g. CREATE INDEX
	// CONCURRENTLY). Such SQL MUST be idempotent (IF NOT EXISTS), since it cannot
	// be rolled back and may be retried. Ignored when Apply is set (PERS-02).
	NonTransactional bool
}

func RunMigrations(db *sql.DB, migrations []Migration) error {
	// Hold a session-level advisory lock on a dedicated connection so that only
	// one process applies migrations at a time across a multi-replica deploy
	// (PERS-01). The lock auto-releases if the connection drops.
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("migration lock conn: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, migrationLockKey); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		_, _ = conn.ExecContext(ctx, `SELECT pg_advisory_unlock($1)`, migrationLockKey)
	}()

	if err := ensureSchemaMigrations(db); err != nil {
		return fmt.Errorf("schema_migrations: %w", err)
	}
	for _, m := range migrations {
		appliedName, applied, err := appliedAs(db, m.Version)
		if err != nil {
			return err
		}
		if applied {
			if err := checkNoRenumber(m, appliedName); err != nil {
				return err
			}
			continue
		}
		if m.NonTransactional && m.Apply == nil {
			// Runs outside a transaction (e.g. CREATE INDEX CONCURRENTLY). SQL
			// must be idempotent; on a partial failure the next run retries.
			if _, err := db.Exec(m.SQL); err != nil {
				return fmt.Errorf("migration %s %s: %w", m.Version, m.Name, err)
			}
			if _, err := db.Exec(
				`INSERT INTO schema_migrations (version, name, applied_at) VALUES ($1, $2, $3)`,
				m.Version, m.Name, time.Now().UTC(),
			); err != nil {
				return fmt.Errorf("record migration %s: %w", m.Version, err)
			}
			continue
		}
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %s: %w", m.Version, err)
		}
		if m.Apply != nil {
			err = m.Apply(tx)
		} else {
			_, err = tx.Exec(m.SQL)
		}
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %s %s: %w", m.Version, m.Name, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO schema_migrations (version, name, applied_at) VALUES ($1, $2, $3)`,
			m.Version, m.Name, time.Now().UTC(),
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", m.Version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", m.Version, err)
		}
	}
	return nil
}

func ensureSchemaMigrations(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		applied_at TIMESTAMPTZ NOT NULL
	)`)
	if err != nil {
		return err
	}
	// Databases created before the TIMESTAMPTZ convention have applied_at as TEXT.
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if err := ConvertTextColumnToTimestamptz(tx, "schema_migrations", "applied_at"); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// knownRenumbered documents version numbers that were reused: the key is the
// version, the value the name that an OLD database may legitimately carry for
// it. Without this list the guard below would refuse to boot every database
// created before the reuse.
//
// Only add an entry for a collision that ALREADY shipped, together with the
// repair migration that fixes the affected databases. A new collision must be
// fixed by giving the migration a free number, never by widening this map.
// El opencarrito no tiene colisiones desplegadas, así que está vacío.
var knownRenumbered = map[string]string{}

// checkNoRenumber falla cuando una versión ya aplicada quedó registrada con
// otro nombre que el del catálogo. Eso significa que el número se reutilizó, y
// como el runner decide por versión, la migración NUEVA jamás correría en esa
// base: el deploy quedaría verde con un esquema incompleto.
func checkNoRenumber(m Migration, appliedName string) error {
	if appliedName == "" || appliedName == m.Name {
		return nil
	}
	if knownRenumbered[m.Version] == appliedName {
		return nil
	}
	return fmt.Errorf(
		"migration %s: la base la tiene aplicada como %q pero el catálogo declara %q; "+
			"el número se reutilizó y la migración nueva nunca correría aquí. "+
			"Dale un número libre a la migración nueva (y una migración de reparación "+
			"si la vieja ya se desplegó)",
		m.Version, appliedName, m.Name,
	)
}

func appliedAs(db *sql.DB, version string) (name string, applied bool, err error) {
	err = db.QueryRow(`SELECT name FROM schema_migrations WHERE version = $1`, version).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return name, true, nil
}

// Migrate runs a single SQL blob without version tracking (legacy).
func Migrate(db *sql.DB, sql string) error {
	return RunMigrations(db, []Migration{{Version: "legacy", Name: "legacy", SQL: sql}})
}
